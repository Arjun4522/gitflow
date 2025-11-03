# GitFlow Core Components

## 1. Capture Module (C++)

### Responsibilities:
- Real-time packet interception using libpcap/AF_PACKET
- Minimal processing to maintain high throughput
- Buffer management for packet queuing
- Interface filtering based on user-defined rules

### Key Features:
- Zero-copy packet capture where possible
- Support for multiple network interfaces
- Configurable buffer sizes and timeouts
- Thread-safe packet queue for downstream processing

## 2. Parser Engine (Go/C)

### Responsibilities:
- Protocol dissection (Ethernet, IP, TCP/UDP, Application layers)
- Flow identification using 5-tuple (src/dst IP, ports, protocol)
- Payload extraction and decoding
- Structured data recognition (JSON, Protobuf, XML)

### Key Features:
- Plugin architecture for protocol handlers
- Metadata enrichment (timestamps, packet sizes)
- Error handling for malformed packets
- Stream reassembly for TCP sessions

## 3. Version Engine (Go)

### Responsibilities:
- Content-based change detection
- Commit object creation with Merkle hashing
- Branch management for different flows
- Semantic diff computation

### Key Features:
- Delta encoding for efficient storage
- Schema drift detection for structured data
- Conflict resolution in concurrent flows
- Tagging and annotation support

## 4. Storage Layer (Merkle-based)

### Responsibilities:
- Immutable commit storage
- Cryptographic integrity verification
- Efficient retrieval of commit histories
- Deduplication of common packet sequences

### Key Features:
- Content-addressed storage using SHA-256
- Directed acyclic graph (DAG) structure
- Compression for stored payloads
- Garbage collection for unreachable objects