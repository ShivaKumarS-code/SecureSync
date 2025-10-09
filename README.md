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
│   └── interfaces/               # Core interfaces and types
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

### Storage Node Service
- Individual storage nodes that store file replicas
- Provides gRPC API for file operations
- Supports local filesystem and MinIO backends
- Reports health status to coordinator

### Client Library & CLI
- Go client library for programmatic access
- Command-line interface for manual operations
- Supports upload, download, listing, and version management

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

## API Documentation

### REST API Endpoints
- `POST /api/v1/upload` - Upload files
- `GET /api/v1/download/{filename}` - Download files
- `GET /api/v1/files` - List all files
- `GET /api/v1/files/{filename}/versions` - Get file versions
- `GET /api/v1/health` - System health check
- `GET /api/v1/nodes` - List storage nodes

### Recovery API
- `GET /api/v1/maintenance/check-consistency` - Check system consistency
- `POST /api/v1/maintenance/replicate-files` - Manually replicate files
- `POST /api/v1/maintenance/cleanup-orphaned` - Clean up orphaned replicas
- `GET /api/v1/maintenance/auto-recovery/config` - Get auto-recovery configuration



