package version

import (
	"net"
	"os"
	"testing"
	"time"

	"github.com/gitflow/gitflow/pkg/parser"
	"github.com/gitflow/gitflow/pkg/storage"
)

func TestCommitter_CreateCommit(t *testing.T) {
	// Create a temporary directory for the test repository
	tmpDir, err := os.MkdirTemp("", "gitflow-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a new repository
	repo := storage.NewRepository(tmpDir)
	if err := repo.Init(); err != nil {
		t.Fatal(err)
	}

	// Create a committer
	committer := NewCommitter(repo)

	// Create a test packet
	packet := &parser.Packet{
		FlowID: parser.FlowID{
			SrcIP:   net.ParseIP("192.168.1.1"),
			DstIP:   net.ParseIP("8.8.8.8"),
			SrcPort: 12345,
			DstPort: 443,
			Proto:   6,
		},
		Timestamp:   time.Now(),
		RawData:     []byte("test raw packet data"),
		Payload:     []byte("test payload data"),
		PayloadType: parser.PayloadText,
	}

	// Create a commit request
	req := &CommitRequest{
		Message:   "Test commit",
		FlowID:    "test-flow",
		Packet:    packet,
		Timestamp: time.Now(),
	}

	// Create a commit
	commit, err := committer.CreateCommit(req)
	if err != nil {
		t.Fatal(err)
	}

	// Verify the commit was created
	if commit.ID == "" {
		t.Error("Expected commit ID to be set")
	}

	if commit.Message != req.Message {
		t.Errorf("Expected commit message %s, got %s", req.Message, commit.Message)
	}

	if commit.FlowID != req.FlowID {
		t.Errorf("Expected commit flow ID %s, got %s", req.FlowID, commit.FlowID)
	}

	// Verify the commit can be read from the repository
	readObj, err := repo.ReadObject(commit.ID)
	if err != nil {
		t.Fatal(err)
	}

	readCommit, ok := readObj.(*storage.Commit)
	if !ok {
		t.Fatal("Expected to read a commit")
	}

	if readCommit.ID != commit.ID {
		t.Errorf("Expected commit ID %s, got %s", commit.ID, readCommit.ID)
	}
}

func TestCommitter_DetectChanges(t *testing.T) {
	// Create a temporary directory for the test repository
	tmpDir, err := os.MkdirTemp("", "gitflow-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a new repository
	repo := storage.NewRepository(tmpDir)
	if err := repo.Init(); err != nil {
		t.Fatal(err)
	}

	// Create a committer
	committer := NewCommitter(repo)

	// Create a test packet
	packet := &parser.Packet{
		FlowID: parser.FlowID{
			SrcIP:   net.ParseIP("192.168.1.1"),
			DstIP:   net.ParseIP("8.8.8.8"),
			SrcPort: 12345,
			DstPort: 443,
			Proto:   6,
		},
		Timestamp:   time.Now(),
		RawData:     []byte("test raw packet data"),
		Payload:     []byte("test payload data"),
		PayloadType: parser.PayloadText,
	}

	// Detect changes
	flowID := "test-flow"
	change, err := committer.DetectChanges(flowID, packet, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	// Verify the change was detected
	if change.Type != ChangePayload {
		t.Errorf("Expected change type %s, got %s", ChangePayload, change.Type)
	}

	if change.FlowID != flowID {
		t.Errorf("Expected flow ID %s, got %s", flowID, change.FlowID)
	}

	if change.Packet != packet {
		t.Error("Expected packet to be set")
	}
}
