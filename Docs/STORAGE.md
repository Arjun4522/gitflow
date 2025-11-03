# Merkle-based Storage Backend

## Overview

The storage layer implements an immutable, content-addressed system using Merkle DAGs to ensure cryptographic integrity and efficient storage of network flow commits.

## Data Structures

### 1. Commit Object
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

### 2. Blob Object
```go
type Blob struct {
    ID       string // SHA-256 hash of blob content
    Content  []byte // Raw packet data or parsed payload
    Size     int    // Size of content in bytes
}
```

### 3. Tree Object
```go
type Tree struct {
    ID    string  // SHA-256 hash of tree content
    Items []Item  // List of blobs/trees in this tree
}

type Item struct {
    Name string // Name of the item
    ID   string // Hash of the referenced object
    Type string // "blob" or "tree"
}
```

## Merkle Tree Implementation

### Structure
```
Commit
├── Root Tree (represents packet/session structure)
│   ├── Header Blob (packet headers)
│   ├── Payload Tree
│   │   ├── Chunk Blob 1 (first part of payload)
│   │   ├── Chunk Blob 2 (second part of payload)
│   │   └── ...
│   └── Metadata Blob (parsing metadata)
```

### Hashing Process
1. Each blob is hashed using SHA-256
2. Tree nodes hash their sorted item list
3. Commit hashes the serialized commit data
4. Parent references create cryptographic links

## Storage Features

### Deduplication
- Blobs with identical content share the same hash
- Common packet headers/payloads stored only once
- Trees reuse existing subtrees when possible

### Integrity Verification
- Every object can be verified independently
- Commit ancestry can be cryptographically validated
- Tampering detection through hash mismatch

### Efficient Retrieval
- Indexing by hash for O(1) object lookup
- Streaming retrieval of large payloads
- Partial tree reconstruction for diffs

## Persistence Layer

### File System Layout
```
.gitflow/
├── objects/
│   ├── ab/
│   │   └── cdef1234567890... (object ab+cdef1234567890...)
│   ├── ff/
│   │   └── 1234567890abcdef... (object ff+1234567890abcdef...)
├── refs/
│   ├── heads/
│   └── tags/
├── HEAD
└── config
```

### Database Options
1. File system storage (default)
2. Key-value store (Redis, etcd)
3. Distributed storage (IPFS integration)

## Garbage Collection

- Reference counting for objects
- Automatic cleanup of unreachable commits
- Manual pruning commands for space management