package config

import (
	"os"
	"strconv"
	"time"
)

// StorageNodeConfig holds configuration for storage node service
type StorageNodeConfig struct {
	// Node identification
	NodeID  string `json:"node_id"`
	Address string `json:"address"`
	Port    int    `json:"port"`
	
	// Storage configuration
	StorageType string `json:"storage_type"` // 'filesystem' or 'minio'
	StoragePath string `json:"storage_path"`
	MaxStorage  int64  `json:"max_storage"` // Maximum storage in bytes
	
	// Coordinator connection
	CoordinatorAddress string        `json:"coordinator_address"`
	CoordinatorPort    int           `json:"coordinator_port"`
	HeartbeatInterval  time.Duration `json:"heartbeat_interval"`
	
	// MinIO configuration (if using MinIO)
	MinIOEndpoint   string `json:"minio_endpoint"`
	MinIOAccessKey  string `json:"minio_access_key"`
	MinIOSecretKey  string `json:"minio_secret_key"`
	MinIOBucketName string `json:"minio_bucket_name"`
	MinIOSecure     bool   `json:"minio_secure"`
	
	// Performance settings
	MaxConcurrentOps int `json:"max_concurrent_ops"`
	BufferSize       int `json:"buffer_size"`
	
	// Logging
	LogLevel string `json:"log_level"`
	LogFile  string `json:"log_file"`
}

// LoadStorageNodeConfig loads storage node configuration from environment variables
func LoadStorageNodeConfig() (*StorageNodeConfig, error) {
	config := &StorageNodeConfig{
		// Default values
		NodeID:             generateNodeID(),
		Address:            "0.0.0.0",
		Port:               9090,
		StorageType:        "filesystem",
		StoragePath:        "./storage",
		MaxStorage:         10 * 1024 * 1024 * 1024, // 10GB
		CoordinatorAddress: "localhost",
		CoordinatorPort:    8080,
		HeartbeatInterval:  30 * time.Second,
		MinIOEndpoint:      "localhost:9000",
		MinIOAccessKey:     "minioadmin",
		MinIOSecretKey:     "minioadmin",
		MinIOBucketName:    "backup-storage",
		MinIOSecure:        false,
		MaxConcurrentOps:   10,
		BufferSize:         64 * 1024, // 64KB
		LogLevel:           "info",
		LogFile:            "",
	}
	
	// Override with environment variables
	if nodeID := os.Getenv("NODE_ID"); nodeID != "" {
		config.NodeID = nodeID
	}
	
	if addr := os.Getenv("STORAGE_ADDRESS"); addr != "" {
		config.Address = addr
	}
	
	if portStr := os.Getenv("STORAGE_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			config.Port = port
		}
	}
	
	if storageType := os.Getenv("STORAGE_TYPE"); storageType != "" {
		config.StorageType = storageType
	}
	
	if storagePath := os.Getenv("STORAGE_PATH"); storagePath != "" {
		config.StoragePath = storagePath
	}
	
	if maxStorageStr := os.Getenv("MAX_STORAGE"); maxStorageStr != "" {
		if maxStorage, err := strconv.ParseInt(maxStorageStr, 10, 64); err == nil {
			config.MaxStorage = maxStorage
		}
	}
	
	if coordAddr := os.Getenv("COORDINATOR_ADDRESS"); coordAddr != "" {
		config.CoordinatorAddress = coordAddr
	}
	
	if coordPortStr := os.Getenv("COORDINATOR_PORT"); coordPortStr != "" {
		if coordPort, err := strconv.Atoi(coordPortStr); err == nil {
			config.CoordinatorPort = coordPort
		}
	}
	
	if heartbeatStr := os.Getenv("HEARTBEAT_INTERVAL"); heartbeatStr != "" {
		if interval, err := time.ParseDuration(heartbeatStr); err == nil {
			config.HeartbeatInterval = interval
		}
	}
	
	// MinIO configuration
	if endpoint := os.Getenv("MINIO_ENDPOINT"); endpoint != "" {
		config.MinIOEndpoint = endpoint
	}
	
	if accessKey := os.Getenv("MINIO_ACCESS_KEY"); accessKey != "" {
		config.MinIOAccessKey = accessKey
	}
	
	if secretKey := os.Getenv("MINIO_SECRET_KEY"); secretKey != "" {
		config.MinIOSecretKey = secretKey
	}
	
	if bucketName := os.Getenv("MINIO_BUCKET_NAME"); bucketName != "" {
		config.MinIOBucketName = bucketName
	}
	
	if secureStr := os.Getenv("MINIO_SECURE"); secureStr != "" {
		if secure, err := strconv.ParseBool(secureStr); err == nil {
			config.MinIOSecure = secure
		}
	}
	
	if maxOpsStr := os.Getenv("MAX_CONCURRENT_OPS"); maxOpsStr != "" {
		if maxOps, err := strconv.Atoi(maxOpsStr); err == nil {
			config.MaxConcurrentOps = maxOps
		}
	}
	
	if bufferSizeStr := os.Getenv("BUFFER_SIZE"); bufferSizeStr != "" {
		if bufferSize, err := strconv.Atoi(bufferSizeStr); err == nil {
			config.BufferSize = bufferSize
		}
	}
	
	if logLevel := os.Getenv("LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}
	
	if logFile := os.Getenv("LOG_FILE"); logFile != "" {
		config.LogFile = logFile
	}
	
	return config, nil
}

// generateNodeID creates a unique node ID based on hostname and timestamp
func generateNodeID() string {
	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}
	return hostname + "-" + strconv.FormatInt(time.Now().Unix(), 10)
}