# GitFlow - Version Control for Network Flows

GitFlow is a revolutionary version control system designed specifically for network flow states and packet payloads. Just as Git tracks changes in source code, GitFlow tracks changes in network traffic, enabling engineers to version, diff, and audit network flows over time.

## Features

- **Network Flow Versioning**: Treat network packets as versioned entities with commit history
- **Automatic Change Detection**: Automatically detects payload changes and creates commits
- **Merkle-based Storage**: Immutable commit storage using Merkle DAG for integrity
- **Protocol Parsing**: Deep packet inspection with support for common protocols
- **Filtering Capabilities**: BPF-style filters for targeted capture
- **Cryptographic Integrity**: SHA-256 hashing ensures tamper-proof commit history
- **Efficient Storage**: Deduplication of common packet sequences

## Architecture

GitFlow employs a modular architecture with four core components:

1. **Capture Module** (C++): Real-time packet interception using libpcap/AF_PACKET
2. **Parser Engine** (Go/C): Protocol dissection and flow identification
3. **Version Engine** (Go): Content-based change detection and commit creation
4. **Storage Layer**: Merkle-based immutable storage with cryptographic integrity

## Installation

### From Source

```bash
# Clone the repository
git clone git@github.com:Arjun4522/gitflow.git
cd gitflow

# Build the binary
go build -o gf cmd/gf/main.go
```

### Using Docker

```bash
# Build the Docker image
docker build -t gitflow .

# Run the container
docker run -it --rm --net=host gitflow /bin/bash
```

## Quick Start

### 1. Initialize a Repository

```bash
# Initialize a new GitFlow repository
./gf init network-analysis
cd network-analysis
```

### 2. Capture Network Traffic

```bash
# Capture all traffic on interface eth0
./gf capture eth0

# Capture with BPF filter
./gf capture eth0 --filter "tcp port 80"

# Capture on loopback interface
./gf capture lo --filter "host 192.168.1.1"
```

### 3. View Commit History

```bash
# Display commit history (currently under development)
./gf log
```

### 4. Compare Changes

```bash
# Show differences between commits (currently under development)
./gf diff <commit1> <commit2>
```

## Repository Structure

After initialization, a GitFlow repository contains:

```
.gitflow/
├── objects/          # Merkle tree objects (blobs, trees, commits)
├── refs/             # Branch and tag references
│   ├── heads/        # Branch pointers
│   └── tags/         # Tag pointers
├── HEAD              # Current branch pointer
└── config            # Repository configuration
```

## Data Model

GitFlow uses a Merkle-based data structure similar to Git:

### Commit Object
```go
type Commit struct {
    ID        string    // SHA-256 hash of commit content
    Parent    string    // Previous commit ID
    Timestamp time.Time // Commit creation time
    Message   string    // Commit message
    FlowID    string    // Identifier for the network flow
    Root      string    // Merkle root of payload data
    Metadata  Metadata  // Additional commit metadata
}
```

### Blob Object
```go
type Blob struct {
    ID       string // SHA-256 hash of blob content
    Content  []byte // Raw packet data or parsed payload
    Size     int    // Size of content in bytes
}
```

## Workflow

1. **Initialize**: Create a new GitFlow repository for your network analysis
2. **Capture**: Start capturing packets on desired interfaces with optional filters
3. **Monitor**: Watch automatic commits as payload changes are detected
4. **Analyze**: Use version control operations to analyze network behavior over time
5. **Collaborate**: Share repositories with team members for collaborative analysis

## Current Limitations

As this is a prototype implementation, several features are still under development:

- [ ] Full `log` command implementation
- [ ] Complete `diff` command with semantic comparison
- [ ] Branch and merge functionality
- [ ] Tagging and annotation features
- [ ] Export capabilities for integration with observability tools
- [ ] Web UI for visualization and analysis

## Contributing

Contributions are welcome! Please feel free to submit pull requests, report bugs, and suggest features.

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- Built with inspiration from Git's powerful version control model
- Uses libpcap for packet capture capabilities
- Leverages Go's excellent concurrency for parsing and analysis