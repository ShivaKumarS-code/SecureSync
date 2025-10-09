package models

import (
	"fmt"
	"time"
)

// StorageNode represents a storage node in the system
type StorageNode struct {
	ID            string    `json:"id"`
	Address       string    `json:"address"`
	Port          int       `json:"port"`
	StorageType   string    `json:"storage_type"` // "filesystem" or "minio"
	Status        string    `json:"status"`       // "active", "inactive", "failed"
	LastHeartbeat time.Time `json:"last_heartbeat"`
	DiskUsage     float64   `json:"disk_usage_percent,omitempty"`
}

// NodeStatus represents the health status of a storage node
type NodeStatus struct {
	NodeID        string    `json:"node_id"`
	IsHealthy     bool      `json:"is_healthy"`
	DiskUsage     float64   `json:"disk_usage_percent"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
	ResponseTime  int64     `json:"response_time_ms,omitempty"`
	ErrorMessage  string    `json:"error_message,omitempty"`
}

// NodeInfo represents detailed information about a storage node
type NodeInfo struct {
	NodeID       string  `json:"node_id"`
	Address      string  `json:"address"`
	Port         int     `json:"port"`
	StorageType  string  `json:"storage_type"`
	TotalSpace   int64   `json:"total_space_bytes"`
	UsedSpace    int64   `json:"used_space_bytes"`
	AvailSpace   int64   `json:"available_space_bytes"`
	DiskUsage    float64 `json:"disk_usage_percent"`
	FileCount    int     `json:"file_count"`
	Version      string  `json:"version"`
	Uptime       int64   `json:"uptime_seconds"`
}

// IsHealthy checks if the node is considered healthy
func (n *StorageNode) IsHealthy(maxHeartbeatAge time.Duration) bool {
	return n.Status == "active" && time.Since(n.LastHeartbeat) <= maxHeartbeatAge
}

// GetEndpoint returns the full endpoint address for the node
func (n *StorageNode) GetEndpoint() string {
	return fmt.Sprintf("%s:%d", n.Address, n.Port)
}