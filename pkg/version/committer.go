package version

import (
	"fmt"
	"time"

	"github.com/gitflow/gitflow/pkg/parser"
	"github.com/gitflow/gitflow/pkg/storage"
)

// CreateCommit creates a new commit for a packet
func (c *Committer) CreateCommit(req *CommitRequest) (*storage.Commit, error) {
	// Create blob for raw packet data
	packetBlob := &storage.Blob{
		Content: req.Packet.RawData,
		Size:    len(req.Packet.RawData),
	}

	// Write blob to repository
	if err := c.Repo.WriteObject(packetBlob); err != nil {
		return nil, fmt.Errorf("failed to write packet blob: %w", err)
	}

	// Create blob for parsed payload
	payloadBlob := &storage.Blob{
		Content: req.Packet.Payload,
		Size:    len(req.Packet.Payload),
	}

	// Write payload blob to repository
	if err := c.Repo.WriteObject(payloadBlob); err != nil {
		return nil, fmt.Errorf("failed to write payload blob: %w", err)
	}

	// Create blob for packet metadata
	metadata := map[string]string{
		"src_ip":       req.Packet.FlowID.SrcIP.String(),
		"dst_ip":       req.Packet.FlowID.DstIP.String(),
		"src_port":     fmt.Sprintf("%d", req.Packet.FlowID.SrcPort),
		"dst_port":     fmt.Sprintf("%d", req.Packet.FlowID.DstPort),
		"protocol":     fmt.Sprintf("%d", req.Packet.FlowID.Proto),
		"timestamp":    req.Timestamp.Format(time.RFC3339),
		"payload_type": string(req.Packet.PayloadType),
	}

	// Convert metadata to JSON bytes for storage
	metadataBytes := []byte(fmt.Sprintf(`{"src_ip":"%s","dst_ip":"%s","src_port":"%d","dst_port":"%d","protocol":"%d","timestamp":"%s","payload_type":"%s"}`,
		metadata["src_ip"], metadata["dst_ip"], req.Packet.FlowID.SrcPort, req.Packet.FlowID.DstPort,
		req.Packet.FlowID.Proto, metadata["timestamp"], metadata["payload_type"]))

	metadataBlob := &storage.Blob{
		Content: metadataBytes,
		Size:    len(metadataBytes),
	}

	// Write metadata blob to repository
	if err := c.Repo.WriteObject(metadataBlob); err != nil {
		return nil, fmt.Errorf("failed to write metadata blob: %w", err)
	}

	// Create tree structure
	tree := &storage.Tree{
		Items: []storage.TreeItem{
			{
				Name: "packet",
				ID:   packetBlob.ID,
				Type: storage.ObjectBlob,
			},
			{
				Name: "payload",
				ID:   payloadBlob.ID,
				Type: storage.ObjectBlob,
			},
			{
				Name: "metadata",
				ID:   metadataBlob.ID,
				Type: storage.ObjectBlob,
			},
		},
	}

	// Write tree to repository
	if err := c.Repo.WriteObject(tree); err != nil {
		return nil, fmt.Errorf("failed to write tree: %w", err)
	}

	// Create commit
	commit := &storage.Commit{
		Parent:    req.ParentID,
		Timestamp: req.Timestamp,
		Message:   req.Message,
		FlowID:    req.FlowID,
		Root:      tree.ID,
		Metadata:  metadata,
	}

	// Write commit to repository
	if err := c.Repo.WriteObject(commit); err != nil {
		return nil, fmt.Errorf("failed to write commit: %w", err)
	}

	return commit, nil
}

// DetectChanges detects changes between a new packet and previous packets in the same flow
func (c *Committer) DetectChanges(flowID string, packet *parser.Packet, timestamp time.Time) (*Change, error) {
	// For prototype, we'll always create a change
	// In a full implementation, we would compare with previous packets

	change := &Change{
		Type:        ChangeNewFlow,
		Description: "New packet in flow",
		Timestamp:   timestamp,
		FlowID:      flowID,
		Packet:      packet,
	}

	// If this isn't the first packet in the flow, we'd check for payload changes
	// For now, we'll just mark it as a payload change if there's payload data
	if len(packet.Payload) > 0 {
		change.Type = ChangePayload
		change.Description = fmt.Sprintf("Payload change detected (%d bytes)", len(packet.Payload))
	}

	return change, nil
}
