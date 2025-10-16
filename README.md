# 🔐 SecureSync: Distributed Storage Made Simple

<p align="center">
  <img src="https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go">
  <img src="https://img.shields.io/badge/Next.js-000000?style=for-the-badge&logo=nextdotjs&logoColor=white" alt="Next.js">
  <img src="https://img.shields.io/badge/PostgreSQL-316192?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL">
  <img src="https://img.shields.io/badge/gRPC-4285F4?style=for-the-badge&logo=google&logoColor=white" alt="gRPC">
  <img src="https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker">
</p>

**SecureSync** is a robust distributed storage solution that automatically replicates your files across multiple nodes, ensuring your data stays safe even when hardware fails. With intelligent recovery mechanisms, real-time monitoring, and a beautiful web dashboard.

---

## 🛠️ Tech Stack

<table>
  <tr>
    <td><b>🎨 Frontend</b></td>
    <td>Next.js, React, TypeScript, Tailwind CSS</td>
  </tr>
  <tr>
    <td><b>⚡ Backend</b></td>
    <td>Go (Golang), gRPC, REST API</td>
  </tr>
  <tr>
    <td><b>💾 Database</b></td>
    <td>PostgreSQL</td>
  </tr>
  <tr>
    <td><b>🗄️ Storage</b></td>
    <td>Local Filesystem, MinIO (S3-compatible)</td>
  </tr>
  <tr>
    <td><b>📦 Deployment</b></td>
    <td>Docker, Docker Compose</td>
  </tr>
</table>

---

## ✨ Features

<ul>
  <li>📦 <b>Distributed Storage</b> - Files automatically replicated across multiple nodes</li>
  <li>🔄 <b>Auto-Recovery</b> - Intelligent re-replication when nodes fail</li>
  <li>📊 <b>Real-Time Dashboard</b> - Beautiful web UI for monitoring and management</li>
  <li>🔍 <b>File Versioning</b> - Track and manage multiple file versions</li>
  <li>💪 <b>Fault Tolerance</b> - Survives multiple node failures gracefully</li>
  <li>⚡ <b>High Performance</b> - gRPC for lightning-fast inter-node communication</li>
  <li>🛡️ <b>Data Integrity</b> - SHA256 checksums verify file correctness</li>
  <li>📱 <b>REST API</b> - Easy integration with any application</li>
</ul>

---

## 🏗️ Architecture

### System Overview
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

---

## 📁 Project Structure

```
📦 distributed-backup-recovery/
├── 📂 cmd/                          # Application entry points
│   ├── 📂 coordinator/              # Coordinator service
│   ├── 📂 storage-node/             # Storage node service
│   └── 📂 client/                   # CLI client
├── 📂 internal/                     # Private application code
│   ├── 📂 config/                   # Configuration management
│   ├── 📂 coordinator/              # Coordinator implementation
│   ├── 📂 storage/                  # Storage node implementation
│   ├── 📂 metrics/                  # Metrics collection
│   ├── 📂 logging/                  # Structured logging
│   └── 📂 interfaces/               # Core interfaces
├── 📂 web/                          # Next.js dashboard
│   ├── 📂 src/                      # React components
│   └── 📄 package.json              # Node dependencies
├── 📂 pkg/                          # Public library code
│   └── 📂 client/                   # Client library
├── 📂 api/                          # API definitions
│   └── 📂 proto/                    # Protocol buffers
└── 📂 scripts/                      # Build & deployment
```

---

## 🚀 Quick Start

### One-Command Setup

**Linux/macOS:**
```bash
# Build everything including dashboard
./scripts/build-dashboard.sh

# Start coordinator
./coordinator
```

**Windows:**
```bash
# Build everything including dashboard
scripts\build-dashboard.bat

# Start coordinator
coordinator.exe
```

**Access Dashboard:**
```
http://localhost:8080/dashboard/
```

### Docker Deployment

```bash
# Start complete system
docker-compose up -d

# View logs
docker-compose logs -f

# Stop system
docker-compose down
```

---

## 📡 API Endpoints

### File Operations

**Upload File**
```http
POST /api/v1/upload
Content-Type: multipart/form-data

Response:
{
  "success": true,
  "filename": "document.pdf",
  "size": 1024,
  "replicas": 3
}
```

**Download File**
```http
GET /api/v1/download/{filename}
```

**List Files**
```http
GET /api/v1/files
```

### System Monitoring

**Health Check**
```http
GET /api/v1/health
```

**System Metrics**
```http
GET /api/v1/metrics
```

**List Storage Nodes**
```http
GET /api/v1/nodes
```

---

## 🎯 Usage Examples

### Using cURL

```bash
# Upload a file
curl -X POST -F "file=@document.pdf" \
  http://localhost:8080/api/v1/upload

# Download a file
curl -O http://localhost:8080/api/v1/download/document.pdf

# Check system health
curl http://localhost:8080/api/v1/health
```

### Using Go Client Library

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
    err := c.Upload("document.pdf", "/path/to/file.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // Download file
    err = c.Download("document.pdf", "/path/to/save.pdf")
    if err != nil {
        log.Fatal(err)
    }
    
    // List all files
    files, err := c.List()
    if err != nil {
        log.Fatal(err)
    }
}
```

### Using CLI

```bash
# Upload files
./client -cmd upload -file doc.pdf -path /local/doc.pdf

# Download files
./client -cmd download -file doc.pdf -path /local/downloaded.pdf

# List all files
./client -cmd list
```

---

## ⚙️ Configuration

### Environment Variables

**Coordinator:**
```bash
COORDINATOR_ADDRESS=0.0.0.0
COORDINATOR_PORT=8080
DATABASE_URL=postgres://user:pass@host:5432/dbname
DEFAULT_REPLICATION_FACTOR=3
```

**Storage Node:**
```bash
NODE_ID=storage-node-1
STORAGE_ADDRESS=0.0.0.0
STORAGE_PORT=9090
STORAGE_TYPE=filesystem
STORAGE_PATH=./storage
COORDINATOR_ADDRESS=localhost:8080
```

**Client:**
```bash
BACKUP_COORDINATOR_ADDRESS=localhost
BACKUP_COORDINATOR_PORT=8080
BACKUP_MAX_RETRIES=3
```

---

## 🔍 How File Storage Works

### Storage Distribution

```
📦 Storage Architecture:

┌─────────────────────────────────────────┐
│     Coordinator (Metadata Only)         │
│  • File info in PostgreSQL              │
│  • Replica locations tracked            │
└─────────────────────────────────────────┘
                    │
    ┌───────────────┼───────────────┐
    ▼               ▼               ▼
┌─────────┐    ┌─────────┐    ┌─────────┐
│ Node 1  │    │ Node 2  │    │ Node 3  │
│         │    │         │    │         │
│📁 Files:│    │📁 Files:│    │📁 Files:│
│ • doc.pdf    │ • doc.pdf    │ • doc.pdf
│ • img.jpg    │ • img.jpg    │ • img.jpg
└─────────┘    └─────────┘    └─────────┘
```

### Data Flow

**Upload Process:**
1. Client uploads file → Coordinator
2. Coordinator calculates file hash
3. File replicated to 3 storage nodes
4. Database updated with locations
5. Upload confirmed to client

**Download Process:**
1. Client requests file → Coordinator
2. Coordinator queries replica locations
3. File retrieved from best available node
4. Checksum verified
5. File streamed to client

**Recovery Process:**
1. Coordinator detects failed node
2. Identifies under-replicated files
3. Selects new storage node
4. Creates new replica
5. Updates database

---

## 🛡️ Fault Tolerance

<table>
  <tr>
    <th>Scenario</th>
    <th>System Response</th>
  </tr>
  <tr>
    <td><b>1 Node Fails</b></td>
    <td>✅ Files served from remaining nodes, auto re-replication</td>
  </tr>
  <tr>
    <td><b>2 Nodes Fail</b></td>
    <td>✅ Files available from last node, urgent re-replication</td>
  </tr>
  <tr>
    <td><b>Corrupted File</b></td>
    <td>✅ Checksum detected, served from healthy replica</td>
  </tr>
</table>

---

## 🐛 Troubleshooting

**"No storage nodes available"**
```bash
curl http://localhost:8080/api/v1/nodes
NODE_ID=node1 STORAGE_PORT=9091 ./storage-node
```

**"Database connection failed"**
```bash
pg_isready -h localhost -p 5432
echo $DATABASE_URL
```

**"Dashboard not loading"**
```bash
./scripts/build-dashboard.sh
curl http://localhost:8080/dashboard/
```

---

## 🤝 Contributing

<ul>
  <li>🐛 <b>Report Bugs</b> - Found an issue? Let us know!</li>
  <li>💡 <b>Feature Ideas</b> - Suggestions for improvements?</li>
  <li>🔧 <b>Pull Requests</b> - Code contributions welcome</li>
  <li>⭐ <b>Star the Repo</b> - Show your support!</li>
</ul>

---

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <b>Built with ❤️ for Distributed Storage</b><br>
  <i>Making data redundancy simple and accessible.</i>
</p>
