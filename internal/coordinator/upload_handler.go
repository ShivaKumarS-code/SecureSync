package coordinator

import (
	"context"
	"crypto/sha256"
	"distributed-backup-recovery/internal/interfaces"
	"distributed-backup-recovery/internal/models"
	"distributed-backup-recovery/internal/repository"
	"distributed-backup-recovery/internal/types"
	"fmt"
	"log"
	"path/filepath"
	"time"

	storagepb "distributed-backup-recovery/api/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// UploadHandler handles file upload and replication operations
type UploadHandler struct {
	nodeManager    interfaces.NodeManager
	fileRepo       *repository.FileRepository
	replicationCount int
	grpcTimeout    time.Duration
}

// NewUploadHandler creates a new upload handler
func NewUploadHandler(nodeManager interfaces.NodeManager, fileRepo *repository.FileRepository) *UploadHandler {
	return &UploadHandler{
		nodeManager:      nodeManager,
		fileRepo:         fileRepo,
		replicationCount: 3, // Default to 3 replicas
		grpcTimeout:      30 * time.Second,
	}
}

// UploadFile handles the complete file upload process with replication
func (uh *UploadHandler) UploadFile(filename string, data []byte) error {
	log.Printf("UploadHandler: Starting upload for file %s (%d bytes)", filename, len(data))

	// Calculate file checksum
	checksum := uh.calculateChecksum(data)
	fileSize := int64(len(data))

	// Check if file already exists
	existingFile, err := uh.fileRepo.GetFileByFilename(filename)
	if err == nil {
		// File exists, handle versioning
		return uh.handleFileVersioning(existingFile, filename, data, checksum, fileSize)
	}

	// Create new file record
	fileMetadata, err := uh.fileRepo.CreateFile(filename, filename, checksum, fileSize)
	if err != nil {
		return fmt.Errorf("failed to create file record: %w", err)
	}

	// Select nodes for replication
	selectedNodes := uh.nodeManager.SelectNodesForReplication(uh.replicationCount)
	if len(selectedNodes) == 0 {
		// Clean up the file record if no nodes available
		uh.fileRepo.DeleteFile(fileMetadata.ID)
		return fmt.Errorf("no storage nodes available for replication")
	}

	log.Printf("UploadHandler: Selected %d nodes for replication: %v", len(selectedNodes), getNodeIDs(selectedNodes))

	// Replicate file to selected nodes
	successfulReplicas := 0
	var replicationErrors []error

	for _, node := range selectedNodes {
		replica, err := uh.replicateToNode(node, filename, data, checksum)
		if err != nil {
			log.Printf("UploadHandler: Failed to replicate to node %s: %v", node.ID, err)
			replicationErrors = append(replicationErrors, fmt.Errorf("node %s: %w", node.ID, err))
			continue
		}

		// Add replica record to database
		_, err = uh.fileRepo.AddReplica(fileMetadata.ID, node.ID, replica.StoragePath)
		if err != nil {
			log.Printf("UploadHandler: Failed to record replica for node %s: %v", node.ID, err)
			// Try to clean up the replica on the storage node
			uh.cleanupReplicaOnNode(node, filename)
			replicationErrors = append(replicationErrors, fmt.Errorf("failed to record replica on node %s: %w", node.ID, err))
			continue
		}

		successfulReplicas++
		log.Printf("UploadHandler: Successfully replicated to node %s", node.ID)
	}

	// Check if we have minimum required replicas
	minReplicas := 1 // At least one replica required
	if successfulReplicas < minReplicas {
		// Clean up file record and any successful replicas
		uh.cleanupFailedUpload(fileMetadata.ID, selectedNodes, filename)
		return fmt.Errorf("failed to create minimum required replicas (%d/%d successful): %v", 
			successfulReplicas, minReplicas, replicationErrors)
	}

	log.Printf("UploadHandler: Upload completed successfully with %d/%d replicas", successfulReplicas, len(selectedNodes))
	
	if len(replicationErrors) > 0 {
		log.Printf("UploadHandler: Upload completed with some failures: %v", replicationErrors)
	}

	return nil
}

// handleFileVersioning handles uploading a new version of an existing file
func (uh *UploadHandler) handleFileVersioning(existingFile *models.FileMetadata, filename string, data []byte, checksum string, fileSize int64) error {
	log.Printf("UploadHandler: File %s already exists, creating new version", filename)

	// Check if the content is actually different
	if existingFile.FileHash == checksum {
		log.Printf("UploadHandler: File %s content unchanged, skipping upload", filename)
		return nil
	}

	// For now, we'll replace the existing file (simple versioning)
	// In a more advanced implementation, we would create a new version record
	
	// Select nodes for replication (reuse existing nodes if possible)
	selectedNodes := uh.selectNodesForUpdate(existingFile)
	if len(selectedNodes) == 0 {
		return fmt.Errorf("no storage nodes available for file update")
	}

	// Update replicas on selected nodes
	successfulUpdates := 0
	var updateErrors []error

	for _, node := range selectedNodes {
		_, err := uh.replicateToNode(node, filename, data, checksum)
		if err != nil {
			log.Printf("UploadHandler: Failed to update replica on node %s: %v", node.ID, err)
			updateErrors = append(updateErrors, fmt.Errorf("node %s: %w", node.ID, err))
			continue
		}
		successfulUpdates++
	}

	if successfulUpdates == 0 {
		return fmt.Errorf("failed to update any replicas: %v", updateErrors)
	}

	// Update file metadata in database
	// For now, we'll update the existing record
	// In a full implementation, we would create a new version record
	
	log.Printf("UploadHandler: File %s updated successfully on %d/%d nodes", filename, successfulUpdates, len(selectedNodes))
	return nil
}

// selectNodesForUpdate selects nodes for updating an existing file
func (uh *UploadHandler) selectNodesForUpdate(fileMetadata *models.FileMetadata) []types.StorageNode {
	// Try to reuse existing replica nodes first
	existingNodeIDs := make(map[string]bool)
	for _, replica := range fileMetadata.Replicas {
		existingNodeIDs[replica.NodeID] = true
	}

	availableNodes := uh.nodeManager.GetAvailableNodes()
	var selectedNodes []types.StorageNode

	// First, try to use existing nodes
	for _, node := range availableNodes {
		if existingNodeIDs[node.ID] {
			selectedNodes = append(selectedNodes, node)
		}
	}

	// If we need more nodes, add additional ones
	needed := uh.replicationCount - len(selectedNodes)
	if needed > 0 {
		for _, node := range availableNodes {
			if !existingNodeIDs[node.ID] && needed > 0 {
				selectedNodes = append(selectedNodes, node)
				needed--
			}
		}
	}

	return selectedNodes
}

// replicateToNode replicates a file to a specific storage node
func (uh *UploadHandler) replicateToNode(node types.StorageNode, filename string, data []byte, checksum string) (*UploadReplicationResult, error) {
	// Connect to the storage node
	conn, err := grpc.NewClient(node.Address+":"+fmt.Sprintf("%d", node.Port), 
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to storage node: %w", err)
	}
	defer conn.Close()

	client := storagepb.NewStorageNodeClient(conn)

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), uh.grpcTimeout)
	defer cancel()

	// Store file on the node
	req := &storagepb.StoreFileRequest{
		Filename: filename,
		Data:     data,
		Checksum: checksum,
		Metadata: map[string]string{
			"original_name": filename,
			"upload_time":   time.Now().Format(time.RFC3339),
		},
	}

	resp, err := client.StoreFile(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gRPC call failed: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("storage failed: %s", resp.ErrorMessage)
	}

	// Verify checksum if provided
	if resp.ActualChecksum != "" && resp.ActualChecksum != checksum {
		// Try to clean up the corrupted file
		uh.cleanupReplicaOnNode(node, filename)
		return nil, fmt.Errorf("checksum mismatch: expected %s, got %s", checksum, resp.ActualChecksum)
	}

	return &UploadReplicationResult{
		NodeID:      node.ID,
		StoragePath: resp.StoragePath,
		Checksum:    resp.ActualChecksum,
	}, nil
}

// cleanupReplicaOnNode attempts to clean up a replica on a storage node
func (uh *UploadHandler) cleanupReplicaOnNode(node types.StorageNode, filename string) {
	conn, err := grpc.NewClient(node.Address+":"+fmt.Sprintf("%d", node.Port), 
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Printf("UploadHandler: Failed to connect for cleanup on node %s: %v", node.ID, err)
		return
	}
	defer conn.Close()

	client := storagepb.NewStorageNodeClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req := &storagepb.DeleteFileRequest{
		Filename: filename,
	}

	_, err = client.DeleteFile(ctx, req)
	if err != nil {
		log.Printf("UploadHandler: Failed to cleanup replica on node %s: %v", node.ID, err)
	}
}

// cleanupFailedUpload cleans up after a failed upload
func (uh *UploadHandler) cleanupFailedUpload(fileID int, nodes []types.StorageNode, filename string) {
	log.Printf("UploadHandler: Cleaning up failed upload for file %s", filename)

	// Delete file record from database
	if err := uh.fileRepo.DeleteFile(fileID); err != nil {
		log.Printf("UploadHandler: Failed to cleanup file record: %v", err)
	}

	// Try to cleanup replicas on all nodes
	for _, node := range nodes {
		uh.cleanupReplicaOnNode(node, filename)
	}
}

// calculateChecksum calculates SHA256 checksum of data
func (uh *UploadHandler) calculateChecksum(data []byte) string {
	hash := sha256.Sum256(data)
	return fmt.Sprintf("%x", hash)
}

// validateFilename validates the filename
func (uh *UploadHandler) validateFilename(filename string) error {
	if filename == "" {
		return fmt.Errorf("filename cannot be empty")
	}

	// Clean the filename
	cleanName := filepath.Clean(filename)
	if cleanName != filename {
		return fmt.Errorf("invalid filename: %s", filename)
	}

	// Check for path traversal attempts
	if filepath.IsAbs(filename) {
		return fmt.Errorf("absolute paths not allowed: %s", filename)
	}

	return nil
}

// UploadReplicationResult represents the result of replicating a file to a node
type UploadReplicationResult struct {
	NodeID      string
	StoragePath string
	Checksum    string
}

// SetReplicationCount sets the number of replicas to create
func (uh *UploadHandler) SetReplicationCount(count int) {
	if count > 0 {
		uh.replicationCount = count
	}
}

// GetReplicationCount returns the current replication count
func (uh *UploadHandler) GetReplicationCount() int {
	return uh.replicationCount
}