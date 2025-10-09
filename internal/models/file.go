package models

import (
	"time"
)

// FileMetadata represents a file with its metadata and replicas
type FileMetadata struct {
	ID           int       `json:"id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	FileHash     string    `json:"file_hash"`
	FileSize     int64     `json:"file_size"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Replicas     []Replica `json:"replicas"`
	Versions     []FileVersion `json:"versions,omitempty"`
}

// Replica represents a file replica location
type Replica struct {
	ID          int       `json:"id"`
	FileID      int       `json:"file_id"`
	NodeID      string    `json:"node_id"`
	StoragePath string    `json:"storage_path"`
	CreatedAt   time.Time `json:"created_at"`
}

// FileVersion represents a version of a file
type FileVersion struct {
	ID            int       `json:"id"`
	FileID        int       `json:"file_id"`
	VersionNumber int       `json:"version_number"`
	FileHash      string    `json:"file_hash"`
	FileSize      int64     `json:"file_size"`
	CreatedAt     time.Time `json:"created_at"`
}

// FileInfo represents basic file information for listing
type FileInfo struct {
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	FileSize     int64     `json:"file_size"`
	CreatedAt    time.Time `json:"created_at"`
	ReplicaCount int       `json:"replica_count"`
	VersionCount int       `json:"version_count"`
}

// VersionInfo represents version information for a file
type VersionInfo struct {
	VersionNumber int       `json:"version_number"`
	FileSize      int64     `json:"file_size"`
	FileHash      string    `json:"file_hash"`
	CreatedAt     time.Time `json:"created_at"`
}