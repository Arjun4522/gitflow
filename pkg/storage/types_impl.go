package storage

// GetID returns the ID of the commit
func (c *Commit) GetID() string {
	return c.ID
}

// GetType returns the type of the commit object
func (c *Commit) GetType() ObjectType {
	return ObjectCommit
}

// GetID returns the ID of the blob
func (b *Blob) GetID() string {
	return b.ID
}

// GetType returns the type of the blob object
func (b *Blob) GetType() ObjectType {
	return ObjectBlob
}

// GetID returns the ID of the tree
func (t *Tree) GetID() string {
	return t.ID
}

// GetType returns the type of the tree object
func (t *Tree) GetType() ObjectType {
	return ObjectTree
}
