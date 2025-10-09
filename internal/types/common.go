package types

import "time"

// StorageNode represents a storage node in the system
type StorageNode struct {
	ID          string `json:"id"`
	Address     string `json:"address"`
	Port        int    `json:"port"`
	StorageType string `json:"storage_type"`
}

// NodeStatus represents the health status of a storage node
type NodeStatus struct {
	NodeID        string    `json:"node_id"`
	IsHealthy     bool      `json:"is_healthy"`
	DiskUsage     float64   `json:"disk_usage_percent"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}