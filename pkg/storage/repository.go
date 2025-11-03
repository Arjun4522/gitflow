package storage

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
)

// Repository represents a GitFlow repository
type Repository struct {
	Path string
}

// NewRepository creates a new repository at the given path
func NewRepository(path string) *Repository {
	return &Repository{
		Path: path,
	}
}

// Init initializes a new repository at the repository path
func (r *Repository) Init() error {
	// Create the directory structure
	dirs := []string{
		filepath.Join(r.Path, "objects"),
		filepath.Join(r.Path, "refs", "heads"),
		filepath.Join(r.Path, "refs", "tags"),
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	// Create HEAD file
	headPath := filepath.Join(r.Path, "HEAD")
	return ioutil.WriteFile(headPath, []byte("ref: refs/heads/main\n"), 0644)
}

// WriteObject writes an object to the repository
func (r *Repository) WriteObject(obj Object) error {
	// Compute the object hash
	var hash string
	var data []byte
	var err error

	switch o := obj.(type) {
	case *Commit:
		hash, err = HashCommit(o)
		if err != nil {
			return err
		}
		o.ID = hash
		data, err = json.Marshal(o)
		if err != nil {
			return err
		}
	case *Tree:
		hash, err = HashTree(o)
		if err != nil {
			return err
		}
		o.ID = hash
		data, err = json.Marshal(o)
		if err != nil {
			return err
		}
	case *Blob:
		hash, err = HashBlob(o)
		if err != nil {
			return err
		}
		o.ID = hash
		data, err = json.Marshal(o)
		if err != nil {
			return err
		}
	default:
		return fmt.Errorf("unsupported object type")
	}

	// Create the object path
	objDir := filepath.Join(r.Path, "objects", hash[:2])
	objPath := filepath.Join(objDir, hash[2:])

	// Create the directory if it doesn't exist
	if err := os.MkdirAll(objDir, 0755); err != nil {
		return err
	}

	// Write the object data
	return ioutil.WriteFile(objPath, data, 0644)
}

// ReadObject reads an object from the repository by its hash
func (r *Repository) ReadObject(hash string) (Object, error) {
	// Construct the object path
	objPath := filepath.Join(r.Path, "objects", hash[:2], hash[2:])

	// Read the object data
	data, err := ioutil.ReadFile(objPath)
	if err != nil {
		return nil, err
	}

	// Try to unmarshal as each type and see which one works
	// This is not the most efficient approach, but it works for our prototype

	// Try commit first
	commit := &Commit{}
	if err := json.Unmarshal(data, commit); err == nil && commit.FlowID != "" {
		return commit, nil
	}

	// Try tree
	tree := &Tree{}
	if err := json.Unmarshal(data, tree); err == nil && tree.Items != nil {
		return tree, nil
	}

	// Try blob
	blob := &Blob{}
	if err := json.Unmarshal(data, blob); err == nil {
		return blob, nil
	}

	return nil, fmt.Errorf("unable to determine object type")
}

// ObjectExists checks if an object with the given hash exists in the repository
func (r *Repository) ObjectExists(hash string) bool {
	objPath := filepath.Join(r.Path, "objects", hash[:2], hash[2:])
	_, err := os.Stat(objPath)
	return err == nil
}
