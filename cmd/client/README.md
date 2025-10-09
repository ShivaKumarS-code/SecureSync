# Backup Client CLI

A command-line interface for the Distributed Backup & Recovery System.

## Installation

Build the client from source:

```bash
go build -o backup-client ./cmd/client
```

## Quick Start

1. Initialize configuration:
```bash
./backup-client config init
```

2. Upload a file:
```bash
./backup-client upload myfile.txt /path/to/local/file.txt
```

3. List all files:
```bash
./backup-client list
```

4. Download a file:
```bash
./backup-client download myfile.txt /path/to/save/file.txt
```

## Commands

### File Operations

- `upload <filename> <local-path>` - Upload a file to the backup system
- `download <filename> <local-path>` - Download a file from the backup system
- `list` - List all files in the backup system
- `versions <filename>` - List all versions of a specific file

### System Operations

- `status` - Show system status and health information
- `config` - Manage client configuration

### Help

- `help` - Show usage information
- `version` - Show version information

## Configuration

The client can be configured using:

1. **Configuration file**: JSON file with client settings
2. **Environment variables**: Override specific settings
3. **Command-line flags**: Override settings for individual commands

### Configuration File

Initialize a default configuration file:
```bash
./backup-client config init
```

This creates `~/.backup-client.json` with default settings. You can specify a custom path:
```bash
./backup-client config init --config /path/to/config.json
```

### Environment Variables

- `BACKUP_COORDINATOR_ADDRESS` - Coordinator server address
- `BACKUP_COORDINATOR_PORT` - Coordinator server port
- `BACKUP_USE_HTTPS` - Use HTTPS for connections
- `BACKUP_REQUEST_TIMEOUT` - Request timeout duration
- `BACKUP_MAX_RETRIES` - Maximum retry attempts
- `BACKUP_API_KEY` - API key for authentication

### Command-Line Options

Global options available for all commands:

- `--config <path>` - Path to configuration file
- `--coordinator <address>` - Coordinator address (e.g., localhost:8080)
- `--timeout <duration>` - Request timeout (e.g., 30s, 1m)
- `--retries <count>` - Maximum retry attempts
- `--verbose` - Enable verbose output
- `--quiet` - Suppress non-error output

## Examples

### Basic Usage

```bash
# Upload a file
./backup-client upload document.pdf /home/user/document.pdf

# Download the latest version
./backup-client download document.pdf /tmp/document.pdf

# List all files
./backup-client list

# Check system status
./backup-client status
```

### Version Management

```bash
# List all versions of a file
./backup-client versions document.pdf

# Download a specific version
./backup-client download document.pdf /tmp/old-document.pdf --version 2
```

### Configuration Management

```bash
# Show current configuration
./backup-client config show

# Use custom configuration file
./backup-client --config /etc/backup-client.json list

# Override coordinator address
./backup-client --coordinator backup.example.com:9090 list
```

### Verbose Output

```bash
# Upload with progress information
./backup-client upload large-file.zip /path/to/large-file.zip --verbose

# Download with detailed information
./backup-client download large-file.zip /tmp/large-file.zip --verbose
```

## Error Handling

The client includes robust error handling and retry logic:

- **Network failures**: Automatic retry with exponential backoff
- **Checksum verification**: Ensures data integrity during transfers
- **Graceful degradation**: Falls back to alternative replicas when needed

## Exit Codes

- `0` - Success
- `1` - General error (configuration, network, etc.)

## Troubleshooting

### Connection Issues

1. Verify coordinator is running:
```bash
./backup-client status
```

2. Check configuration:
```bash
./backup-client config show
```

3. Test with verbose output:
```bash
./backup-client --verbose list
```

### Upload/Download Issues

1. Check file permissions
2. Verify available disk space
3. Enable checksum verification:
```bash
./backup-client upload file.txt /path/to/file.txt --verbose
```

### Configuration Issues

1. Recreate default configuration:
```bash
./backup-client config init
```

2. Use environment variables for testing:
```bash
BACKUP_COORDINATOR_ADDRESS=localhost ./backup-client list
```