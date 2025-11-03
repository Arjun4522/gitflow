package storage

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
)

// Hash computes the SHA-256 hash of the given data
func Hash(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}

// HashObject computes the SHA-256 hash of a storage object
func HashObject(obj interface{}) (string, error) {
	data, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	return Hash(data), nil
}

// HashCommit computes the SHA-256 hash of a commit object
func HashCommit(commit *Commit) (string, error) {
	// Create a copy without the ID field to avoid hashing the ID itself
	commitCopy := *commit
	commitCopy.ID = ""

	data, err := json.Marshal(commitCopy)
	if err != nil {
		return "", err
	}
	return Hash(data), nil
}

// HashTree computes the SHA-256 hash of a tree object
func HashTree(tree *Tree) (string, error) {
	// Create a copy without the ID field to avoid hashing the ID itself
	treeCopy := *tree
	treeCopy.ID = ""

	data, err := json.Marshal(treeCopy)
	if err != nil {
		return "", err
	}
	return Hash(data), nil
}

// HashBlob computes the SHA-256 hash of a blob object
func HashBlob(blob *Blob) (string, error) {
	// Create a copy without the ID field to avoid hashing the ID itself
	blobCopy := *blob
	blobCopy.ID = ""

	data, err := json.Marshal(blobCopy)
	if err != nil {
		return "", err
	}
	return Hash(data), nil
}
