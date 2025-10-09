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
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Parse multipart form with 32MB max memory
	err := r.ParseMultipartForm(32 << 20)
	if err != nil {
		log.Printf("Error parsing multipart form: %v", err)
		http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
		return
	}

	// Get the file from the form
	file, header, err := r.FormFile("file")
	if err != nil {
		log.Printf("Error getting file from form: %v", err)
		http.Error(w, "No file provided", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// Read file data
	data, err := io.ReadAll(file)
	if err != nil {
		log.Printf("Error reading file data: %v", err)
		http.Error(w, "Failed to read file data", http.StatusInternalServerError)
		return
	}

	// Use original filename or get from form parameter
	filename := header.Filename
	if formFilename := r.FormValue("filename"); formFilename != "" {
		filename = formFilename
	}

	if filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	// Upload file through coordinator service
	err = h.service.UploadFile(filename, data)
	if err != nil {
		log.Printf("Error uploading file %s: %v", filename, err)
		http.Error(w, fmt.Sprintf("Failed to upload file: %v", err), http.StatusInternalServerError)
		return
	}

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
	vars := mux.Vars(r)
	filename := vars["filename"]

	if filename == "" {
		http.Error(w, "Filename is required", http.StatusBadRequest)
		return
	}

	// Download file through coordinator service
	data, err := h.service.DownloadFile(filename)
	if err != nil {
		log.Printf("Error downloading file %s: %v", filename, err)
		if strings.Contains(err.Error(), "not found") {
			http.Error(w, "File not found", http.StatusNotFound)
		} else {
			http.Error(w, fmt.Sprintf("Failed to download file: %v", err), http.StatusInternalServerError)
		}
		return
	}

	// Set appropriate headers for file download
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))

	// Write file data
	_, err = w.Write(data)
	if err != nil {
		log.Printf("Error writing file data for %s: %v", filename, err)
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
	
	response := map[string]interface{}{
		"healthy":       overallHealthy,
		"total_nodes":   totalNodes,
		"healthy_nodes": healthyNodes,
		"timestamp":     time.Now().UTC(),
		"service":       "coordinator",
		"version":       "1.0.0",
	}
	
	w.Header().Set("Content-Type", "application/json")
	if overallHealthy {
		w.WriteHeader(http.StatusOK)
	} else {
		w.WriteHeader(http.StatusServiceUnavailable)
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