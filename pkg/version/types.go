package version

import (
	"time"

	"github.com/gitflow/gitflow/pkg/parser"
	"github.com/gitflow/gitflow/pkg/storage"
)

// ChangeType represents the type of change detected in a packet
type ChangeType string

const (
	ChangeNewFlow    ChangeType = "new_flow"
	ChangePayload    ChangeType = "payload"
	ChangeHeader     ChangeType = "header"
	ChangeConnection ChangeType = "connection"
)

// Change represents a detected change in network flow
type Change struct {
	Type        ChangeType
	Description string
	Timestamp   time.Time
	FlowID      string
	Packet      *parser.Packet
}

// Committer is responsible for creating commits when changes are detected
type Committer struct {
	Repo *storage.Repository
}

// NewCommitter creates a new committer with the given repository
func NewCommitter(repo *storage.Repository) *Committer {
	return &Committer{
		Repo: repo,
	}
}

// CommitRequest contains information needed to create a commit
type CommitRequest struct {
	Message   string
	FlowID    string
	Packet    *parser.Packet
	ParentID  string
	Timestamp time.Time
}
