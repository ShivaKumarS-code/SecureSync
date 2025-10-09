package interfaces

import (
	"distributed-backup-recovery/internal/types"
	"time"
)

// StorageNodeService defines the storage node service interface
type StorageNodeService interface {
	// File operations
	StoreFile(filename string, data []byte) error
	RetrieveFile(filename string) ([]byte, error)
	DeleteFile(filename string) error
	ListFiles() ([]string, error)
	FileExists(filename string) bool
	
	// Node information
	GetNodeInfo() NodeInfo
	GetNodeStatus() types.NodeStatus
	
	// Service lifecycle
	Start() error
	Stop() error
}

// StorageBackend defines the interface for different storage implementations
type StorageBackend interface {
	Write(path string, data []byte) error
	Read(path string) ([]byte, error)
	Delete(path string) error
	Exists(path string) bool
	List() ([]string, error)
	GetSize(path string) (int64, error)
	GetChecksum(path string) (string, error)
}



// NodeInfo provides detailed information about a storage node
type NodeInfo struct {
	NodeID      string    `json:"node_id"`
	Address     string    `json:"address"`
	Port        int       `json:"port"`
	StorageType string    `json:"storage_type"`
	Version     string    `json:"version"`
	StartTime   time.Time `json:"start_time"`
	Capacity    int64     `json:"capacity"`
	Used        int64     `json:"used"`
	Available   int64     `json:"available"`
}

// FileInfo represents basic file information on a storage node
type FileInfo struct {
	Filename   string    `json:"filename"`
	Size       int64     `json:"size"`
	Hash       string    `json:"hash"`
	CreatedAt  time.Time `json:"created_at"`
	ModifiedAt time.Time `json:"modified_at"`
}