package capture

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gitflow/gitflow/pkg/parser"
	"github.com/gitflow/gitflow/pkg/storage"
	"github.com/gitflow/gitflow/pkg/version"
	"github.com/google/gopacket"
	"github.com/google/gopacket/pcap"
)

// Capture handles packet capture operations
type Capture struct {
	iface     string
	filter    string
	repo      *storage.Repository
	parser    *parser.Parser
	committer *version.Committer
	handle    *pcap.Handle
}

// NewCapture creates a new capture instance
func NewCapture(iface, filter string, repo *storage.Repository) *Capture {
	return &Capture{
		iface:     iface,
		filter:    filter,
		repo:      repo,
		parser:    parser.NewParser(),
		committer: version.NewCommitter(repo),
	}
}

// Start begins packet capture
func (c *Capture) Start(ctx context.Context) error {
	// Open device
	handle, err := pcap.OpenLive(c.iface, 1600, true, pcap.BlockForever)
	if err != nil {
		return fmt.Errorf("error opening device %s: %v", c.iface, err)
	}
	c.handle = handle
	defer handle.Close()

	// Set filter
	if c.filter != "" {
		err = handle.SetBPFFilter(c.filter)
		if err != nil {
			return fmt.Errorf("error setting BPF filter: %v", err)
		}
		fmt.Printf("Using BPF filter: %s\n", c.filter)
	}

	fmt.Printf("Starting packet capture on interface: %s\n", c.iface)
	fmt.Println("Press Ctrl+C to stop capture")

	// Set up signal handling for graceful shutdown
	sigCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nReceived interrupt signal, stopping capture...")
		cancel()
	}()

	// Start packet processing
	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())

	for {
		select {
		case <-sigCtx.Done():
			fmt.Println("Capture stopped")
			return nil
		case packet := <-packetSource.Packets():
			if packet != nil {
				// Process the packet
				if err := c.processPacket(packet); err != nil {
					log.Printf("Error processing packet: %v", err)
				}
			}
		}
	}
}

// processPacket processes a single packet
func (c *Capture) processPacket(p gopacket.Packet) error {
	// Get raw packet data
	packetData := p.Data()

	// Get timestamp
	timestamp := p.Metadata().Timestamp

	// Parse packet
	parsedPacket, err := c.parser.ParsePacket(packetData, timestamp.Unix())
	if err != nil {
		return fmt.Errorf("error parsing packet: %v", err)
	}

	// Generate flow ID
	flowID := parsedPacket.FlowID.String()

	// Detect changes
	change, err := c.committer.DetectChanges(flowID, parsedPacket, timestamp)
	if err != nil {
		return fmt.Errorf("error detecting changes: %v", err)
	}

	// Create commit request
	commitReq := &version.CommitRequest{
		Message:   change.Description,
		FlowID:    flowID,
		Packet:    parsedPacket,
		Timestamp: timestamp,
	}

	// Create commit
	commit, err := c.committer.CreateCommit(commitReq)
	if err != nil {
		return fmt.Errorf("error creating commit: %v", err)
	}

	// Print commit info
	fmt.Printf("[%s] %s: %s\n",
		commit.Timestamp.Format("15:04:05"),
		commit.FlowID,
		commit.Message)

	return nil
}

// Stop stops the capture
func (c *Capture) Stop() {
	if c.handle != nil {
		c.handle.Close()
	}
}
