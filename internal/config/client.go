package config

import (
	"encoding/json"
	"os"
	"strconv"
	"time"
)

// ClientConfig holds configuration for the backup client
type ClientConfig struct {
	// Coordinator connection
	CoordinatorAddress string        `json:"coordinator_address"`
	CoordinatorPort    int           `json:"coordinator_port"`
	UseHTTPS           bool          `json:"use_https"`
	RequestTimeout     time.Duration `json:"request_timeout"`
	
	// Retry settings
	MaxRetries    int           `json:"max_retries"`
	RetryDelay    time.Duration `json:"retry_delay"`
	RetryBackoff  float64       `json:"retry_backoff"`
	
	// Upload settings
	ChunkSize            int  `json:"chunk_size"`
	VerifyUploads        bool `json:"verify_uploads"`
	DefaultReplication   int  `json:"default_replication"`
	
	// Download settings
	VerifyDownloads      bool `json:"verify_downloads"`
	PreferLocalReplicas  bool `json:"prefer_local_replicas"`
	
	// Authentication (for future use)
	APIKey    string `json:"api_key"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	
	// Logging
	LogLevel string `json:"log_level"`
	LogFile  string `json:"log_file"`
}

// LoadClientConfig loads client configuration from file or environment variables
func LoadClientConfig(configPath string) (*ClientConfig, error) {
	config := &ClientConfig{
		// Default values
		CoordinatorAddress:   "localhost",
		CoordinatorPort:      8080,
		UseHTTPS:            false,
		RequestTimeout:      30 * time.Second,
		MaxRetries:          3,
		RetryDelay:          1 * time.Second,
		RetryBackoff:        2.0,
		ChunkSize:           1024 * 1024, // 1MB
		VerifyUploads:       true,
		DefaultReplication:  3,
		VerifyDownloads:     true,
		PreferLocalReplicas: true,
		APIKey:              "",
		Username:            "",
		Password:            "",
		LogLevel:            "info",
		LogFile:             "",
	}
	
	// Load from config file if provided
	if configPath != "" {
		if err := loadConfigFromFile(config, configPath); err != nil {
			return nil, err
		}
	}
	
	// Override with environment variables
	if addr := os.Getenv("BACKUP_COORDINATOR_ADDRESS"); addr != "" {
		config.CoordinatorAddress = addr
	}
	
	if portStr := os.Getenv("BACKUP_COORDINATOR_PORT"); portStr != "" {
		if port, err := strconv.Atoi(portStr); err == nil {
			config.CoordinatorPort = port
		}
	}
	
	if httpsStr := os.Getenv("BACKUP_USE_HTTPS"); httpsStr != "" {
		if useHTTPS, err := strconv.ParseBool(httpsStr); err == nil {
			config.UseHTTPS = useHTTPS
		}
	}
	
	if timeoutStr := os.Getenv("BACKUP_REQUEST_TIMEOUT"); timeoutStr != "" {
		if timeout, err := time.ParseDuration(timeoutStr); err == nil {
			config.RequestTimeout = timeout
		}
	}
	
	if retriesStr := os.Getenv("BACKUP_MAX_RETRIES"); retriesStr != "" {
		if retries, err := strconv.Atoi(retriesStr); err == nil {
			config.MaxRetries = retries
		}
	}
	
	if delayStr := os.Getenv("BACKUP_RETRY_DELAY"); delayStr != "" {
		if delay, err := time.ParseDuration(delayStr); err == nil {
			config.RetryDelay = delay
		}
	}
	
	if backoffStr := os.Getenv("BACKUP_RETRY_BACKOFF"); backoffStr != "" {
		if backoff, err := strconv.ParseFloat(backoffStr, 64); err == nil {
			config.RetryBackoff = backoff
		}
	}
	
	if chunkSizeStr := os.Getenv("BACKUP_CHUNK_SIZE"); chunkSizeStr != "" {
		if chunkSize, err := strconv.Atoi(chunkSizeStr); err == nil {
			config.ChunkSize = chunkSize
		}
	}
	
	if verifyStr := os.Getenv("BACKUP_VERIFY_UPLOADS"); verifyStr != "" {
		if verify, err := strconv.ParseBool(verifyStr); err == nil {
			config.VerifyUploads = verify
		}
	}
	
	if replStr := os.Getenv("BACKUP_DEFAULT_REPLICATION"); replStr != "" {
		if repl, err := strconv.Atoi(replStr); err == nil {
			config.DefaultReplication = repl
		}
	}
	
	if apiKey := os.Getenv("BACKUP_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
	}
	
	if username := os.Getenv("BACKUP_USERNAME"); username != "" {
		config.Username = username
	}
	
	if password := os.Getenv("BACKUP_PASSWORD"); password != "" {
		config.Password = password
	}
	
	if logLevel := os.Getenv("BACKUP_LOG_LEVEL"); logLevel != "" {
		config.LogLevel = logLevel
	}
	
	if logFile := os.Getenv("BACKUP_LOG_FILE"); logFile != "" {
		config.LogFile = logFile
	}
	
	return config, nil
}

// loadConfigFromFile loads configuration from a JSON file
func loadConfigFromFile(config *ClientConfig, configPath string) error {
	file, err := os.Open(configPath)
	if err != nil {
		return err
	}
	defer file.Close()
	
	decoder := json.NewDecoder(file)
	return decoder.Decode(config)
}

// SaveConfig saves the current configuration to a JSON file
func (c *ClientConfig) SaveConfig(configPath string) error {
	file, err := os.Create(configPath)
	if err != nil {
		return err
	}
	defer file.Close()
	
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(c)
}