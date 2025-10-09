# Distributed Backup & Recovery System

A robust distributed storage solution that distributes file backups across multiple nodes to provide data redundancy, with comprehensive recovery mechanisms, file versioning, and intelligent replication strategies.

## Project Structure

```
distributed-backup-recovery/
├── cmd/                          # Application entry points
│   ├── coordinator/              # Coordinator service main
│   ├── storage-node/             # Storage node service main
│   └── client/                   # CLI client application
├── internal/                     # Private application code
│   ├── config/                   # Configuration management
│   ├── coordinator/              # Coordinator service implementation
│   ├── storage/                  # Storage node service implementation
│   ├── metrics/                  # Metrics collection system
│   ├── logging/                  # Structured logging with correlation IDs
│   └── interfaces/               # Core interfaces and types
├── web/                          # Next.js dashboard application
│   ├── src/                      # React components and hooks
│   ├── out/                      # Built static files (generated)
│   └── package.json              # Node.js dependencies
├── scripts/                      # Build and deployment scripts
├── pkg/                          # Public library code
│   └── client/                   # Client library
├── api/                          # API definitions
│   └── proto/                    # Protocol buffer definitions
├── go.mod                        # Go module definition
└── README.md                     # Project documentation
```

## Components

### Coordinator Service
- Central coordination service that manages file distribution and metadata
- Exposes REST API for client interactions
- Manages storage node health and replication
- Handles file versioning and recovery operations
- Serves real-time monitoring dashboard
- Provides comprehensive metrics and structured logging

### Storage Node Service
- Individual storage nodes that store file replicas
- Provides gRPC API for file operations
- Supports local filesystem and MinIO backends
- Reports health status to coordinator

### Client Library & CLI
- Go client library for programmatic access
- Command-line interface for manual operations
- Supports upload, download, listing, and version management

### Web Dashboard
- Real-time monitoring dashboard built with Next.js and React
- System overview with metrics and node status
- File browser with upload/download capabilities
- Request statistics and performance monitoring
- Live system logs and activity tracking
- Responsive design for desktop and mobile

## Quick Start

### Building and Running with Dashboard

1. **Build the complete system:**
   ```bash
   # On Linux/macOS
   ./scripts/build-dashboard.sh
   
   # On Windows
   scripts\build-dashboard.bat
   ```

2. **Start the coordinator:**
   ```bash
   ./coordinator        # Linux/macOS
   coordinator.exe      # Windows
   ```

3. **Access the dashboard:**
   Open your browser to: http://localhost:8080/dashboard/

### API Endpoints

- **Dashboard:** http://localhost:8080/dashboard/
- **Health Check:** http://localhost:8080/api/v1/health
- **System Metrics:** http://localhost:8080/api/v1/metrics
- **File Upload:** http://localhost:8080/api/v1/upload
- **File Download:** http://localhost:8080/api/v1/download/{filename}
- **List Files:** http://localhost:8080/api/v1/files

## Configuration

All services support configuration via environment variables:

### Coordinator Service
- `COORDINATOR_ADDRESS`: Server bind address (default: 0.0.0.0)
- `COORDINATOR_PORT`: Server port (default: 8080)
- `DATABASE_URL`: PostgreSQL connection string
- `DEFAULT_REPLICATION_FACTOR`: Number of replicas per file (default: 3)

### Storage Node Service
- `NODE_ID`: Unique node identifier
- `STORAGE_ADDRESS`: Node bind address (default: 0.0.0.0)
- `STORAGE_PORT`: Node port (default: 9090)
- `STORAGE_TYPE`: Backend type (filesystem or minio)
- `STORAGE_PATH`: Local storage directory (default: ./storage)

### Client
- `BACKUP_COORDINATOR_ADDRESS`: Coordinator address (default: localhost)
- `BACKUP_COORDINATOR_PORT`: Coordinator port (default: 8080)
- `BACKUP_MAX_RETRIES`: Maximum retry attempts (default: 3)

## Building and Running

### Prerequisites
- Go 1.21 or later
- PostgreSQL database
- Optional: MinIO for object storage backend

### Build

#### Using Build Scripts (Recommended)
```bash
# Linux/macOS
./build.sh

# Windows
build.bat
```

#### Manual Build
```bash
# Build all components
go build -o build/coordinator ./cmd/coordinator
go build -o build/storage-node ./cmd/storage-node
go build -o build/client ./cmd/client

# Or build everything at once
go build ./...
```

### Run

#### Start Services
```bash
# Start coordinator
./build/coordinator

# Start storage nodes
NODE_ID=node1 STORAGE_PORT=9091 ./build/storage-node
NODE_ID=node2 STORAGE_PORT=9092 ./build/storage-node
NODE_ID=node3 STORAGE_PORT=9093 ./build/storage-node
```

#### Use Client
```bash
# Upload files
./build/client -cmd upload -file myfile.txt -path /local/path/myfile.txt

# Download files
./build/client -cmd download -file myfile.txt -path /local/path/downloaded.txt

# List files
./build/client -cmd list

# Get file versions
./build/client -cmd versions -file myfile.txt
```

#### Recovery Operations
```bash
# Check system consistency
./build/coordinator recovery check

# Manually replicate files
./build/coordinator recovery replicate file1.txt file2.txt

# Clean up orphaned replicas
./build/coordinator recovery cleanup-orphaned

# Configure automatic recovery
./build/coordinator recovery auto-config 6h true true
```

## Features

### Core Functionality
- ✅ **Distributed File Storage**: Files are automatically replicated across multiple storage nodes
- ✅ **File Versioning**: Multiple versions of files are maintained with cleanup policies
- ✅ **Health Monitoring**: Continuous monitoring of storage node health and availability
- ✅ **REST API**: Complete HTTP API for all operations
- ✅ **gRPC Communication**: High-performance communication between coordinator and storage nodes

### Recovery & Maintenance
- ✅ **Consistency Checking**: Comprehensive verification of replica count and data integrity
- ✅ **Automatic Re-replication**: Intelligent re-creation of replicas when nodes fail
- ✅ **Orphaned Replica Cleanup**: Automatic cleanup of replicas on failed nodes
- ✅ **Corrupted Data Detection**: Checksum-based detection and handling of data corruption
- ✅ **Scheduled Recovery**: Background service for automated maintenance operations
- ✅ **Manual Recovery Tools**: CLI and API tools for manual intervention

### Configuration & Management
- ✅ **Flexible Configuration**: Environment-based configuration for all components
- ✅ **Multiple Storage Backends**: Support for filesystem and MinIO object storage
- ✅ **Configurable Replication**: Adjustable replication factors and policies
- ✅ **Comprehensive Logging**: Detailed logging for monitoring and troubleshooting

## System Architecture

### High-Level Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Web Dashboard │    │   CLI Client    │    │  Client Library │
│   (React/Next)  │    │   (Go Binary)   │    │   (Go Package)  │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          └──────────────────────┼──────────────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │   Coordinator Service   │
                    │   - REST API Server     │
                    │   - File Management     │
                    │   - Health Monitoring   │
                    │   - Recovery Service    │
                    └────────────┬────────────┘
                                 │
                    ┌────────────▼────────────┐
                    │   PostgreSQL Database   │
                    │   - File Metadata       │
                    │   - Replica Tracking    │
                    │   - Node Registry       │
                    │   - Version History     │
                    └─────────────────────────┘
                                 │
          ┌──────────────────────┼──────────────────────┐
          │                      │                      │
┌─────────▼───────┐    ┌─────────▼───────┐    ┌─────────▼───────┐
│  Storage Node 1 │    │  Storage Node 2 │    │  Storage Node N │
│  - gRPC Server  │    │  - gRPC Server  │    │  - gRPC Server  │
│  - File Storage │    │  - File Storage │    │  - File Storage │
│  - Health Check │    │  - Health Check │    │  - Health Check │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### Component Interaction Flow

1. **File Upload**: Client → Coordinator → Multiple Storage Nodes
2. **File Download**: Client → Coordinator → Best Available Storage Node
3. **Health Monitoring**: Coordinator ↔ All Storage Nodes (periodic)
4. **Recovery**: Coordinator detects failures → Re-replicates files

## File Storage Architecture

### **Where Files Are Actually Stored**

This distributed backup system stores files across **multiple storage nodes** for redundancy and fault tolerance:

```
📁 File Storage Distribution:
┌─────────────────────────────────────────────────────────────────┐
│                    Coordinator Database                         │
│  ┌─────────────────────────────────────────────────────────────┐│
│  │ File Metadata:                                              ││
│  │ • filename: "document.pdf"                                  ││
│  │ • file_size: 1024 bytes                                     ││
│  │ • file_hash: "sha256:abc123..."                             ││
│  │ • created_at: "2025-10-09T15:07:20Z"                       ││
│  │                                                             ││
│  │ Replica Locations:                                          ││
│  │ • Node-1: ./storage/document.pdf                            ││
│  │ • Node-2: ./storage/document.pdf                            ││
│  │ • Node-3: ./storage/document.pdf                            ││
│  └─────────────────────────────────────────────────────────────┘│
└─────────────────────────────────────────────────────────────────┘

┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  Storage Node 1 │    │  Storage Node 2 │    │  Storage Node 3 │
│                 │    │                 │    │                 │
│ 📁 ./storage/   │    │ 📁 ./storage/   │    │ 📁 ./storage/   │
│ ├─ document.pdf │    │ ├─ document.pdf │    │ ├─ document.pdf │
│ ├─ image.jpg    │    │ ├─ image.jpg    │    │ ├─ image.jpg    │
│ └─ data.txt     │    │ └─ data.txt     │    │ └─ data.txt     │
│                 │    │                 │    │                 │
│ Port: 9090      │    │ Port: 9091      │    │ Port: 9092      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

### **Storage Locations by Component**

#### **1. Coordinator Service**
- **Database**: PostgreSQL stores file metadata, replica locations, and system state
- **No file data**: Coordinator only manages metadata, not actual file content
- **Location**: Database configured via `DATABASE_URL` environment variable

#### **2. Storage Nodes**
- **File Storage**: Each node stores actual file data in its local filesystem
- **Default Location**: `./storage/` directory (configurable via `STORAGE_PATH`)
- **Replication**: Each file is stored on multiple nodes (default: 3 replicas)
- **File Organization**: Files stored with their original names

#### **3. Client Applications**
- **No Storage**: Clients don't store files locally (except during upload/download)
- **Temporary**: Files only exist in memory during transfer operations

### **File Lifecycle and Storage Flow**

#### **Upload Process:**
```
1. Client uploads file → Coordinator
2. Coordinator calculates file hash and metadata
3. Coordinator selects N storage nodes (default: 3)
4. File is replicated to each selected node:
   • Node-1: saves to ./storage/filename
   • Node-2: saves to ./storage/filename  
   • Node-3: saves to ./storage/filename
5. Coordinator records replica locations in database
6. Upload confirmed to client
```

#### **Download Process:**
```
1. Client requests file → Coordinator
2. Coordinator queries database for replica locations
3. Coordinator selects best available storage node
4. File retrieved from node's ./storage/filename
5. File streamed back to client
```

#### **Storage Node Directory Structure:**
```
storage-node-1/
├── storage/           # Actual file storage (STORAGE_PATH)
│   ├── document.pdf   # User uploaded files
│   ├── image.jpg      # Each file replicated from coordinator
│   └── data.txt       # Files stored with original names
├── logs/              # Node operation logs
└── config/            # Node configuration files

storage-node-2/
├── storage/           # Independent copy of files
│   ├── document.pdf   # Same files, different physical storage
│   ├── image.jpg      # Provides redundancy and fault tolerance
│   └── data.txt       # Can serve files if other nodes fail
└── ...

storage-node-3/
├── storage/           # Third replica for high availability
│   ├── document.pdf   # Complete copy of all files
│   ├── image.jpg      # Ensures data survives multiple node failures
│   └── data.txt       # Load balancing across nodes
└── ...
```

### **Data Persistence and Durability**

#### **Fault Tolerance:**
- **Multiple Replicas**: Each file stored on 3+ nodes by default
- **Node Failure**: System continues operating with remaining nodes
- **Automatic Recovery**: Failed replicas automatically recreated on healthy nodes
- **Data Integrity**: SHA256 checksums verify file integrity across replicas

#### **Storage Backends Supported:**
- **Filesystem** (default): Local disk storage on each node
- **MinIO**: S3-compatible object storage (configurable)
- **Extensible**: New backends can be added via `StorageBackend` interface

#### **Scalability:**
- **Horizontal**: Add more storage nodes to increase capacity
- **Vertical**: Increase disk space on existing nodes
- **Load Distribution**: Files distributed across all available nodes

### **Storage Configuration**

#### **Storage Node Configuration:**
```bash
# Environment Variables
STORAGE_PATH=./storage          # Where files are stored locally
STORAGE_TYPE=filesystem         # Storage backend type
MAX_STORAGE=10737418240        # Maximum storage (10GB)
NODE_ID=unique-node-identifier # Unique identifier for this node
```

#### **Coordinator Configuration:**
```bash
# Database for metadata
DATABASE_URL=postgresql://user:pass@host:port/dbname

# Replication settings
DEFAULT_REPLICATION_FACTOR=3   # How many copies of each file
```

### **Storage Monitoring**

#### **Disk Usage Tracking:**
- Each storage node reports disk usage to coordinator
- Dashboard displays storage utilization per node
- Alerts when nodes approach capacity limits

#### **Health Monitoring:**
- Periodic health checks verify node availability
- File integrity checks using checksums
- Automatic detection of corrupted or missing files

#### **Recovery Operations:**
- **Consistency Checks**: Verify all files have required replicas
- **Re-replication**: Create new replicas when nodes fail
- **Cleanup**: Remove orphaned replicas from failed nodes

### **File Management Operations**

#### **File Versioning:**
```
File: document.pdf
├── Version 1: ./storage/document.pdf (original upload)
├── Version 2: ./storage/document.pdf (overwrites v1)
└── Version 3: ./storage/document.pdf (overwrites v2)

Database tracks:
• Current version metadata
• Version history and timestamps
• Replica locations for each version
```

#### **File Deletion:**
```
1. Client requests file deletion → Coordinator
2. Coordinator marks file as deleted in database
3. Coordinator sends delete commands to all replica nodes
4. Each node removes file from ./storage/ directory
5. Database records are cleaned up
6. Deletion confirmed to client
```

#### **Storage Space Management:**
```
Per Node Monitoring:
├── Total Capacity: 10GB (configurable)
├── Used Space: 2.5GB (files in ./storage/)
├── Available: 7.5GB (remaining capacity)
└── Usage: 25% (reported to coordinator)

Coordinator Actions:
• Tracks usage across all nodes
• Prevents uploads when nodes near capacity
• Balances new files across nodes with most space
```

### **Data Flow Examples**

#### **Example 1: Upload "presentation.pptx" (5MB)**
```
Step 1: Client → Coordinator
POST /api/v1/upload
Content: presentation.pptx (5MB binary data)

Step 2: Coordinator Processing
• Calculates SHA256: "def456..."
• Selects 3 healthy nodes: [Node-1, Node-2, Node-3]
• Creates database record: file_id=123

Step 3: Coordinator → Storage Nodes
gRPC calls to each node:
• Node-1: StoreFile("presentation.pptx", data) → ./storage/presentation.pptx
• Node-2: StoreFile("presentation.pptx", data) → ./storage/presentation.pptx  
• Node-3: StoreFile("presentation.pptx", data) → ./storage/presentation.pptx

Step 4: Database Updates
INSERT INTO file_replicas:
• (file_id=123, node_id="Node-1", storage_path="presentation.pptx")
• (file_id=123, node_id="Node-2", storage_path="presentation.pptx")
• (file_id=123, node_id="Node-3", storage_path="presentation.pptx")

Result: File exists in 3 locations + metadata in database
```

#### **Example 2: Download "presentation.pptx"**
```
Step 1: Client → Coordinator
GET /api/v1/download/presentation.pptx

Step 2: Coordinator Processing
• Queries database for file_id and replica locations
• Finds replicas on: [Node-1, Node-2, Node-3]
• Selects Node-2 (best health/performance)

Step 3: Coordinator → Storage Node
gRPC call: Node-2.RetrieveFile("presentation.pptx")
• Node-2 reads ./storage/presentation.pptx
• Returns file data + checksum verification

Step 4: Coordinator → Client
• Streams file data back to client
• Sets proper HTTP headers (filename, size, type)
• Client receives presentation.pptx
```

#### **Example 3: Node Failure Recovery**
```
Scenario: Node-2 fails (hardware/network issue)

Step 1: Health Check Detection
• Coordinator detects Node-2 unresponsive
• Marks Node-2 as unhealthy in database
• Files on Node-2 now under-replicated

Step 2: Recovery Process
• Scans all files with replicas on Node-2
• presentation.pptx now has only 2 replicas (Node-1, Node-3)
• Selects Node-4 as replacement

Step 3: Re-replication
• Downloads presentation.pptx from Node-1
• Uploads copy to Node-4: ./storage/presentation.pptx
• Updates database: adds replica record for Node-4
• Removes failed replica record for Node-2

Result: File restored to 3 replicas, system fully redundant
```

### **Storage Architecture Benefits**

#### **Advantages of This Design:**
- ✅ **True Distributed Storage**: Files physically distributed across nodes
- ✅ **Fault Tolerance**: Survives multiple node failures
- ✅ **Load Balancing**: Downloads served from different nodes
- ✅ **Scalability**: Add nodes to increase capacity
- ✅ **Data Integrity**: Checksum verification prevents corruption
- ✅ **Cost Effective**: Uses local storage instead of expensive cloud storage

#### **Comparison with Cloud Storage:**
| Feature | This System | AWS S3 | Google Cloud |
|---------|-------------|---------|--------------|
| **Cost** | Free (local hardware) | $0.023/GB/month | $0.020/GB/month |
| **Redundancy** | 3+ replicas | 99.999999999% | 99.999999999% |
| **Control** | Full control | Limited | Limited |
| **Scalability** | Add nodes | Unlimited | Unlimited |
| **Learning** | Full system understanding | Black box | Black box |

### **Important Notes**

#### **Local Development:**
- Files stored in `./storage/` directories on each node
- Each node maintains independent copy of all files
- Database tracks which nodes have which files
- Perfect for learning distributed systems concepts

#### **Production Deployment:**
- Use persistent volumes for storage directories
- Configure backup strategies for storage node data
- Monitor disk space and plan capacity accordingly
- Consider cloud storage backends for unlimited scale

#### **Data Recovery:**
- Files can be recovered as long as one replica exists
- Database backup essential for replica location tracking
- Multiple node failures handled gracefully up to replication factor
- Recovery operations can recreate missing replicas automatically

## API Documentation

### File Operations

#### Upload File
```http
POST /api/v1/upload
Content-Type: multipart/form-data

Form Data:
- file: [binary file data]
- filename: "document.pdf" (optional)
```

**Response:**
```json
{
  "success": true,
  "message": "File uploaded successfully",
  "filename": "document.pdf",
  "size": 1024,
  "replicas": 3
}
```

#### Download File
```http
GET /api/v1/download/{filename}
```

**Response:** Binary file data with appropriate headers
```http
Content-Type: application/octet-stream
Content-Disposition: attachment; filename="document.pdf"
Content-Length: 1024
```

#### List Files
```http
GET /api/v1/files
```

**Response:**
```json
{
  "success": true,
  "count": 2,
  "files": [
    {
      "filename": "document.pdf",
      "original_name": "document.pdf",
      "file_size": 1024,
      "created_at": "2025-10-09T15:07:20.090758Z",
      "replica_count": 3,
      "version_count": 1,
      "file_hash": "sha256:abc123..."
    }
  ]
}
```

### System Monitoring

#### Health Check
```http
GET /api/v1/health
```

**Response:**
```json
{
  "healthy": true,
  "total_nodes": 3,
  "healthy_nodes": 3,
  "failed_nodes": 0,
  "file_count": 10,
  "uptime": "2h30m15s",
  "timestamp": "2025-10-09T15:07:20Z",
  "service": "coordinator",
  "version": "1.0.0"
}
```

#### System Metrics
```http
GET /api/v1/metrics
```

**Response:**
```json
{
  "success": true,
  "metrics": {
    "file_uploads": 25,
    "file_downloads": 45,
    "upload_errors": 1,
    "download_errors": 0,
    "healthy_nodes": 3,
    "total_files": 10,
    "total_replicas": 30,
    "storage_usage_bytes": 1048576,
    "avg_upload_time_ms": 250,
    "avg_download_time_ms": 150,
    "uptime": "2h30m15s"
  }
}
```

#### List Storage Nodes
```http
GET /api/v1/nodes
```

**Response:**
```json
{
  "success": true,
  "nodes": [
    {
      "id": "node-1",
      "address": "localhost",
      "port": 9090,
      "healthy": true,
      "disk_usage": 75,
      "last_heartbeat": "2025-10-09T15:07:20Z"
    }
  ]
}
```

### Recovery Operations

#### Check System Consistency
```http
GET /api/v1/maintenance/check-consistency
```

**Response:**
```json
{
  "success": true,
  "total_files": 10,
  "under_replicated": 1,
  "corrupted_files": 0,
  "orphaned_replicas": 2,
  "issues": [
    {
      "file": "document.pdf",
      "issue": "under_replicated",
      "current_replicas": 2,
      "target_replicas": 3
    }
  ]
}
```

#### Manual File Replication
```http
POST /api/v1/maintenance/replicate-files
Content-Type: application/json

{
  "files": ["document.pdf", "image.jpg"]
}
```

**Response:**
```json
{
  "success": true,
  "replicated_files": 2,
  "failed_files": 0,
  "details": [
    {
      "file": "document.pdf",
      "status": "success",
      "new_replicas": 1
    }
  ]
}
```

## Usage Examples

### Using cURL

```bash
# Upload a file
curl -X POST -F "file=@document.pdf" http://localhost:8080/api/v1/upload

# Download a file
curl -O http://localhost:8080/api/v1/download/document.pdf

# List all files
curl http://localhost:8080/api/v1/files

# Check system health
curl http://localhost:8080/api/v1/health

# Get system metrics
curl http://localhost:8080/api/v1/metrics
```

### Using the Go Client Library

```go
package main

import (
    "log"
    "distributed-backup-recovery/pkg/client"
)

func main() {
    // Create client
    c := client.NewBackupClient("localhost", 8080)
    
    // Upload file
    err := c.Upload("document.pdf", "/path/to/document.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // Download file
    err = c.Download("document.pdf", "/path/to/downloaded.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // List files
    files, err := c.List()
    if err != nil {
        log.Fatal(err)
    }
    
    for _, file := range files {
        log.Printf("File: %s, Size: %d, Replicas: %d", 
            file.Filename, file.FileSize, file.ReplicaCount)
    }
}
```

### Using the CLI Tool

```bash
# Upload files
./client -cmd upload -file document.pdf -path /local/path/document.pdf

# Download files  
./client -cmd download -file document.pdf -path /local/path/downloaded.pdf

# List all files
./client -cmd list

# Get file versions
./client -cmd versions -file document.pdf
```




## Deployment Guide

### Production Deployment with Docker

1. **Create docker-compose.yml:**
```yaml
version: '3.8'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: backup_system
      POSTGRES_USER: backup_user
      POSTGRES_PASSWORD: secure_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  coordinator:
    build: .
    command: ./coordinator
    environment:
      DATABASE_URL: "postgres://backup_user:secure_password@postgres:5432/backup_system?sslmode=disable"
      COORDINATOR_PORT: 8080
      DEFAULT_REPLICATION_FACTOR: 3
    ports:
      - "8080:8080"
    depends_on:
      - postgres

  storage-node-1:
    build: .
    command: ./storage-node
    environment:
      NODE_ID: storage-node-1
      STORAGE_PORT: 9090
      STORAGE_PATH: /data
      COORDINATOR_ADDRESS: coordinator:8080
    volumes:
      - storage1_data:/data
    ports:
      - "9091:9090"

  storage-node-2:
    build: .
    command: ./storage-node
    environment:
      NODE_ID: storage-node-2
      STORAGE_PORT: 9090
      STORAGE_PATH: /data
      COORDINATOR_ADDRESS: coordinator:8080
    volumes:
      - storage2_data:/data
    ports:
      - "9092:9090"

  storage-node-3:
    build: .
    command: ./storage-node
    environment:
      NODE_ID: storage-node-3
      STORAGE_PORT: 9090
      STORAGE_PATH: /data
      COORDINATOR_ADDRESS: coordinator:8080
    volumes:
      - storage3_data:/data
    ports:
      - "9093:9090"

volumes:
  postgres_data:
  storage1_data:
  storage2_data:
  storage3_data:
```

2. **Create Dockerfile:**
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o coordinator ./cmd/coordinator
RUN go build -o storage-node ./cmd/storage-node
RUN go build -o client ./cmd/client

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/coordinator .
COPY --from=builder /app/storage-node .
COPY --from=builder /app/client .
COPY --from=builder /app/web/out ./web/out
```

3. **Deploy:**
```bash
docker-compose up -d
```

### Environment Variables Reference

#### Coordinator Service
| Variable | Default | Description |
|----------|---------|-------------|
| `COORDINATOR_ADDRESS` | `0.0.0.0` | Server bind address |
| `COORDINATOR_PORT` | `8080` | Server port |
| `DATABASE_URL` | Required | PostgreSQL connection string |
| `DEFAULT_REPLICATION_FACTOR` | `3` | Number of replicas per file |
| `LOG_LEVEL` | `INFO` | Logging level (DEBUG, INFO, WARN, ERROR) |

#### Storage Node Service
| Variable | Default | Description |
|----------|---------|-------------|
| `NODE_ID` | Required | Unique node identifier |
| `STORAGE_ADDRESS` | `0.0.0.0` | Node bind address |
| `STORAGE_PORT` | `9090` | Node port |
| `STORAGE_TYPE` | `filesystem` | Backend type (filesystem, minio) |
| `STORAGE_PATH` | `./storage` | Local storage directory |
| `COORDINATOR_ADDRESS` | `localhost:8080` | Coordinator address |

#### Client Configuration
| Variable | Default | Description |
|----------|---------|-------------|
| `BACKUP_COORDINATOR_ADDRESS` | `localhost` | Coordinator address |
| `BACKUP_COORDINATOR_PORT` | `8080` | Coordinator port |
| `BACKUP_MAX_RETRIES` | `3` | Maximum retry attempts |
| `BACKUP_TIMEOUT` | `30s` | Request timeout |

## Troubleshooting

### Common Issues

#### 1. Database Connection Errors
**Error:** `failed to connect to database`
**Solution:**
- Verify PostgreSQL is running and accessible
- Check DATABASE_URL format: `postgres://user:password@host:port/dbname?sslmode=disable`
- Ensure database exists and user has proper permissions

#### 2. Storage Node Connection Issues
**Error:** `no storage nodes available for replication`
**Solution:**
- Check storage nodes are running and healthy
- Verify network connectivity between coordinator and storage nodes
- Check storage node logs for startup errors
- Ensure NODE_ID is unique for each storage node

#### 3. File Upload Failures
**Error:** `failed to create minimum required replicas`
**Solution:**
- Ensure at least one storage node is healthy
- Check available disk space on storage nodes
- Verify file permissions in storage directories
- Check coordinator logs for detailed error messages

#### 4. Dashboard Not Loading
**Error:** Dashboard shows blank page or errors
**Solution:**
- Verify coordinator is running on correct port
- Check browser console for JavaScript errors
- Ensure web assets are built: `scripts/build-dashboard.sh`
- Clear browser cache and reload

#### 5. High Memory Usage
**Issue:** System consuming excessive memory
**Solution:**
- Adjust database connection pool settings
- Monitor file upload sizes and implement limits
- Check for memory leaks in long-running processes
- Consider horizontal scaling with more nodes

### Performance Tuning

#### Database Optimization
```sql
-- Create indexes for better query performance
CREATE INDEX idx_files_filename ON files(filename);
CREATE INDEX idx_replicas_file_id ON file_replicas(file_id);
CREATE INDEX idx_replicas_node_id ON file_replicas(node_id);
CREATE INDEX idx_versions_file_id ON file_versions(file_id);
```

#### Connection Pool Settings
```go
// Adjust based on your workload
sqlDB.SetMaxOpenConns(25)     // Maximum concurrent connections
sqlDB.SetMaxIdleConns(5)      // Idle connections to keep
sqlDB.SetConnMaxLifetime(5 * time.Minute) // Connection lifetime
```

#### Storage Node Optimization
- Use SSD storage for better I/O performance
- Implement file compression for space efficiency
- Configure appropriate disk space monitoring
- Use dedicated network for inter-node communication

### Monitoring and Alerting

#### Key Metrics to Monitor
- **Node Health**: Percentage of healthy storage nodes
- **Replication Status**: Files with insufficient replicas
- **Storage Usage**: Disk space utilization per node
- **Request Latency**: Upload/download response times
- **Error Rates**: Failed operations percentage

#### Log Analysis
```bash
# Monitor coordinator logs
tail -f coordinator.log | grep ERROR

# Check storage node health
curl http://localhost:8080/api/v1/nodes

# Monitor system metrics
curl http://localhost:8080/api/v1/metrics
```

## Security Considerations

### Network Security
- Use TLS/SSL for all HTTP communications in production
- Implement proper firewall rules between components
- Consider VPN or private networks for inter-node communication

### Authentication & Authorization
- Implement API key authentication for production use
- Add role-based access control for different operations
- Secure database connections with proper credentials

### Data Protection
- Enable encryption at rest for sensitive files
- Implement checksum verification for data integrity
- Regular backup of metadata database
- Secure storage of configuration files and secrets

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Support

For support and questions:
- Create an issue in the GitHub repository
- Check the troubleshooting section above
- Review the API documentation for usage examples

---

**Built with ❤️ using Go, PostgreSQL, and React**