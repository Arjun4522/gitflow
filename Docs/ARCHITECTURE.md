# GitFlow Architecture

## Overview

GitFlow treats network flows as versioned entities, enabling engineers to track, diff, and audit changes in live packet payloads and protocol behaviors over time. The system employs a Merkle-based commit structure to ensure integrity, immutability, and reproducibility of flow histories.

## Core Components

### 1. Capture Module (C++)
- Hooks into libpcap or AF_PACKET for real-time stream capture
- Responsible for intercepting packets from network interfaces
- Passes captured packets to the Parser Engine

### 2. Parser Engine (Go/C)
- Dissects headers, payloads, and metadata
- Identifies flow identifiers (e.g., TCP 5-tuple)
- Extracts structured data from payloads (JSON, Protobuf, etc.)

### 3. Version Engine (Go)
- Compares new packets against previous commits
- Generates commit objects for unique content deltas
- Manages branching model for different flows
- Implements semantic diffing capabilities

### 4. Storage Layer (Merkle-based)
- Immutable commit store using Merkle DAG
- Flow-to-branch mapping
- Cryptographic hashing for integrity verification
- Efficient delta storage with deduplication

## Data Flow

```
Packet Capture → Parser → Delta Detection → Commit Creation → Storage
```

Each component communicates through well-defined interfaces, allowing for modularity and future extensions.