# Recovery and Maintenance Functionality

This document describes the recovery and maintenance functionality implemented in the Distributed Backup & Recovery System.

## Overview

The recovery system provides comprehensive tools for maintaining data consistency, handling node failures, and ensuring proper replication across the distributed storage cluster.

## Features

### 1. Replica Consistency Checking

The system can scan all files and verify:
- **Replica Count**: Ensures each file has the target number of replicas
- **Checksum Verification**: Validates data integrity across all replicas
- **Node Health**: Identifies replicas on failed or unreachable nodes

### 2. Automatic Re-replication

When under-replicated files are detected, the system can:
- Automatically create new replicas on healthy nodes
- Select appropriate nodes for replica placement
- Verify data integrity during the replication process

### 3. Cleanup Operations

The system provides cleanup for:
- **Orphaned Replicas**: Remove replica records for files on failed nodes
- **Corrupted Replicas**: Remove and optionally recreate corrupted replicas

### 4. Automatic Recovery Service

A background service that:
- Periodically checks system consistency (default: every 6 hours)
- Automatically re-replicates under-replicated files
- Cleans up orphaned replicas
- Provides configurable recovery policies

## API Endpoints

### Consistency Checking
- `GET /api/v1/maintenance/check-consistency` - Perform full consistency check

### Manual Re-replication
- `POST /api/v1/maintenance/replicate` - Re-replicate specific under-replicated files
- `POST /api/v1/maintenance/replicate-files` - Manually trigger re-replication for specific files

### Cleanup Operations
- `POST /api/v1/maintenance/cleanup-orphaned` - Clean up orphaned replicas
- `POST /api/v1/maintenance/cleanup-corrupted` - Clean up corrupted replicas

### Configuration
- `GET /api/v1/maintenance/target-replicas` - Get target replica count
- `POST /api/v1/maintenance/target-replicas` - Set target replica count

### Auto-Recovery
- `GET /api/v1/maintenance/auto-recovery/config` - Get auto-recovery configuration
- `POST /api/v1/maintenance/auto-recovery/config` - Update auto-recovery configuration
- `POST /api/v1/maintenance/auto-recovery/start` - Start automatic recovery
- `POST /api/v1/maintenance/auto-recovery/stop` - Stop automatic recovery
- `POST /api/v1/maintenance/auto-recovery/trigger` - Trigger immediate recovery cycle

## CLI Commands

The coordinator supports CLI commands for recovery operations:

```bash
# Perform consistency check
./coordinator recovery check

# Manually replicate specific files
./coordinator recovery replicate file1.txt file2.txt

# Clean up orphaned replicas
./coordinator recovery cleanup-orphaned

# Clean up corrupted replicas (optionally recreate)
./coordinator recovery cleanup-corrupted [recreate]

# Set target replica count
./coordinator recovery set-target 3

# Get current target replica count
./coordinator recovery get-target

# Configure auto-recovery
./coordinator recovery auto-config 6h true true

# Start/stop auto-recovery
./coordinator recovery auto-start
./coordinator recovery auto-stop

# Trigger immediate recovery
./coordinator recovery auto-trigger
```

## Configuration

### Target Replicas
The system maintains a configurable target number of replicas for each file (default: 3).

### Auto-Recovery Settings
- **Check Interval**: How often to perform consistency checks (default: 6 hours)
- **Auto Re-replicate**: Whether to automatically create new replicas (default: true)
- **Auto Cleanup Orphaned**: Whether to automatically clean up orphaned replicas (default: true)

## Example Usage

### Basic Consistency Check
```bash
curl http://localhost:8080/api/v1/maintenance/check-consistency
```

### Manual Re-replication
```bash
curl -X POST http://localhost:8080/api/v1/maintenance/replicate-files \
  -H "Content-Type: application/json" \
  -d '{"filenames": ["important-file.txt", "backup.zip"]}'
```

### Configure Auto-Recovery
```bash
curl -X POST http://localhost:8080/api/v1/maintenance/auto-recovery/config \
  -H "Content-Type: application/json" \
  -d '{
    "check_interval": "4h",
    "auto_re_replicate": true,
    "auto_cleanup_orphaned": true
  }'
```

## Monitoring

The consistency check generates detailed reports including:
- Total files checked
- Number of healthy files
- Under-replicated files with details
- Corrupted replicas with checksum information
- Orphaned replicas on failed nodes
- Check duration and performance metrics

Reports can be saved to JSON files for further analysis and monitoring integration.

## Error Handling

The recovery system includes comprehensive error handling:
- Network timeouts and connection failures
- Node unavailability during operations
- Checksum verification failures
- Database consistency issues
- Insufficient storage space

All operations are logged with appropriate severity levels for monitoring and troubleshooting.

## Performance Considerations

- Consistency checks run with configurable concurrency limits
- Large file operations include progress tracking
- Background recovery operations are throttled to avoid system impact
- Database operations use connection pooling and timeouts

## Security

- All gRPC communications can be secured with TLS
- API endpoints support authentication and authorization
- File checksums provide data integrity verification
- Audit logging for all recovery operations