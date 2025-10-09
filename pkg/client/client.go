package client

import (
	"bytes"
	"crypto/sha256"
	"distributed-backup-recovery/internal/config"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Client implements the BackupClient interface
type Client struct {
	config     *config.ClientConfig
	httpClient *http.Client
	baseURL    string
}

// NewBackupClient creates a new backup client instance
func NewBackupClient(cfg *config.ClientConfig) BackupClient {
	scheme := "http"
	if cfg.UseHTTPS {
		scheme = "https"
	}
	
	baseURL := fmt.Sprintf("%s://%s:%d", scheme, cfg.CoordinatorAddress, cfg.CoordinatorPort)
	
	httpClient := &http.Client{
		Timeout: cfg.RequestTimeout,
	}
	
	return &Client{
		config:     cfg,
		httpClient: httpClient,
		baseURL:    baseURL,
	}
}

// Upload uploads a file to the backup system
func (c *Client) Upload(filename string, filepath string) error {
	return c.retryOperation(func() error {
		return c.uploadFile(filename, filepath)
	})
}

// uploadFile performs the actual file upload
func (c *Client) uploadFile(filename string, filepath string) error {
	// Open the file
	file, err := os.Open(filepath)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()
	
	// Get file info
	fileInfo, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}
	
	// Calculate file hash if verification is enabled
	var fileHash string
	if c.config.VerifyUploads {
		hasher := sha256.New()
		if _, err := io.Copy(hasher, file); err != nil {
			return fmt.Errorf("failed to calculate file hash: %w", err)
		}
		fileHash = fmt.Sprintf("%x", hasher.Sum(nil))
		
		// Reset file pointer
		if _, err := file.Seek(0, 0); err != nil {
			return fmt.Errorf("failed to reset file pointer: %w", err)
		}
	}
	
	// Create multipart form
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	
	// Add file field
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return fmt.Errorf("failed to create form file: %w", err)
	}
	
	if _, err := io.Copy(part, file); err != nil {
		return fmt.Errorf("failed to copy file to form: %w", err)
	}
	
	// Add metadata fields
	if err := writer.WriteField("filename", filename); err != nil {
		return fmt.Errorf("failed to write filename field: %w", err)
	}
	
	if err := writer.WriteField("size", strconv.FormatInt(fileInfo.Size(), 10)); err != nil {
		return fmt.Errorf("failed to write size field: %w", err)
	}
	
	if fileHash != "" {
		if err := writer.WriteField("hash", fileHash); err != nil {
			return fmt.Errorf("failed to write hash field: %w", err)
		}
	}
	
	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close multipart writer: %w", err)
	}
	
	// Create HTTP request
	url := fmt.Sprintf("%s/upload", c.baseURL)
	req, err := http.NewRequest("POST", url, &body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	
	req.Header.Set("Content-Type", writer.FormDataContentType())
	
	// Add authentication headers if configured
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}
	
	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("upload failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	return nil
}

// Download downloads a file from the backup system
func (c *Client) Download(filename string, outputPath string) error {
	return c.retryOperation(func() error {
		return c.downloadFile(filename, outputPath, "")
	})
}

// downloadFile performs the actual file download
func (c *Client) downloadFile(filename string, outputPath string, version string) error {
	// Build URL
	var url string
	if version != "" {
		url = fmt.Sprintf("%s/download/%s/version/%s", c.baseURL, filename, version)
	} else {
		url = fmt.Sprintf("%s/download/%s", c.baseURL, filename)
	}
	
	// Create HTTP request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	
	// Add authentication headers if configured
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}
	
	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("download failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Create output directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}
	
	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()
	
	// Copy response body to file
	var reader io.Reader = resp.Body
	var hasher hash.Hash
	
	if c.config.VerifyDownloads {
		hasher = sha256.New()
		reader = io.TeeReader(resp.Body, hasher)
	}
	
	if _, err := io.Copy(outFile, reader); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	
	// Verify checksum if enabled
	if c.config.VerifyDownloads && hasher != nil {
		expectedHash := resp.Header.Get("X-File-Hash")
		if expectedHash != "" {
			actualHash := fmt.Sprintf("%x", hasher.Sum(nil))
			if actualHash != expectedHash {
				// Remove the corrupted file
				os.Remove(outputPath)
				return fmt.Errorf("checksum verification failed: expected %s, got %s", expectedHash, actualHash)
			}
		}
	}
	
	return nil
}

// DownloadVersion downloads a specific version of a file
func (c *Client) DownloadVersion(filename string, version string, outputPath string) error {
	return c.retryOperation(func() error {
		return c.downloadFile(filename, outputPath, version)
	})
}

// List lists all files in the backup system
func (c *Client) List() ([]FileInfo, error) {
	var result []FileInfo
	err := c.retryOperation(func() error {
		var err error
		result, err = c.listFiles()
		return err
	})
	return result, err
}

// listFiles performs the actual file listing
func (c *Client) listFiles() ([]FileInfo, error) {
	// Create HTTP request
	url := fmt.Sprintf("%s/files", c.baseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Add authentication headers if configured
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}
	
	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("list files failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Parse response
	var files []FileInfo
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return files, nil
}

// GetVersions gets all versions of a specific file
func (c *Client) GetVersions(filename string) ([]VersionInfo, error) {
	var result []VersionInfo
	err := c.retryOperation(func() error {
		var err error
		result, err = c.getFileVersions(filename)
		return err
	})
	return result, err
}

// getFileVersions performs the actual version listing
func (c *Client) getFileVersions(filename string) ([]VersionInfo, error) {
	// Create HTTP request
	url := fmt.Sprintf("%s/files/%s/versions", c.baseURL, filename)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Add authentication headers if configured
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}
	
	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get versions failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Parse response
	var versions []VersionInfo
	if err := json.NewDecoder(resp.Body).Decode(&versions); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return versions, nil
}

// DeleteFile deletes a file from the backup system
func (c *Client) DeleteFile(filename string) error {
	return c.retryOperation(func() error {
		return c.deleteFile(filename, "")
	})
}

// DeleteVersion deletes a specific version of a file
func (c *Client) DeleteVersion(filename string, version string) error {
	return c.retryOperation(func() error {
		return c.deleteFile(filename, version)
	})
}

// deleteFile performs the actual file deletion
func (c *Client) deleteFile(filename string, version string) error {
	// Build URL
	var url string
	if version != "" {
		url = fmt.Sprintf("%s/files/%s/version/%s", c.baseURL, filename, version)
	} else {
		url = fmt.Sprintf("%s/files/%s", c.baseURL, filename)
	}
	
	// Create HTTP request
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	
	// Add authentication headers if configured
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}
	
	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("delete failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	return nil
}

// GetSystemStatus gets the overall system status
func (c *Client) GetSystemStatus() (SystemStatus, error) {
	var result SystemStatus
	err := c.retryOperation(func() error {
		var err error
		result, err = c.getSystemStatus()
		return err
	})
	return result, err
}

// getSystemStatus performs the actual system status retrieval
func (c *Client) getSystemStatus() (SystemStatus, error) {
	// Create HTTP request
	url := fmt.Sprintf("%s/status", c.baseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return SystemStatus{}, fmt.Errorf("failed to create request: %w", err)
	}
	
	// Add authentication headers if configured
	if c.config.APIKey != "" {
		req.Header.Set("X-API-Key", c.config.APIKey)
	}
	
	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return SystemStatus{}, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return SystemStatus{}, fmt.Errorf("get status failed with status %d: %s", resp.StatusCode, string(bodyBytes))
	}
	
	// Parse response
	var status SystemStatus
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return SystemStatus{}, fmt.Errorf("failed to decode response: %w", err)
	}
	
	return status, nil
}

// retryOperation implements retry logic with exponential backoff
func (c *Client) retryOperation(operation func() error) error {
	var lastErr error
	
	for attempt := 0; attempt <= c.config.MaxRetries; attempt++ {
		if attempt > 0 {
			// Calculate delay with exponential backoff
			backoffMultiplier := 1.0
			for i := 1; i < attempt; i++ {
				backoffMultiplier *= c.config.RetryBackoff
			}
			delay := time.Duration(float64(c.config.RetryDelay) * backoffMultiplier)
			time.Sleep(delay)
		}
		
		if err := operation(); err != nil {
			lastErr = err
			
			// Don't retry on certain types of errors
			if isNonRetryableError(err) {
				return err
			}
			
			continue
		}
		
		// Operation succeeded
		return nil
	}
	
	return fmt.Errorf("operation failed after %d retries: %w", c.config.MaxRetries, lastErr)
}

// isNonRetryableError determines if an error should not be retried
func isNonRetryableError(err error) bool {
	// Don't retry on file not found, authentication errors, etc.
	errStr := err.Error()
	return bytes.Contains([]byte(errStr), []byte("404")) ||
		   bytes.Contains([]byte(errStr), []byte("401")) ||
		   bytes.Contains([]byte(errStr), []byte("403")) ||
		   bytes.Contains([]byte(errStr), []byte("checksum verification failed"))
}