package client

import (
	"time"
)

// BackupClient defines the client interface for interacting with the backup system
type BackupClient interface {
	// File operations
	Upload(filename string, filepath string) error
	Download(filename string, outputPath string) error
	DownloadVersion(filename string, version string, outputPath string) error
	List() ([]FileInfo, error)
	GetVersions(filename string) ([]VersionInfo, error)
	
	// File management
	DeleteFile(filename string) error
	DeleteVersion(filename string, version string) error
	
	// System information
	GetSystemStatus() (SystemStatus, error)
}

// FileInfo represents file information returned by the client
type FileInfo struct {
	Filename    string    `json:"filename"`
	Size        int64     `json:"size"`
	Hash        string    `json:"hash"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Versions    int       `json:"versions"`
	Replicas    int       `json:"replicas"`
}

// VersionInfo represents version information for a file
type VersionInfo struct {
	Version   int       `json:"version"`
	Size      int64     `json:"size"`
	Hash      string    `json:"hash"`
	CreatedAt time.Time `json:"created_at"`
}

// SystemStatus represents the overall system status
type SystemStatus struct {
	TotalNodes     int     `json:"total_nodes"`
	HealthyNodes   int     `json:"healthy_nodes"`
	TotalFiles     int     `json:"total_files"`
	TotalSize      int64   `json:"total_size"`
	ReplicationFactor int  `json:"replication_factor"`
	SystemHealth   string  `json:"system_health"` // 'healthy', 'degraded', 'critical'
}

// UploadOptions provides options for file upload
type UploadOptions struct {
	ReplicationFactor int               `json:"replication_factor,omitempty"`
	Metadata         map[string]string `json:"metadata,omitempty"`
	Overwrite        bool              `json:"overwrite"`
}

// DownloadOptions provides options for file download
type DownloadOptions struct {
	VerifyChecksum bool `json:"verify_checksum"`
	PreferredNodes []string `json:"preferred_nodes,omitempty"`
}