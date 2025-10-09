package config

import (
	"os"
	"strconv"
	"time"
)

// CoordinatorConfig holds configuration for the coordinator service
type CoordinatorConfig struct {
	// Server configuration
	Address string `json:"address"`
	Port    int    `json:"port"`
	
	// Database configuration
	DatabaseURL      string `json:"database_url"`
	DatabaseDriver   string `json:"database_driver"`
	MaxDBConnections int    `json:"max_db_connections"`
	
	// Replication settings
	DefaultReplicationFactor int           `json:"default_replication_factor"`
	HealthCheckInterval      time.Duration `json:"health_check_interval"`
	NodeTimeout              time.Duration `json:"node_timeout"`
	
	// File settings
	MaxFileSize          int64 `json:"max_file_size"`
	VersionRetentionDays int   `json:"version_retention_days"`
	
	// Logging
	LogLevel string `json:"log_level"`
	LogFile  string `json:"log_file"`
}

// LoadCoordinatorConfig loads coordinator configuration from environment variables
func LoadCoordinatorConfig() (*CoordinatorConfig, error) {
	config := &CoordinatorConfig{
		// Default values
		Address:                  "0.0.0.0",
		Port:                     8080,
		DatabaseURL:              "postgres://user:password@localhost/backup_system?sslmode=disable",
		DatabaseDriver:           "postgres",
		MaxDBConnections:         10,
		DefaultReplicationFactor: 3,
		HealthCheckInterval:      30 * time.Second,
		NodeTimeout:              10 * time.Second,
		MaxFileSize:              100 * 1024 * 1024, // 100MB
		VersionRetentionDays:     30,
		LogLevel:                 "info",
		LogFile:                  "",
	}
	
	// Override with environment variables
	if addr := os.Getenv("COORDINATOR_ADDRESS"); addr != "" {
		config.Address = addr
	}
	
	if portStr := os.Getenv("COORDINATOR_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			config.Port = port
		}
	}
	
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		config.DatabaseURL = dbURL
	}
	
	if driver := os.Getenv("DATABASE_DRIVER"); driver != "" {
		config.DatabaseDriver = driver
	}
	
	if maxConnStr := os.Getenv("MAX_DB_CONNECTIONS"); maxConnStr != "" {
		if maxConn, err := strconv.Atoi(maxConnStr); err == nil {
			config.MaxDBConnections = maxConn
		}
	}
	
	if replFactorStr := os.Getenv("DEFAULT_REPLICATION_FACTOR"); replFactorStr != "" {
		if replFactor, err := strconv.Atoi(replFactorStr); err == nil {
			config.DefaultReplicationFactor = replFactor
		}
	}
	
	if healthIntervalStr := os.Getenv("HEALTH_CHECK_INTERVAL"); healthIntervalStr != "" {
		if interval, err := time.ParseDuration(healthIntervalStr); err == nil {
			config.HealthCheckInterval = interval
		}
	}
	
	if timeoutStr := os.Getenv("NODE_TIMEOUT"); timeoutStr != "" {
		if timeout, err := time.ParseDuration(timeoutStr); err == nil {
			config.NodeTimeout = timeout
		}
	}
	
	if maxSizeStr := os.Getenv("MAX_FILE_SIZE"); maxSizeStr != "" {
		if maxSize, err := strconv.ParseInt(maxSizeStr, 10, 64); err == nil {
			config.MaxFileSize = maxSize
		}
	}
	
	if retentionStr := os.Getenv("VERSION_RETENTION_DAYS"); retentionStr != "" {
		if retention, err := strconv.Atoi(retentionStr); err == nil {
			config.VersionRetentionDays = retention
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