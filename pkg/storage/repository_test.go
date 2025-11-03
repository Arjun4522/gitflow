package storage

import (
	"io/ioutil"
	"os"
	"testing"
	"time"
)

func TestRepository_Init(t *testing.T) {
	// Create a temporary directory for the test repository
	tmpDir, err := ioutil.TempDir("", "gitflow-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a new repository
	repo := NewRepository(tmpDir)

	// Initialize the repository
	if err := repo.Init(); err != nil {
		t.Fatal(err)
	}

	// Check that the necessary directories were created
	dirs := []string{
		"objects",
		"refs/heads",
		"refs/tags",
	}

	for _, dir := range dirs {
		path := tmpDir + "/" + dir
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Expected directory %s to exist", path)
		}
	}

	// Check that the HEAD file was created
	headPath := tmpDir + "/HEAD"
	if _, err := os.Stat(headPath); os.IsNotExist(err) {
		t.Error("Expected HEAD file to exist")
	}
}

func TestRepository_WriteAndReadObject(t *testing.T) {
	// Create a temporary directory for the test repository
	tmpDir, err := ioutil.TempDir("", "gitflow-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a new repository
	repo := NewRepository(tmpDir)
	if err := repo.Init(); err != nil {
		t.Fatal(err)
	}

	// Create a test blob
	blob := &Blob{
		Content: []byte("Hello, GitFlow!"),
		Size:    15,
	}

	// Write the blob to the repository
	if err := repo.WriteObject(blob); err != nil {
		t.Fatal(err)
	}

	// Read the blob back from the repository
	readObj, err := repo.ReadObject(blob.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Check that the read object is a blob
	readBlob, ok := readObj.(*Blob)
	if !ok {
		t.Fatal("Expected to read a blob")
	}

	// Check that the blob content matches
	if string(readBlob.Content) != string(blob.Content) {
		t.Errorf("Expected blob content %s, got %s", string(blob.Content), string(readBlob.Content))
	}

	// Create a test tree
	tree := &Tree{
		Items: []TreeItem{
			{
				Name: "test-blob",
				ID:   blob.ID,
				Type: ObjectBlob,
			},
		},
	}

	// Write the tree to the repository
	if err := repo.WriteObject(tree); err != nil {
		t.Fatal(err)
	}

	// Read the tree back from the repository
	readObj, err = repo.ReadObject(tree.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Check that the read object is a tree
	readTree, ok := readObj.(*Tree)
	if !ok {
		t.Fatal("Expected to read a tree")
	}

	// Check that the tree items match
	if len(readTree.Items) != len(tree.Items) {
		t.Errorf("Expected %d tree items, got %d", len(tree.Items), len(readTree.Items))
	}

	if readTree.Items[0].Name != tree.Items[0].Name {
		t.Errorf("Expected tree item name %s, got %s", tree.Items[0].Name, readTree.Items[0].Name)
	}

	if readTree.Items[0].ID != tree.Items[0].ID {
		t.Errorf("Expected tree item ID %s, got %s", tree.Items[0].ID, readTree.Items[0].ID)
	}

	if readTree.Items[0].Type != tree.Items[0].Type {
		t.Errorf("Expected tree item type %s, got %s", tree.Items[0].Type, readTree.Items[0].Type)
	}

	// Create a test commit
	now := time.Now()
	commit := &Commit{
		Parent:    "",
		Timestamp: now,
		Message:   "Initial commit",
		FlowID:    "test-flow",
		Root:      tree.ID,
		Metadata:  map[string]string{"test": "value"},
	}

	// Write the commit to the repository
	if err := repo.WriteObject(commit); err != nil {
		t.Fatal(err)
	}

	// Read the commit back from the repository
	readObj, err = repo.ReadObject(commit.ID)
	if err != nil {
		t.Fatal(err)
	}

	// Check that the read object is a commit
	readCommit, ok := readObj.(*Commit)
	if !ok {
		t.Fatal("Expected to read a commit")
	}

	// Check that the commit fields match
	if readCommit.Parent != commit.Parent {
		t.Errorf("Expected commit parent %s, got %s", commit.Parent, readCommit.Parent)
	}

	if readCommit.Message != commit.Message {
		t.Errorf("Expected commit message %s, got %s", commit.Message, readCommit.Message)
	}

	if readCommit.FlowID != commit.FlowID {
		t.Errorf("Expected commit flow ID %s, got %s", commit.FlowID, readCommit.FlowID)
	}

	if readCommit.Root != commit.Root {
		t.Errorf("Expected commit root %s, got %s", commit.Root, readCommit.Root)
	}
}
