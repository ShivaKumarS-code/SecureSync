package coordinator

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"distributed-backup-recovery/internal/logging"
	"distributed-backup-recovery/internal/metrics"
	"github.com/gorilla/mux"
)

var startTime = time.Now()

// HTTPHandlers contains HTTP handlers for the coordinator REST API
type HTTPHandlers struct {
	service *Service
}

// NewHTTPHandlers creates a new HTTP handlers instance
func NewHTTPHandlers(service *Service) *HTTPHandlers {
	return &HTTPHandlers{
		service: service,
	}
}

// UploadFileHandler handles POST /upload for multipart file uploads
func (h *HTTPHandlers) UploadFileHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := time.Now()
	
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	logging.CoordinatorLogger.Info(ctx, "File upload request received", map[string]interface{}{
		"operation": "file_upload",
	})

	// Parse multipart form with 32MB max memory
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to parse multipart form", map[string]interface{}{
			"operation": "file_upload",
			"error":     err,
		})
		metrics.GetMetrics().IncrementUploadErrors()
		http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
		return
	}

	// Get the file from the form
	file, header, err := r.FormFile("file")
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "No file provided in form", map[string]interface{}{
			"operation": "file_upload",
			"error":     err,
		})
		metrics.GetMetrics().IncrementUploadErrors()
		http.Error(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file data
	data, err := io.ReadAll(file)
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to read file data", map[string]interface{}{
			"operation": "file_upload",
			"error":     err,
		})
		metrics.GetMetrics().IncrementUploadErrors()
		http.Error(w, "Failed to read file data", http.StatusInternalServerError)
		return
	}

	// Use original filename or get from form parameter
	filename := header.Filename
	if formFilename := r.FormValue("filename"); formFilename != "" {
		filename = formFilename
	}

	if filename == "" {
		logging.CoordinatorLogger.Error(ctx, "Filename is required", map[string]interface{}{
			"operation": "file_upload",
		})
		metrics.GetMetrics().IncrementUploadErrors()
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	logging.CoordinatorLogger.Info(ctx, "Starting file upload", map[string]interface{}{
		"operation": "file_upload",
		"filename":  filename,
		"size":      len(data),
	})

	// Upload file through coordinator service
	err = h.service.UploadFile(filename, data)
	if err != nil {
		duration := time.Since(start)
		logging.CoordinatorLogger.Error(ctx, "File upload failed", map[string]interface{}{
			"operation": "file_upload",
			"filename":  filename,
			"duration":  duration,
			"error":     err,
		})
		metrics.GetMetrics().IncrementUploadErrors()
		http.Error(w, fmt.Sprintf("Failed to upload file: %v", err), http.StatusInternalServerError)
		return
	}

	duration := time.Since(start)
	
	// Update metrics
	m := metrics.GetMetrics()
	m.IncrementFileUploads()
	m.RecordUploadTime(duration)

	logging.CoordinatorLogger.Info(ctx, "File upload completed successfully", map[string]interface{}{
		"operation": "file_upload",
		"filename":  filename,
		"size":      len(data),
		"duration":  duration,
	})

	// Return success response
	response := map[string]interface{}{
		"success":  true,
		"message":  "File uploaded successfully",
		"filename": filename,
		"size":     len(data),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// DownloadFileHandler handles GET /download/{filename} for file retrieval
func (h *HTTPHandlers) DownloadFileHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := time.Now()
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filename == "" {
		logging.CoordinatorLogger.Error(ctx, "Filename is required for download", map[string]interface{}{
			"operation": "file_download",
		})
		metrics.GetMetrics().IncrementDownloadErrors()
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	logging.CoordinatorLogger.Info(ctx, "Starting file download", map[string]interface{}{
		"operation": "file_download",
		"filename":  filename,
	})

	// Download file through coordinator service
	data, err := h.service.DownloadFile(filename)
	if err != nil {
		duration := time.Since(start)
		logging.CoordinatorLogger.Error(ctx, "File download failed", map[string]interface{}{
			"operation": "file_download",
			"filename":  filename,
			"duration":  duration,
			"error":     err,
		})
		metrics.GetMetrics().IncrementDownloadErrors()
		
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "File not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to download file: %v", err), http.StatusInternalServerError)
		}
		return
	}

	duration := time.Since(start)
	
	// Update metrics
	m := metrics.GetMetrics()
	m.IncrementFileDownloads()
	m.RecordDownloadTime(duration)

	logging.CoordinatorLogger.Info(ctx, "File download completed successfully", map[string]interface{}{
		"operation": "file_download",
		"filename":  filename,
		"size":      len(data),
		"duration":  duration,
	})

	// Set appropriate headers for file download
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))

	// Write file data
	_, err = w.Write(data)
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "Error writing file data to response", map[string]interface{}{
			"operation": "file_download",
			"filename":  filename,
			"error":     err,
		})
	}
}

// ListFilesHandler handles GET /files for listing stored files with metadata
func (h *HTTPHandlers) ListFilesHandler(w http.ResponseWriter, r *http.Request) {
	// Get files from coordinator service
	files, err := h.service.ListFiles()
	if err != nil {
		log.Printf("Error listing files: %v", err)
		http.Error(w, fmt.Sprintf("Failed to list files: %v", err), http.StatusInternalServerError)
		return
	}

	// Return files as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := map[string]interface{}{
		"success": true,
		"files":   files,
		"count":   len(files),
	}
	
	json.NewEncoder(w).Encode(response)
}

// GetFileVersionsHandler handles GET /files/{filename}/versions for listing file versions
func (h *HTTPHandlers) GetFileVersionsHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	// Get file versions from coordinator service
	versions, err := h.service.GetFileVersions(filename)
	if err != nil {
		log.Printf("Error getting file versions for %s: %v", filename, err)
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "File not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to get file versions: %v", err), http.StatusInternalServerError)
		}
		return
	}

	// Return versions as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := map[string]interface{}{
		"success":  true,
		"filename": filename,
		"versions": versions,
		"count":    len(versions),
	}
	
	json.NewEncoder(w).Encode(response)
}

// DownloadFileVersionHandler handles GET /download/{filename}/version/{version} for version-specific downloads
func (h *HTTPHandlers) DownloadFileVersionHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]
	version := vars["version"]

	if filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	if version == "" {
		http.Error(w, "Version is required", http.StatusBadRequest)
		return
	}

	// Download specific version through coordinator service
	data, err := h.service.DownloadFileVersion(filename, version)
	if err != nil {
		log.Printf("Error downloading file %s version %s: %v", filename, version, err)
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "File or version not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to download file version: %v", err), http.StatusInternalServerError)
		}
		return
	}

	// Set appropriate headers for file download
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.v%s\"", filename, version))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))

	// Write file data
	_, err = w.Write(data)
	if err != nil {
		log.Printf("Error writing file data for %s version %s: %v", filename, version, err)
	}
}

// CleanupVersionsHandler handles POST /files/{filename}/cleanup-versions for version cleanup
func (h *HTTPHandlers) CleanupVersionsHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	// Parse request body for cleanup parameters
	var cleanupRequest struct {
		KeepCount int `json:"keep_count"`
	}

	// Set default keep count
	cleanupRequest.KeepCount = 5

	// Try to parse JSON body if present
	if r.Header.Get("Content-Type") == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&cleanupRequest); err != nil {
			log.Printf("Error parsing cleanup request: %v", err)
			// Continue with default values
		}
	}

	// Validate keep count
	if cleanupRequest.KeepCount <= 0 {
		cleanupRequest.KeepCount = 5
	}

	// Perform cleanup through coordinator service
	err := h.service.CleanupFileVersions(filename, cleanupRequest.KeepCount)
	if err != nil {
		log.Printf("Error cleaning up versions for file %s: %v", filename, err)
		http.Error(w, fmt.Sprintf("Failed to cleanup versions: %v", err), http.StatusInternalServerError)
		return
	}
	
	response := map[string]interface{}{
		"success":    true,
		"message":    fmt.Sprintf("Version cleanup completed for file %s (kept %d versions)", filename, cleanupRequest.KeepCount),
		"filename":   filename,
		"keep_count": cleanupRequest.KeepCount,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// CleanupAllVersionsHandler handles POST /files/cleanup-versions for system-wide version cleanup
func (h *HTTPHandlers) CleanupAllVersionsHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body for cleanup parameters
	var cleanupRequest struct {
		KeepCount int `json:"keep_count"`
	}

	// Set default keep count
	cleanupRequest.KeepCount = 5

	// Try to parse JSON body if present
	if r.Header.Get("Content-Type") == "application/json" {
		if err := json.NewDecoder(r.Body).Decode(&cleanupRequest); err != nil {
			log.Printf("Error parsing cleanup request: %v", err)
			// Continue with default values
		}
	}

	// Validate keep count
	if cleanupRequest.KeepCount <= 0 {
		cleanupRequest.KeepCount = 5
	}

	// Perform system-wide cleanup through coordinator service
	err := h.service.CleanupAllFileVersions(cleanupRequest.KeepCount)
	if err != nil {
		log.Printf("Error cleaning up all file versions: %v", err)
		http.Error(w, fmt.Sprintf("Failed to cleanup versions: %v", err), http.StatusInternalServerError)
		return
	}
	
	response := map[string]interface{}{
		"success":    true,
		"message":    fmt.Sprintf("System-wide version cleanup completed (kept %d versions per file)", cleanupRequest.KeepCount),
		"keep_count": cleanupRequest.KeepCount,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// HealthCheckHandler handles GET /health for service health status
func (h *HTTPHandlers) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	logging.CoordinatorLogger.Info(ctx, "Health check requested", map[string]interface{}{
		"operation": "health_check",
	})
	
	// Get health status from coordinator service
	nodeStatuses := h.service.HealthCheck()
	
	// Determine overall health
	healthyNodes := 0
	totalNodes := len(nodeStatuses)
	
	for _, status := range nodeStatuses {
		if status.IsHealthy {
			healthyNodes++
		}
	}
	
	overallHealthy := totalNodes > 0 && healthyNodes > 0
	
	// Update node metrics
	failedNodes := totalNodes - healthyNodes
	m := metrics.GetMetrics()
	m.UpdateNodeMetrics(totalNodes, healthyNodes, failedNodes)
	
	// Get basic file count for health check
	files, err := h.service.ListFiles()
	fileCount := 0
	if err == nil {
		fileCount = len(files)
		// Update storage metrics (simplified)
		m.UpdateStorageMetrics(int64(fileCount), 0, 0)
	}
	
	response := map[string]interface{}{
		"healthy":       overallHealthy,
		"total_nodes":   totalNodes,
		"healthy_nodes": healthyNodes,
		"failed_nodes":  failedNodes,
		"file_count":    fileCount,
		"timestamp":     time.Now().UTC(),
		"service":       "coordinator",
		"version":       "1.0.0",
		"uptime":        time.Since(startTime).String(),
	}
	
	// Add node details
	nodeDetails := make([]map[string]interface{}, 0, len(nodeStatuses))
	for nodeID, status := range nodeStatuses {
		nodeDetails = append(nodeDetails, map[string]interface{}{
			"node_id":        nodeID,
			"healthy":        status.IsHealthy,
			"disk_usage":     status.DiskUsage,
			"last_heartbeat": status.LastHeartbeat,
		})
	}
	response["nodes"] = nodeDetails
	
	w.Header().Set("Content-Type", "application/json")
	if overallHealthy {
		w.WriteHeader(http.StatusOK)
		logging.CoordinatorLogger.Info(ctx, "Health check completed - system healthy", map[string]interface{}{
			"operation":     "health_check",
			"healthy_nodes": healthyNodes,
			"total_nodes":   totalNodes,
		})
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
		logging.CoordinatorLogger.Warn(ctx, "Health check completed - system unhealthy", map[string]interface{}{
			"operation":     "health_check",
			"healthy_nodes": healthyNodes,
			"total_nodes":   totalNodes,
			"failed_nodes":  failedNodes,
		})
	}
	
	json.NewEncoder(w).Encode(response)
}

// SystemStatusHandler handles GET /status for detailed system status
func (h *HTTPHandlers) SystemStatusHandler(w http.ResponseWriter, r *http.Request) {
	// Get node statuses
	nodeStatuses := h.service.HealthCheck()
	
	// Get file count (simplified)
	files, err := h.service.ListFiles()
	fileCount := 0
	if err == nil {
		fileCount = len(files)
	}
	
	response := map[string]interface{}{
		"service":    "distributed-backup-recovery-coordinator",
		"version":    "1.0.0",
		"timestamp":  time.Now().UTC(),
		"uptime":     time.Since(startTime).String(),
		"nodes":      nodeStatuses,
		"file_count": fileCount,
		"status":     "running",
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// ListNodesHandler handles GET /nodes for listing all storage nodes
func (h *HTTPHandlers) ListNodesHandler(w http.ResponseWriter, r *http.Request) {
	// Get all available nodes
	nodes := h.service.GetAvailableNodes()
	
	// Get node statuses
	nodeStatuses := h.service.HealthCheck()
	
	// Combine node info with status
	nodeList := make([]map[string]interface{}, len(nodes))
	for i, node := range nodes {
		status, exists := nodeStatuses[node.ID]
		nodeList[i] = map[string]interface{}{
			"id":           node.ID,
			"address":      node.Address,
			"port":         node.Port,
			"storage_type": node.StorageType,
			"healthy":      exists && status.IsHealthy,
		}
		
		if exists {
			nodeList[i]["disk_usage"] = status.DiskUsage
			nodeList[i]["last_heartbeat"] = status.LastHeartbeat
		}
	}
	
	response := map[string]interface{}{
		"success": true,
		"nodes":   nodeList,
		"count":   len(nodeList),
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// GetNodeStatusHandler handles GET /nodes/{nodeId}/status for specific node status
func (h *HTTPHandlers) GetNodeStatusHandler(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	nodeID := vars["nodeId"]

	if nodeID == "" {
		http.Error(w, "Node ID is required", http.StatusBadRequest)
		return
	}

	// Get node information
	node, err := h.service.GetNode(nodeID)
	if err != nil {
		log.Printf("Error getting node %s: %v", nodeID, err)
		http.Error(w, "Node not found", http.StatusNotFound)
		return
	}

	// Get node health status
	status := h.service.CheckNodeHealth(nodeID)

	response := map[string]interface{}{
		"success":        true,
		"node_id":        node.ID,
		"address":        node.Address,
		"port":           node.Port,
		"storage_type":   node.StorageType,
		"healthy":        status.IsHealthy,
		"disk_usage":     status.DiskUsage,
		"last_heartbeat": status.LastHeartbeat,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// Recovery and maintenance handlers

// CheckConsistencyHandler handles GET /maintenance/check-consistency for replica consistency checking
func (h *HTTPHandlers) CheckConsistencyHandler(w http.ResponseWriter, r *http.Request) {
	log.Println("Starting replica consistency check via HTTP API")

	// Perform consistency check
	report, err := h.service.CheckReplicaConsistency()
	if err != nil {
		log.Printf("Error performing consistency check: %v", err)
		http.Error(w, fmt.Sprintf("Failed to perform consistency check: %v", err), http.StatusInternalServerError)
		return
	}

	// Return consistency report as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"report":  report,
	})
}

// ReplicateUnderReplicatedHandler handles POST /maintenance/replicate for automatic re-replication
func (h *HTTPHandlers) ReplicateUnderReplicatedHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request struct {
		UnderReplicatedFiles []UnderReplicatedFile `json:"under_replicated_files"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error parsing re-replication request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(request.UnderReplicatedFiles) == 0 {
		http.Error(w, "No under-replicated files provided", http.StatusBadRequest)
		return
	}

	log.Printf("Starting re-replication for %d files via HTTP API", len(request.UnderReplicatedFiles))

	// Perform re-replication
	results, err := h.service.ReplicateUnderReplicatedFiles(request.UnderReplicatedFiles)
	if err != nil {
		log.Printf("Error performing re-replication: %v", err)
		http.Error(w, fmt.Sprintf("Failed to perform re-replication: %v", err), http.StatusInternalServerError)
		return
	}

	// Count successful replications
	successCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		}
	}

	// Return results as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"results":       results,
		"total_files":   len(results),
		"success_count": successCount,
	})
}

// ManualReReplicationHandler handles POST /maintenance/replicate-files for manual re-replication
func (h *HTTPHandlers) ManualReReplicationHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request struct {
		Filenames []string `json:"filenames"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error parsing manual re-replication request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(request.Filenames) == 0 {
		http.Error(w, "No filenames provided", http.StatusBadRequest)
		return
	}

	log.Printf("Starting manual re-replication for %d files via HTTP API", len(request.Filenames))

	// Perform manual re-replication
	results, err := h.service.TriggerManualReReplication(request.Filenames)
	if err != nil {
		log.Printf("Error performing manual re-replication: %v", err)
		http.Error(w, fmt.Sprintf("Failed to perform manual re-replication: %v", err), http.StatusInternalServerError)
		return
	}

	// Count successful replications
	successCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		}
	}

	// Return results as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":       true,
		"results":       results,
		"total_files":   len(results),
		"success_count": successCount,
	})
}

// CleanupOrphanedReplicasHandler handles POST /maintenance/cleanup-orphaned for orphaned replica cleanup
func (h *HTTPHandlers) CleanupOrphanedReplicasHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request struct {
		OrphanedReplicas []OrphanedReplica `json:"orphaned_replicas"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error parsing orphaned replica cleanup request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(request.OrphanedReplicas) == 0 {
		http.Error(w, "No orphaned replicas provided", http.StatusBadRequest)
		return
	}

	log.Printf("Starting cleanup of %d orphaned replicas via HTTP API", len(request.OrphanedReplicas))

	// Perform cleanup
	err := h.service.CleanupOrphanedReplicas(request.OrphanedReplicas)
	if err != nil {
		log.Printf("Error cleaning up orphaned replicas: %v", err)
		http.Error(w, fmt.Sprintf("Failed to cleanup orphaned replicas: %v", err), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": fmt.Sprintf("Successfully cleaned up %d orphaned replicas", len(request.OrphanedReplicas)),
		"count":   len(request.OrphanedReplicas),
	})
}

// CleanupCorruptedReplicasHandler handles POST /maintenance/cleanup-corrupted for corrupted replica cleanup
func (h *HTTPHandlers) CleanupCorruptedReplicasHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request struct {
		CorruptedReplicas []CorruptedReplica `json:"corrupted_replicas"`
		Recreate          bool               `json:"recreate"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error parsing corrupted replica cleanup request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(request.CorruptedReplicas) == 0 {
		http.Error(w, "No corrupted replicas provided", http.StatusBadRequest)
		return
	}

	log.Printf("Starting cleanup of %d corrupted replicas via HTTP API (recreate: %v)", 
		len(request.CorruptedReplicas), request.Recreate)

	// Perform cleanup
	err := h.service.CleanupCorruptedReplicas(request.CorruptedReplicas, request.Recreate)
	if err != nil {
		log.Printf("Error cleaning up corrupted replicas: %v", err)
		http.Error(w, fmt.Sprintf("Failed to cleanup corrupted replicas: %v", err), http.StatusInternalServerError)
		return
	}

	// Return success response
	message := fmt.Sprintf("Successfully cleaned up %d corrupted replicas", len(request.CorruptedReplicas))
	if request.Recreate {
		message += " and attempted to recreate them"
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"message":  message,
		"count":    len(request.CorruptedReplicas),
		"recreate": request.Recreate,
	})
}

// SetTargetReplicasHandler handles POST /maintenance/target-replicas for setting target replica count
func (h *HTTPHandlers) SetTargetReplicasHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request struct {
		TargetReplicas int `json:"target_replicas"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error parsing target replicas request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.TargetReplicas <= 0 {
		http.Error(w, "Target replicas must be greater than 0", http.StatusBadRequest)
		return
	}

	// Set target replicas
	h.service.SetTargetReplicas(request.TargetReplicas)

	log.Printf("Target replica count set to %d via HTTP API", request.TargetReplicas)

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"message":         fmt.Sprintf("Target replica count set to %d", request.TargetReplicas),
		"target_replicas": request.TargetReplicas,
	})
}

// GetTargetReplicasHandler handles GET /maintenance/target-replicas for getting current target replica count
func (h *HTTPHandlers) GetTargetReplicasHandler(w http.ResponseWriter, r *http.Request) {
	targetReplicas := h.service.GetTargetReplicas()

	// Return current target replicas
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"target_replicas": targetReplicas,
	})
}

// Auto-recovery handlers

// GetAutoRecoveryConfigHandler handles GET /maintenance/auto-recovery/config for getting auto-recovery configuration
func (h *HTTPHandlers) GetAutoRecoveryConfigHandler(w http.ResponseWriter, r *http.Request) {
	config := h.service.GetAutoRecoveryConfiguration()

	// Return configuration as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})
}

// SetAutoRecoveryConfigHandler handles POST /maintenance/auto-recovery/config for setting auto-recovery configuration
func (h *HTTPHandlers) SetAutoRecoveryConfigHandler(w http.ResponseWriter, r *http.Request) {
	// Parse request body
	var request struct {
		CheckInterval       string `json:"check_interval"`
		AutoReReplicate     *bool  `json:"auto_re_replicate"`
		AutoCleanupOrphaned *bool  `json:"auto_cleanup_orphaned"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		log.Printf("Error parsing auto-recovery config request: %v", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Set check interval if provided
	if request.CheckInterval != "" {
		interval, err := time.ParseDuration(request.CheckInterval)
		if err != nil {
			http.Error(w, "Invalid check_interval format", http.StatusBadRequest)
			return
		}
		h.service.SetAutoRecoveryInterval(interval)
	}

	// Set auto re-replicate if provided
	if request.AutoReReplicate != nil {
		h.service.SetAutoReReplicate(*request.AutoReReplicate)
	}

	// Set auto cleanup orphaned if provided
	if request.AutoCleanupOrphaned != nil {
		h.service.SetAutoCleanupOrphaned(*request.AutoCleanupOrphaned)
	}

	// Get updated configuration
	config := h.service.GetAutoRecoveryConfiguration()

	log.Println("Auto-recovery configuration updated via HTTP API")

	// Return updated configuration
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Auto-recovery configuration updated",
		"config":  config,
	})
}

// StartAutoRecoveryHandler handles POST /maintenance/auto-recovery/start for starting auto-recovery
func (h *HTTPHandlers) StartAutoRecoveryHandler(w http.ResponseWriter, r *http.Request) {
	h.service.StartAutoRecovery()

	log.Println("Auto-recovery started via HTTP API")

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Auto-recovery started",
	})
}

// StopAutoRecoveryHandler handles POST /maintenance/auto-recovery/stop for stopping auto-recovery
func (h *HTTPHandlers) StopAutoRecoveryHandler(w http.ResponseWriter, r *http.Request) {
	h.service.StopAutoRecovery()

	log.Println("Auto-recovery stopped via HTTP API")

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Auto-recovery stopped",
	})
}

// TriggerImmediateRecoveryHandler handles POST /maintenance/auto-recovery/trigger for triggering immediate recovery
func (h *HTTPHandlers) TriggerImmediateRecoveryHandler(w http.ResponseWriter, r *http.Request) {
	h.service.TriggerImmediateRecovery()

	log.Println("Immediate recovery triggered via HTTP API")

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Immediate recovery cycle triggered",
	})
}

// MetricsHandler handles GET /metrics for detailed system metrics
func (h *HTTPHandlers) MetricsHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	logging.CoordinatorLogger.Info(ctx, "Metrics requested", map[string]interface{}{
		"operation": "get_metrics",
	})
	
	// Get current metrics snapshot
	m := metrics.GetMetrics()
	snapshot := m.GetSnapshot()
	
	// Get additional system information
	nodeStatuses := h.service.HealthCheck()
	
	// Update node metrics in snapshot
	healthyNodes := 0
	totalNodes := len(nodeStatuses)
	for _, status := range nodeStatuses {
		if status.IsHealthy {
			healthyNodes++
		}
	}
	failedNodes := totalNodes - healthyNodes
	snapshot.ActiveNodes = totalNodes
	snapshot.HealthyNodes = healthyNodes
	snapshot.FailedNodes = failedNodes
	
	// Get file information
	files, err := h.service.ListFiles()
	if err == nil {
		snapshot.TotalFiles = int64(len(files))
		
		// Calculate total replicas (simplified)
		totalReplicas := int64(0)
		for _, file := range files {
			totalReplicas += int64(len(file.Replicas))
		}
		snapshot.TotalReplicas = totalReplicas
	}
	
	// Add node status details
	nodeDetails := make([]map[string]interface{}, 0, len(nodeStatuses))
	for nodeID, status := range nodeStatuses {
		nodeDetails = append(nodeDetails, map[string]interface{}{
			"node_id":        nodeID,
			"healthy":        status.IsHealthy,
			"disk_usage":     status.DiskUsage,
			"last_heartbeat": status.LastHeartbeat,
		})
	}
	
	response := map[string]interface{}{
		"success":     true,
		"timestamp":   time.Now().UTC(),
		"metrics":     snapshot,
		"node_status": nodeDetails,
	}
	
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
	
	logging.CoordinatorLogger.Info(ctx, "Metrics response sent", map[string]interface{}{
		"operation":     "get_metrics",
		"total_files":   snapshot.TotalFiles,
		"healthy_nodes": snapshot.HealthyNodes,
		"total_nodes":   snapshot.ActiveNodes,
	})
}

// RegisterNodeHandler handles POST /nodes for node registration
func (h *HTTPHandlers) RegisterNodeHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	
	logging.CoordinatorLogger.Info(ctx, "Node registration request received", map[string]interface{}{
		"operation": "node_registration",
	})

	// Parse request body
	var nodeData struct {
		ID          string `json:"id"`
		Address     string `json:"address"`
		Port        int    `json:"port"`
		StorageType string `json:"storage_type"`
	}

	if err := json.NewDecoder(r.Body).Decode(&nodeData); err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to parse node registration data", map[string]interface{}{
			"operation": "node_registration",
			"error":     err,
		})
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if nodeData.ID == "" || nodeData.Address == "" || nodeData.Port == 0 {
		logging.CoordinatorLogger.Error(ctx, "Missing required node registration fields", map[string]interface{}{
			"operation": "node_registration",
			"node_id":   nodeData.ID,
		})
		http.Error(w, "Missing required fields: id, address, port", http.StatusBadRequest)
		return
	}

	// Register the node with the service
	err := h.service.RegisterNodeFromAPI(nodeData.ID, nodeData.Address, nodeData.Port, nodeData.StorageType)
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to register node", map[string]interface{}{
			"operation": "node_registration",
			"node_id":   nodeData.ID,
			"error":     err,
		})
		http.Error(w, fmt.Sprintf("Failed to register node: %v", err), http.StatusInternalServerError)
		return
	}

	logging.CoordinatorLogger.Info(ctx, "Node registered successfully", map[string]interface{}{
		"operation": "node_registration",
		"node_id":   nodeData.ID,
		"address":   nodeData.Address,
		"port":      nodeData.Port,
	})

	// Return success response
	response := map[string]interface{}{
		"success": true,
		"message": "Node registered successfully",
		"node_id": nodeData.ID,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

// NodeHeartbeatHandler handles POST /nodes/{nodeId}/heartbeat for node heartbeats
func (h *HTTPHandlers) NodeHeartbeatHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	nodeID := vars["nodeId"]

	if nodeID == "" {
		http.Error(w, "Node ID is required", http.StatusBadRequest)
		return
	}

	// Parse heartbeat data
	var heartbeatData struct {
		NodeID    string    `json:"node_id"`
		Timestamp time.Time `json:"timestamp"`
		Status    string    `json:"status"`
		DiskUsage int64     `json:"disk_usage"`
	}

	if err := json.NewDecoder(r.Body).Decode(&heartbeatData); err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to parse heartbeat data", map[string]interface{}{
			"operation": "node_heartbeat",
			"node_id":   nodeID,
			"error":     err,
		})
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Update node heartbeat
	err := h.service.UpdateNodeHeartbeat(nodeID, heartbeatData.Status, heartbeatData.DiskUsage)
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to update node heartbeat", map[string]interface{}{
			"operation": "node_heartbeat",
			"node_id":   nodeID,
			"error":     err,
		})
		http.Error(w, fmt.Sprintf("Failed to update heartbeat: %v", err), http.StatusInternalServerError)
		return
	}

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Heartbeat received",
	})
}

// UnregisterNodeHandler handles DELETE /nodes/{nodeId} for node unregistration
func (h *HTTPHandlers) UnregisterNodeHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	nodeID := vars["nodeId"]

	if nodeID == "" {
		http.Error(w, "Node ID is required", http.StatusBadRequest)
		return
	}

	logging.CoordinatorLogger.Info(ctx, "Node unregistration request received", map[string]interface{}{
		"operation": "node_unregistration",
		"node_id":   nodeID,
	})

	// Unregister the node
	err := h.service.UnregisterNode(nodeID)
	if err != nil {
		logging.CoordinatorLogger.Error(ctx, "Failed to unregister node", map[string]interface{}{
			"operation": "node_unregistration",
			"node_id":   nodeID,
			"error":     err,
		})
		http.Error(w, fmt.Sprintf("Failed to unregister node: %v", err), http.StatusInternalServerError)
		return
	}

	logging.CoordinatorLogger.Info(ctx, "Node unregistered successfully", map[string]interface{}{
		"operation": "node_unregistration",
		"node_id":   nodeID,
	})

	// Return success response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Node unregistered successfully",
	})
}