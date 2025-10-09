package metrics

import (
	"sync"
	"time"
)

// Metrics holds system metrics
type Metrics struct {
	mu sync.RWMutex
	
	// File operation metrics
	FileUploads   int64 `json:"file_uploads"`
	FileDownloads int64 `json:"file_downloads"`
	FileDeletes   int64 `json:"file_deletes"`
	
	// Error metrics
	UploadErrors   int64 `json:"upload_errors"`
	DownloadErrors int64 `json:"download_errors"`
	DeleteErrors   int64 `json:"delete_errors"`
	
	// Node metrics
	ActiveNodes   int `json:"active_nodes"`
	HealthyNodes  int `json:"healthy_nodes"`
	FailedNodes   int `json:"failed_nodes"`
	
	// Storage metrics
	TotalFiles     int64 `json:"total_files"`
	TotalReplicas  int64 `json:"total_replicas"`
	StorageUsage   int64 `json:"storage_usage_bytes"`
	
	// Performance metrics
	AvgUploadTime   time.Duration `json:"avg_upload_time_ms"`
	AvgDownloadTime time.Duration `json:"avg_download_time_ms"`
	
	// System metrics
	StartTime time.Time `json:"start_time"`
	Uptime    string    `json:"uptime"`
	
	// Request metrics
	TotalRequests    int64            `json:"total_requests"`
	RequestsByMethod map[string]int64 `json:"requests_by_method"`
	RequestsByStatus map[int]int64    `json:"requests_by_status"`
	
	// Performance tracking
	uploadTimes   []time.Duration
	downloadTimes []time.Duration
}

// Global metrics instance
var globalMetrics = &Metrics{
	StartTime:        time.Now(),
	RequestsByMethod: make(map[string]int64),
	RequestsByStatus: make(map[int]int64),
	uploadTimes:      make([]time.Duration, 0, 100),
	downloadTimes:    make([]time.Duration, 0, 100),
}

// GetMetrics returns the global metrics instance
func GetMetrics() *Metrics {
	return globalMetrics
}

// IncrementFileUploads increments the file upload counter
func (m *Metrics) IncrementFileUploads() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.FileUploads++
}

// IncrementFileDownloads increments the file download counter
func (m *Metrics) IncrementFileDownloads() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.FileDownloads++
}

// IncrementFileDeletes increments the file delete counter
func (m *Metrics) IncrementFileDeletes() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.FileDeletes++
}

// IncrementUploadErrors increments the upload error counter
func (m *Metrics) IncrementUploadErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.UploadErrors++
}

// IncrementDownloadErrors increments the download error counter
func (m *Metrics) IncrementDownloadErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.DownloadErrors++
}

// IncrementDeleteErrors increments the delete error counter
func (m *Metrics) IncrementDeleteErrors() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.DeleteErrors++
}

// UpdateNodeMetrics updates node-related metrics
func (m *Metrics) UpdateNodeMetrics(active, healthy, failed int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ActiveNodes = active
	m.HealthyNodes = healthy
	m.FailedNodes = failed
}

// UpdateStorageMetrics updates storage-related metrics
func (m *Metrics) UpdateStorageMetrics(totalFiles, totalReplicas, storageUsage int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.TotalFiles = totalFiles
	m.TotalReplicas = totalReplicas
	m.StorageUsage = storageUsage
}

// RecordUploadTime records an upload operation time
func (m *Metrics) RecordUploadTime(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Keep only last 100 measurements for average calculation
	if len(m.uploadTimes) >= 100 {
		m.uploadTimes = m.uploadTimes[1:]
	}
	m.uploadTimes = append(m.uploadTimes, duration)
	
	// Calculate average
	var total time.Duration
	for _, t := range m.uploadTimes {
		total += t
	}
	m.AvgUploadTime = total / time.Duration(len(m.uploadTimes))
}

// RecordDownloadTime records a download operation time
func (m *Metrics) RecordDownloadTime(duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	// Keep only last 100 measurements for average calculation
	if len(m.downloadTimes) >= 100 {
		m.downloadTimes = m.downloadTimes[1:]
	}
	m.downloadTimes = append(m.downloadTimes, duration)
	
	// Calculate average
	var total time.Duration
	for _, t := range m.downloadTimes {
		total += t
	}
	m.AvgDownloadTime = total / time.Duration(len(m.downloadTimes))
}

// IncrementRequest increments request counters
func (m *Metrics) IncrementRequest(method string, statusCode int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.TotalRequests++
	m.RequestsByMethod[method]++
	m.RequestsByStatus[statusCode]++
}

// GetSnapshot returns a snapshot of current metrics
func (m *Metrics) GetSnapshot() *Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	// Update uptime
	uptime := time.Since(m.StartTime)
	
	// Create a copy of the metrics
	snapshot := &Metrics{
		FileUploads:      m.FileUploads,
		FileDownloads:    m.FileDownloads,
		FileDeletes:      m.FileDeletes,
		UploadErrors:     m.UploadErrors,
		DownloadErrors:   m.DownloadErrors,
		DeleteErrors:     m.DeleteErrors,
		ActiveNodes:      m.ActiveNodes,
		HealthyNodes:     m.HealthyNodes,
		FailedNodes:      m.FailedNodes,
		TotalFiles:       m.TotalFiles,
		TotalReplicas:    m.TotalReplicas,
		StorageUsage:     m.StorageUsage,
		AvgUploadTime:    m.AvgUploadTime,
		AvgDownloadTime:  m.AvgDownloadTime,
		StartTime:        m.StartTime,
		Uptime:           uptime.String(),
		TotalRequests:    m.TotalRequests,
		RequestsByMethod: make(map[string]int64),
		RequestsByStatus: make(map[int]int64),
	}
	
	// Copy maps
	for k, v := range m.RequestsByMethod {
		snapshot.RequestsByMethod[k] = v
	}
	for k, v := range m.RequestsByStatus {
		snapshot.RequestsByStatus[k] = v
	}
	
	return snapshot
}

// Reset resets all metrics (useful for testing)
func (m *Metrics) Reset() {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	m.FileUploads = 0
	m.FileDownloads = 0
	m.FileDeletes = 0
	m.UploadErrors = 0
	m.DownloadErrors = 0
	m.DeleteErrors = 0
	m.ActiveNodes = 0
	m.HealthyNodes = 0
	m.FailedNodes = 0
	m.TotalFiles = 0
	m.TotalReplicas = 0
	m.StorageUsage = 0
	m.AvgUploadTime = 0
	m.AvgDownloadTime = 0
	m.TotalRequests = 0
	m.RequestsByMethod = make(map[string]int64)
	m.RequestsByStatus = make(map[int]int64)
	m.uploadTimes = make([]time.Duration, 0, 100)
	m.downloadTimes = make([]time.Duration, 0, 100)
	m.StartTime = time.Now()
}