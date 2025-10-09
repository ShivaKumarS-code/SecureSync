package interfaces

import (
	"distributed-backup-recovery/internal/types"
	"time"
)

// CoordinatorService defines the main coordinator service interface
type CoordinatorService interface {
	// File operations
	UploadFile(filename string, data []byte) error
	DownloadFile(filename string) ([]byte, error)
	DownloadFileVersion(filename string, version string) ([]byte, error)
	ListFiles() ([]FileMetadata, error)
	GetFileVersions(filename string) ([]FileVersion, error)
	
	// Service lifecycle
	Start() error
	Stop() error
	HealthCheck() map[string]types.NodeStatus
}

// NodeManager handles storage node management
type NodeManager interface {
	RegisterNode(node types.StorageNode) error
	UnregisterNode(nodeID string) error
	GetAvailableNodes() []types.StorageNode
	GetNode(nodeID string) (types.StorageNode, error)
	CheckNodeHealth(nodeID string) types.NodeStatus
	SelectNodesForReplication(count int) []types.StorageNode
	UpdateNodeStatus(nodeID string, status types.NodeStatus) error
}

// FileMetadata represents file information stored in the system
type FileMetadata struct {
	ID           int       `json:"id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	FileHash     string    `json:"file_hash"`
	FileSize     int64     `json:"file_size"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Replicas     []Replica `json:"replicas"`
	ReplicaCount int       `json:"replica_count"`
	VersionCount int       `json:"version_count"`
}

// FileVersion represents a specific version of a file
type FileVersion struct {
	ID            int       `json:"id"`
	FileID        int       `json:"file_id"`
	VersionNumber int       `json:"version_number"`
	FileHash      string    `json:"file_hash"`
	FileSize      int64     `json:"file_size"`
	CreatedAt     time.Time `json:"created_at"`
}

// Replica represents a file replica on a storage node
type Replica struct {
	ID          int    `json:"id"`
	FileID      int    `json:"file_id"`
	NodeID      string `json:"node_id"`
	StoragePath string `json:"storage_path"`
	CreatedAt   time.Time `json:"created_at"`
}

