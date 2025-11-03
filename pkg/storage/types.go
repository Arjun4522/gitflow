package storage

import (
	"time"
)

// ObjectType represents the type of object stored in the repository
type ObjectType string

const (
	ObjectCommit ObjectType = "commit"
	ObjectTree   ObjectType = "tree"
	ObjectBlob   ObjectType = "blob"
)

// Commit represents a commit object in the GitFlow repository
type Commit struct {
	ID        string            `json:"id"`
	Parent    string            `json:"parent,omitempty"`
	Timestamp time.Time         `json:"timestamp"`
	Message   string            `json:"message"`
	FlowID    string            `json:"flow_id"`
	Root      string            `json:"root"` // Merkle root of the tree
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// Blob represents a blob object containing raw data
type Blob struct {
	ID      string `json:"id"`
	Content []byte `json:"content"`
	Size    int    `json:"size"`
}

// Tree represents a tree object containing references to other objects
type Tree struct {
	ID    string     `json:"id"`
	Items []TreeItem `json:"items"`
}

// TreeItem represents an item in a tree object
type TreeItem struct {
	Name string     `json:"name"`
	ID   string     `json:"id"`
	Type ObjectType `json:"type"`
}

// Object represents a generic object that can be stored in the repository
type Object interface {
	GetID() string
	GetType() ObjectType
}
