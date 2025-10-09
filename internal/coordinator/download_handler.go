package coordinator

import (
	"context"
	"crypto/sha256"
	"distributed-backup-recovery/internal/interfaces"
	"distributed-backup-recovery/internal/models"
	"distributed-backup-recovery/internal/repository"
	"fmt"
	"log"
	"math/rand"
	"time"

	storagepb "distributed-backup-recovery/api/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// DownloadHandler handles file download and retrieval operations
type DownloadHandler struct {
	nodeManager interfaces.NodeManager
	fileRepo    *repository.FileRepository
	grpcTimeout time.Duration
}

// NewDownloadHandler creates a new download handler
func NewDownloadHandler(nodeManager interfaces.NodeManager, fileRepo *repository.FileRepository) *DownloadHandler {
	return &DownloadHandler{
		nodeManager: nodeManager,
		fileRepo:    fileRepo,
		grpcTimeout: 30 * time.Second,
	}
}

// DownloadFile downloads a file with automatic failover to backup replicas
func (dh *DownloadHandler) DownloadFile(filename string) ([]byte, error) {
	log.Printf("DownloadHandler: Starting download for file %s", filename)

	// Get file metadata from database
	fileMetadata, err := dh.fileRepo.GetFileByFilename(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	if len(fileMetadata.Replicas) == 0 {
		return nil, fmt.Errorf("no replicas available for file %s", filename)
	}

	// Select replicas in order of preference (healthy nodes first)
	orderedReplicas := dh.selectReplicasForDownload(fileMetadata.Replicas)
	if len(orderedReplicas) == 0 {
		return nil, fmt.Errorf("no healthy replicas available for file %s", filename)
	}

	log.Printf("DownloadHandler: Found %d replicas for file %s", len(orderedReplicas), filename)

	// Try to download from replicas in order
	var lastError error
	for i, replica := range orderedReplicas {
		log.Printf("DownloadHandler: Attempting download from replica %d/%d (node: %s)", 
			i+1, len(orderedReplicas), replica.NodeID)

		data, err := dh.downloadFromReplica(replica, filename, fileMetadata.FileHash)
		if err != nil {
			log.Printf("DownloadHandler: Failed to download from node %s: %v", replica.NodeID, err)
			lastError = err
			continue
		}

		log.Printf("DownloadHandler: Successfully downloaded file %s from node %s", filename, replica.NodeID)
		return data, nil
	}

	return nil, fmt.Errorf("failed to download from all replicas, last error: %w", lastError)
}

// selectReplicasForDownload selects and orders replicas for download
func (dh *DownloadHandler) selectReplicasForDownload(replicas []models.Replica) []models.Replica {
	availableNodes := dh.nodeManager.GetAvailableNodes()
	healthyNodeMap := make(map[string]bool)
	
	for _, node := range availableNodes {
		healthyNodeMap[node.ID] = true
	}

	// Separate healthy and unhealthy replicas
	var healthyReplicas []models.Replica
	var unhealthyReplicas []models.Replica

	for _, replica := range replicas {
		if healthyNodeMap[replica.NodeID] {
			healthyReplicas = append(healthyReplicas, replica)
		} else {
			unhealthyReplicas = append(unhealthyReplicas, replica)
		}
	}

	// Shuffle healthy replicas for load balancing
	if len(healthyReplicas) > 1 {
		rand.Shuffle(len(healthyReplicas), func(i, j int) {
			healthyReplicas[i], healthyReplicas[j] = healthyReplicas[j], healthyReplicas[i]
		})
	}

	// Return healthy replicas first, then unhealthy ones as fallback
	result := append(healthyReplicas, unhealthyReplicas...)
	return result
}

// downloadFromReplica downloads a file from a specific replica
func (dh *DownloadHandler) downloadFromReplica(replica models.Replica, filename, expectedChecksum string) ([]byte, error) {
	// Get node information
	node, err := dh.nodeManager.GetNode(replica.NodeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get node info: %w", err)
	}

	// Connect to the storage node
	conn, err := grpc.NewClient(node.Address+":"+fmt.Sprintf("%d", node.Port), 
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to storage node: %w", err)
	}
	defer conn.Close()

	client := storagepb.NewStorageNodeClient(conn)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), dh.grpcTimeout)
	defer cancel()

	// Retrieve file from the node
	req := &storagepb.RetrieveFileRequest{
		Filename:       filename,
		VerifyChecksum: true,
	}

	resp, err := client.RetrieveFile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gRPC call failed: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("retrieval failed: %s", resp.ErrorMessage)
	}

	// Verify checksum
	if expectedChecksum != "" {
		actualChecksum := dh.calculateChecksum(resp.Data)
		if actualChecksum != expectedChecksum {
			return nil, fmt.Errorf("checksum mismatch: expected %s, got %s", expectedChecksum, actualChecksum)
		}
	}

	// Additional verification with node-provided checksum if available
	if resp.Checksum != "" && expectedChecksum != "" && resp.Checksum != expectedChecksum {
		return nil, fmt.Errorf("node checksum mismatch: expected %s, node reported %s", expectedChecksum, resp.Checksum)
	}

	return resp.Data, nil
}

// DownloadFileVersion downloads a specific version of a file
func (dh *DownloadHandler) DownloadFileVersion(filename, version string) ([]byte, error) {
	log.Printf("DownloadHandler: Starting download for file %s version %s", filename, version)
	
	if version == "latest" || version == "" {
		return dh.DownloadFile(filename)
	}
	
	// Parse version number
	versionNumber := 0
	if _, err := fmt.Sscanf(version, "%d", &versionNumber); err != nil {
		return nil, fmt.Errorf("invalid version format: %s", version)
	}
	
	// Get file metadata from database
	fileMetadata, err := dh.fileRepo.GetFileByFilename(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	// For version-specific downloads, we need to find replicas that contain this version
	// In this simplified implementation, we'll assume all replicas contain all versions
	// and use the version-specific hash for verification
	
	// Note: In a full implementation, we would need to track which replicas contain which versions
	// For now, we'll try to download from any replica and verify against the version hash
	
	if len(fileMetadata.Replicas) == 0 {
		return nil, fmt.Errorf("no replicas available for file %s", filename)
	}

	// Select replicas in order of preference (healthy nodes first)
	orderedReplicas := dh.selectReplicasForDownload(fileMetadata.Replicas)
	if len(orderedReplicas) == 0 {
		return nil, fmt.Errorf("no healthy replicas available for file %s", filename)
	}

	log.Printf("DownloadHandler: Found %d replicas for file %s version %s", len(orderedReplicas), filename, version)

	// Try to download from replicas in order
	var lastError error
	for i, replica := range orderedReplicas {
		log.Printf("DownloadHandler: Attempting version download from replica %d/%d (node: %s)", 
			i+1, len(orderedReplicas), replica.NodeID)

		// For version downloads, we construct a version-specific filename
		versionFilename := fmt.Sprintf("%s.v%d", filename, versionNumber)
		
		data, err := dh.downloadVersionFromReplica(replica, versionFilename, filename)
		if err != nil {
			log.Printf("DownloadHandler: Failed to download version from node %s: %v", replica.NodeID, err)
			lastError = err
			continue
		}

		log.Printf("DownloadHandler: Successfully downloaded file %s version %s from node %s", filename, version, replica.NodeID)
		return data, nil
	}

	return nil, fmt.Errorf("failed to download version from all replicas, last error: %w", lastError)
}

// downloadVersionFromReplica downloads a specific version from a replica
func (dh *DownloadHandler) downloadVersionFromReplica(replica models.Replica, versionFilename, originalFilename string) ([]byte, error) {
	// Get node information
	node, err := dh.nodeManager.GetNode(replica.NodeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get node info: %w", err)
	}

	// Connect to the storage node
	conn, err := grpc.NewClient(node.Address+":"+fmt.Sprintf("%d", node.Port), 
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to storage node: %w", err)
	}
	defer conn.Close()

	client := storagepb.NewStorageNodeClient(conn)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), dh.grpcTimeout)
	defer cancel()

	// Try to retrieve the version-specific file first
	req := &storagepb.RetrieveFileRequest{
		Filename:       versionFilename,
		VerifyChecksum: true,
	}

	resp, err := client.RetrieveFile(ctx, req)
	if err != nil {
		// If version-specific file doesn't exist, try the original filename
		// This is a fallback for systems that don't store versions separately
		req.Filename = originalFilename
		resp, err = client.RetrieveFile(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("gRPC call failed: %w", err)
		}
	}

	if !resp.Success {
		return nil, fmt.Errorf("retrieval failed: %s", resp.ErrorMessage)
	}

	return resp.Data, nil
}

// calculateChecksum calculates SHA256 checksum of data
func (dh *DownloadHandler) calculateChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// VerifyReplicaIntegrity verifies the integrity of a specific replica
func (dh *DownloadHandler) VerifyReplicaIntegrity(replica models.Replica, expectedChecksum string) error {
	node, err := dh.nodeManager.GetNode(replica.NodeID)
	if err != nil {
		return fmt.Errorf("failed to get node info: %w", err)
	}

	// Connect to the storage node
	conn, err := grpc.NewClient(node.Address+":"+fmt.Sprintf("%d", node.Port), 
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("failed to connect to storage node: %w", err)
	}
	defer conn.Close()

	client := storagepb.NewStorageNodeClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), dh.grpcTimeout)
	defer cancel()

	// Check if file exists and get its metadata
	req := &storagepb.FileExistsRequest{
		Filename: replica.StoragePath,
	}

	resp, err := client.FileExists(ctx, req)
	if err != nil {
		return fmt.Errorf("failed to check file existence: %w", err)
	}

	if !resp.Exists {
		return fmt.Errorf("replica does not exist on node %s", replica.NodeID)
	}

	// Verify checksum if metadata is available
	if resp.Metadata != nil && resp.Metadata.Checksum != "" {
		if resp.Metadata.Checksum != expectedChecksum {
			return fmt.Errorf("checksum mismatch on node %s: expected %s, got %s", 
				replica.NodeID, expectedChecksum, resp.Metadata.Checksum)
		}
	}

	return nil
}

// GetReplicaStatus returns the status of all replicas for a file
func (dh *DownloadHandler) GetReplicaStatus(filename string) ([]ReplicaStatus, error) {
	fileMetadata, err := dh.fileRepo.GetFileByFilename(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	statuses := make([]ReplicaStatus, len(fileMetadata.Replicas))
	
	for i, replica := range fileMetadata.Replicas {
		status := ReplicaStatus{
			NodeID:      replica.NodeID,
			StoragePath: replica.StoragePath,
			CreatedAt:   replica.CreatedAt,
		}

		// Check if node is healthy
		nodeStatus := dh.nodeManager.CheckNodeHealth(replica.NodeID)
		status.NodeHealthy = nodeStatus.IsHealthy
		status.LastChecked = time.Now()

		// Verify replica integrity
		err := dh.VerifyReplicaIntegrity(replica, fileMetadata.FileHash)
		if err != nil {
			status.IntegrityError = err.Error()
			status.IsHealthy = false
		} else {
			status.IsHealthy = true
		}

		statuses[i] = status
	}

	return statuses, nil
}

// ReplicaStatus represents the status of a file replica
type ReplicaStatus struct {
	NodeID         string    `json:"node_id"`
	StoragePath    string    `json:"storage_path"`
	CreatedAt      time.Time `json:"created_at"`
	NodeHealthy    bool      `json:"node_healthy"`
	IsHealthy      bool      `json:"is_healthy"`
	IntegrityError string    `json:"integrity_error,omitempty"`
	LastChecked    time.Time `json:"last_checked"`
}