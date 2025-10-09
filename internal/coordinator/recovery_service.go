package coordinator

import (
	"context"
	"crypto/sha256"
	storagepb "distributed-backup-recovery/api/proto"
	"distributed-backup-recovery/internal/database"
	"distributed-backup-recovery/internal/interfaces"
	"distributed-backup-recovery/internal/repository"
	"distributed-backup-recovery/internal/types"
	"fmt"
	"log"
	"sync"
	"time"
)

// ConsistencyReport represents the result of a consistency check
type ConsistencyReport struct {
	TotalFiles         int                    `json:"total_files"`
	HealthyFiles       int                    `json:"healthy_files"`
	UnderReplicated    []UnderReplicatedFile  `json:"under_replicated"`
	CorruptedReplicas  []CorruptedReplica     `json:"corrupted_replicas"`
	OrphanedReplicas   []OrphanedReplica      `json:"orphaned_replicas"`
	CheckedAt          time.Time              `json:"checked_at"`
	CheckDurationMs    int64                  `json:"check_duration_ms"`
}

// UnderReplicatedFile represents a file with insufficient replicas
type UnderReplicatedFile struct {
	FileID           int      `json:"file_id"`
	Filename         string   `json:"filename"`
	ExpectedReplicas int      `json:"expected_replicas"`
	ActualReplicas   int      `json:"actual_replicas"`
	AvailableNodes   []string `json:"available_nodes"`
	MissingReplicas  int      `json:"missing_replicas"`
}

// CorruptedReplica represents a replica with checksum mismatch
type CorruptedReplica struct {
	ReplicaID       int    `json:"replica_id"`
	FileID          int    `json:"file_id"`
	Filename        string `json:"filename"`
	NodeID          string `json:"node_id"`
	StoragePath     string `json:"storage_path"`
	ExpectedHash    string `json:"expected_hash"`
	ActualHash      string `json:"actual_hash"`
	NodeHealthy     bool   `json:"node_healthy"`
}

// OrphanedReplica represents a replica on a failed node
type OrphanedReplica struct {
	ReplicaID   int    `json:"replica_id"`
	FileID      int    `json:"file_id"`
	Filename    string `json:"filename"`
	NodeID      string `json:"node_id"`
	StoragePath string `json:"storage_path"`
	LastSeen    time.Time `json:"last_seen"`
}

// ReplicationResult represents the result of a re-replication operation
type ReplicationResult struct {
	FileID          int      `json:"file_id"`
	Filename        string   `json:"filename"`
	Success         bool     `json:"success"`
	NewReplicas     []string `json:"new_replicas"`
	ErrorMessage    string   `json:"error_message,omitempty"`
}

// RecoveryService handles recovery and maintenance operations
type RecoveryService struct {
	db              *database.DB
	nodeManager     interfaces.NodeManager
	fileRepo        *repository.FileRepository
	nodeRepo        *repository.NodeRepository
	uploadHandler   *UploadHandler
	targetReplicas  int
	maxConcurrency  int
}

// NewRecoveryService creates a new recovery service instance
func NewRecoveryService(
	db *database.DB,
	nodeManager interfaces.NodeManager,
	fileRepo *repository.FileRepository,
	nodeRepo *repository.NodeRepository,
	uploadHandler *UploadHandler,
) *RecoveryService {
	return &RecoveryService{
		db:             db,
		nodeManager:    nodeManager,
		fileRepo:       fileRepo,
		nodeRepo:       nodeRepo,
		uploadHandler:  uploadHandler,
		targetReplicas: 3, // Default target replica count
		maxConcurrency: 5, // Maximum concurrent operations
	}
}

// CheckReplicaConsistency performs a comprehensive consistency check on all files
func (rs *RecoveryService) CheckReplicaConsistency() (*ConsistencyReport, error) {
	startTime := time.Now()
	log.Println("RecoveryService: Starting replica consistency check")

	report := &ConsistencyReport{
		UnderReplicated:   []UnderReplicatedFile{},
		CorruptedReplicas: []CorruptedReplica{},
		OrphanedReplicas:  []OrphanedReplica{},
		CheckedAt:         startTime,
	}

	// Get all files from the database
	files, err := rs.db.ListFiles(1000, 0) // Check up to 1000 files
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	report.TotalFiles = len(files)
	log.Printf("RecoveryService: Checking consistency for %d files", len(files))

	// Check each file concurrently with limited concurrency
	semaphore := make(chan struct{}, rs.maxConcurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, file := range files {
		wg.Add(1)
		go func(f database.FileRecord) {
			defer wg.Done()
			semaphore <- struct{}{} // Acquire semaphore
			defer func() { <-semaphore }() // Release semaphore

			fileReport := rs.checkFileConsistency(f)
			
			mu.Lock()
			defer mu.Unlock()
			
			if len(fileReport.UnderReplicated) > 0 {
				report.UnderReplicated = append(report.UnderReplicated, fileReport.UnderReplicated...)
			}
			if len(fileReport.CorruptedReplicas) > 0 {
				report.CorruptedReplicas = append(report.CorruptedReplicas, fileReport.CorruptedReplicas...)
			}
			if len(fileReport.OrphanedReplicas) > 0 {
				report.OrphanedReplicas = append(report.OrphanedReplicas, fileReport.OrphanedReplicas...)
			}
			if fileReport.IsHealthy {
				report.HealthyFiles++
			}
		}(file)
	}

	wg.Wait()

	report.CheckDurationMs = time.Since(startTime).Milliseconds()
	
	log.Printf("RecoveryService: Consistency check completed in %dms", report.CheckDurationMs)
	log.Printf("RecoveryService: Results - Healthy: %d, Under-replicated: %d, Corrupted: %d, Orphaned: %d",
		report.HealthyFiles, len(report.UnderReplicated), len(report.CorruptedReplicas), len(report.OrphanedReplicas))

	return report, nil
}

// fileConsistencyReport represents the consistency check result for a single file
type fileConsistencyReport struct {
	IsHealthy         bool
	UnderReplicated   []UnderReplicatedFile
	CorruptedReplicas []CorruptedReplica
	OrphanedReplicas  []OrphanedReplica
}

// checkFileConsistency checks the consistency of a single file
func (rs *RecoveryService) checkFileConsistency(file database.FileRecord) fileConsistencyReport {
	report := fileConsistencyReport{
		IsHealthy:         true,
		UnderReplicated:   []UnderReplicatedFile{},
		CorruptedReplicas: []CorruptedReplica{},
		OrphanedReplicas:  []OrphanedReplica{},
	}

	// Get all replicas for this file
	replicas, err := rs.db.GetReplicasByFileID(file.ID)
	if err != nil {
		log.Printf("RecoveryService: Error getting replicas for file %s: %v", file.Filename, err)
		report.IsHealthy = false
		return report
	}

	// Check replica count
	if len(replicas) < rs.targetReplicas {
		availableNodes := rs.nodeManager.GetAvailableNodes()
		nodeIDs := make([]string, len(availableNodes))
		for i, node := range availableNodes {
			nodeIDs[i] = node.ID
		}

		underReplicated := UnderReplicatedFile{
			FileID:           file.ID,
			Filename:         file.Filename,
			ExpectedReplicas: rs.targetReplicas,
			ActualReplicas:   len(replicas),
			AvailableNodes:   nodeIDs,
			MissingReplicas:  rs.targetReplicas - len(replicas),
		}
		report.UnderReplicated = append(report.UnderReplicated, underReplicated)
		report.IsHealthy = false
	}

	// Check each replica for corruption and orphaned status
	for _, replica := range replicas {
		// Check if node is healthy
		nodeStatus := rs.nodeManager.CheckNodeHealth(replica.NodeID)
		
		if !nodeStatus.IsHealthy {
			// This is an orphaned replica
			orphaned := OrphanedReplica{
				ReplicaID:   replica.ID,
				FileID:      replica.FileID,
				Filename:    file.Filename,
				NodeID:      replica.NodeID,
				StoragePath: replica.StoragePath,
				LastSeen:    nodeStatus.LastHeartbeat,
			}
			report.OrphanedReplicas = append(report.OrphanedReplicas, orphaned)
			report.IsHealthy = false
			continue
		}

		// Verify checksum if node is healthy
		if corrupted := rs.verifyReplicaChecksum(file, replica); corrupted != nil {
			corrupted.NodeHealthy = nodeStatus.IsHealthy
			report.CorruptedReplicas = append(report.CorruptedReplicas, *corrupted)
			report.IsHealthy = false
		}
	}

	return report
}

// verifyReplicaChecksum verifies the checksum of a replica against the expected hash
func (rs *RecoveryService) verifyReplicaChecksum(file database.FileRecord, replica database.ReplicaRecord) *CorruptedReplica {
	// Get the storage node client
	_, err := rs.nodeManager.GetNode(replica.NodeID)
	if err != nil {
		log.Printf("RecoveryService: Error getting node %s: %v", replica.NodeID, err)
		return &CorruptedReplica{
			ReplicaID:    replica.ID,
			FileID:       replica.FileID,
			Filename:     file.Filename,
			NodeID:       replica.NodeID,
			StoragePath:  replica.StoragePath,
			ExpectedHash: file.FileHash,
			ActualHash:   "ERROR_GETTING_NODE",
		}
	}

	// Get node manager's gRPC client
	nodeManager, ok := rs.nodeManager.(*NodeManager)
	if !ok {
		log.Printf("RecoveryService: NodeManager is not the expected type")
		return &CorruptedReplica{
			ReplicaID:    replica.ID,
			FileID:       replica.FileID,
			Filename:     file.Filename,
			NodeID:       replica.NodeID,
			StoragePath:  replica.StoragePath,
			ExpectedHash: file.FileHash,
			ActualHash:   "ERROR_NODE_MANAGER_TYPE",
		}
	}

	nodeManager.mu.RLock()
	client, exists := nodeManager.nodeClients[replica.NodeID]
	nodeManager.mu.RUnlock()

	if !exists {
		log.Printf("RecoveryService: No gRPC client for node %s", replica.NodeID)
		return &CorruptedReplica{
			ReplicaID:    replica.ID,
			FileID:       replica.FileID,
			Filename:     file.Filename,
			NodeID:       replica.NodeID,
			StoragePath:  replica.StoragePath,
			ExpectedHash: file.FileHash,
			ActualHash:   "ERROR_NO_CLIENT",
		}
	}

	// Retrieve file from storage node to verify checksum
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.RetrieveFile(ctx, &storagepb.RetrieveFileRequest{
		Filename:       file.Filename,
		VerifyChecksum: true,
	})

	if err != nil {
		log.Printf("RecoveryService: Error retrieving file %s from node %s: %v", file.Filename, replica.NodeID, err)
		return &CorruptedReplica{
			ReplicaID:    replica.ID,
			FileID:       replica.FileID,
			Filename:     file.Filename,
			NodeID:       replica.NodeID,
			StoragePath:  replica.StoragePath,
			ExpectedHash: file.FileHash,
			ActualHash:   fmt.Sprintf("ERROR_RETRIEVE: %v", err),
		}
	}

	if !resp.Success {
		return &CorruptedReplica{
			ReplicaID:    replica.ID,
			FileID:       replica.FileID,
			Filename:     file.Filename,
			NodeID:       replica.NodeID,
			StoragePath:  replica.StoragePath,
			ExpectedHash: file.FileHash,
			ActualHash:   fmt.Sprintf("ERROR_RESPONSE: %s", resp.ErrorMessage),
		}
	}

	// Calculate actual checksum
	actualHash := fmt.Sprintf("%x", sha256.Sum256(resp.Data))

	// Compare checksums
	if actualHash != file.FileHash {
		log.Printf("RecoveryService: Checksum mismatch for file %s on node %s: expected %s, got %s",
			file.Filename, replica.NodeID, file.FileHash, actualHash)
		return &CorruptedReplica{
			ReplicaID:    replica.ID,
			FileID:       replica.FileID,
			Filename:     file.Filename,
			NodeID:       replica.NodeID,
			StoragePath:  replica.StoragePath,
			ExpectedHash: file.FileHash,
			ActualHash:   actualHash,
		}
	}

	return nil // No corruption detected
}

// ReplicateUnderReplicatedFiles automatically creates new replicas for under-replicated files
func (rs *RecoveryService) ReplicateUnderReplicatedFiles(underReplicatedFiles []UnderReplicatedFile) ([]ReplicationResult, error) {
	log.Printf("RecoveryService: Starting re-replication for %d under-replicated files", len(underReplicatedFiles))
	
	results := make([]ReplicationResult, 0, len(underReplicatedFiles))
	semaphore := make(chan struct{}, rs.maxConcurrency)
	var wg sync.WaitGroup
	var mu sync.Mutex

	for _, underReplicated := range underReplicatedFiles {
		wg.Add(1)
		go func(ur UnderReplicatedFile) {
			defer wg.Done()
			semaphore <- struct{}{} // Acquire semaphore
			defer func() { <-semaphore }() // Release semaphore

			result := rs.replicateFile(ur)
			
			mu.Lock()
			results = append(results, result)
			mu.Unlock()
		}(underReplicated)
	}

	wg.Wait()

	successCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
		}
	}

	log.Printf("RecoveryService: Re-replication completed. Success: %d/%d", successCount, len(results))
	return results, nil
}

// replicateFile creates additional replicas for a single under-replicated file
func (rs *RecoveryService) replicateFile(underReplicated UnderReplicatedFile) ReplicationResult {
	result := ReplicationResult{
		FileID:      underReplicated.FileID,
		Filename:    underReplicated.Filename,
		Success:     false,
		NewReplicas: []string{},
	}

	// Get the file metadata
	fileMetadata, err := rs.fileRepo.GetFileByID(underReplicated.FileID)
	if err != nil {
		result.ErrorMessage = fmt.Sprintf("Failed to get file metadata: %v", err)
		return result
	}

	// Find a healthy replica to copy from
	var sourceData []byte
	var sourceNodeID string
	
	for _, replica := range fileMetadata.Replicas {
		nodeStatus := rs.nodeManager.CheckNodeHealth(replica.NodeID)
		if !nodeStatus.IsHealthy {
			continue
		}

		// Try to retrieve the file from this replica
		data, err := rs.retrieveFileFromNode(replica.NodeID, fileMetadata.Filename)
		if err != nil {
			log.Printf("RecoveryService: Failed to retrieve file %s from node %s: %v", 
				fileMetadata.Filename, replica.NodeID, err)
			continue
		}

		// Verify checksum
		actualHash := fmt.Sprintf("%x", sha256.Sum256(data))
		if actualHash != fileMetadata.FileHash {
			log.Printf("RecoveryService: Checksum mismatch when retrieving file %s from node %s", 
				fileMetadata.Filename, replica.NodeID)
			continue
		}

		sourceData = data
		sourceNodeID = replica.NodeID
		break
	}

	if sourceData == nil {
		result.ErrorMessage = "No healthy replica found to copy from"
		return result
	}

	log.Printf("RecoveryService: Retrieved file %s from source node %s for re-replication", 
		fileMetadata.Filename, sourceNodeID)

	// Select nodes for new replicas
	neededReplicas := underReplicated.MissingReplicas
	availableNodes := rs.nodeManager.GetAvailableNodes()
	
	// Filter out nodes that already have this file
	existingNodeIDs := make(map[string]bool)
	for _, replica := range fileMetadata.Replicas {
		existingNodeIDs[replica.NodeID] = true
	}

	var candidateNodes []types.StorageNode
	for _, node := range availableNodes {
		if !existingNodeIDs[node.ID] {
			candidateNodes = append(candidateNodes, node)
		}
	}

	if len(candidateNodes) < neededReplicas {
		result.ErrorMessage = fmt.Sprintf("Not enough available nodes: need %d, have %d", 
			neededReplicas, len(candidateNodes))
		return result
	}

	// Select the required number of nodes
	selectedNodes := candidateNodes[:neededReplicas]

	// Create replicas on selected nodes
	successfulReplicas := []string{}
	for _, node := range selectedNodes {
		err := rs.storeFileOnNode(node.ID, fileMetadata.Filename, sourceData, fileMetadata.FileHash)
		if err != nil {
			log.Printf("RecoveryService: Failed to store file %s on node %s: %v", 
				fileMetadata.Filename, node.ID, err)
			continue
		}

		// Add replica record to database
		_, err = rs.fileRepo.AddReplica(fileMetadata.ID, node.ID, fileMetadata.Filename)
		if err != nil {
			log.Printf("RecoveryService: Failed to add replica record for file %s on node %s: %v", 
				fileMetadata.Filename, node.ID, err)
			// Try to clean up the stored file
			rs.deleteFileFromNode(node.ID, fileMetadata.Filename)
			continue
		}

		successfulReplicas = append(successfulReplicas, node.ID)
		log.Printf("RecoveryService: Successfully created replica of file %s on node %s", 
			fileMetadata.Filename, node.ID)
	}

	if len(successfulReplicas) > 0 {
		result.Success = true
		result.NewReplicas = successfulReplicas
		log.Printf("RecoveryService: Successfully created %d new replicas for file %s", 
			len(successfulReplicas), fileMetadata.Filename)
	} else {
		result.ErrorMessage = "Failed to create any new replicas"
	}

	return result
}

// CleanupOrphanedReplicas removes replica records for replicas on failed nodes
func (rs *RecoveryService) CleanupOrphanedReplicas(orphanedReplicas []OrphanedReplica) error {
	log.Printf("RecoveryService: Cleaning up %d orphaned replicas", len(orphanedReplicas))

	for _, orphaned := range orphanedReplicas {
		err := rs.fileRepo.RemoveReplica(orphaned.ReplicaID)
		if err != nil {
			log.Printf("RecoveryService: Failed to remove orphaned replica %d: %v", orphaned.ReplicaID, err)
			continue
		}
		log.Printf("RecoveryService: Removed orphaned replica %d for file %s on failed node %s", 
			orphaned.ReplicaID, orphaned.Filename, orphaned.NodeID)
	}

	return nil
}

// CleanupCorruptedReplicas removes corrupted replica records and optionally recreates them
func (rs *RecoveryService) CleanupCorruptedReplicas(corruptedReplicas []CorruptedReplica, recreate bool) error {
	log.Printf("RecoveryService: Cleaning up %d corrupted replicas (recreate: %v)", len(corruptedReplicas), recreate)

	for _, corrupted := range corruptedReplicas {
		// Remove the corrupted replica record
		err := rs.fileRepo.RemoveReplica(corrupted.ReplicaID)
		if err != nil {
			log.Printf("RecoveryService: Failed to remove corrupted replica %d: %v", corrupted.ReplicaID, err)
			continue
		}

		// Try to delete the corrupted file from the storage node if the node is healthy
		if corrupted.NodeHealthy {
			err = rs.deleteFileFromNode(corrupted.NodeID, corrupted.Filename)
			if err != nil {
				log.Printf("RecoveryService: Failed to delete corrupted file %s from node %s: %v", 
					corrupted.Filename, corrupted.NodeID, err)
			}
		}

		log.Printf("RecoveryService: Removed corrupted replica %d for file %s on node %s", 
			corrupted.ReplicaID, corrupted.Filename, corrupted.NodeID)

		// Recreate the replica if requested and node is healthy
		if recreate && corrupted.NodeHealthy {
			err = rs.recreateReplicaOnNode(corrupted)
			if err != nil {
				log.Printf("RecoveryService: Failed to recreate replica for file %s on node %s: %v", 
					corrupted.Filename, corrupted.NodeID, err)
			}
		}
	}

	return nil
}

// recreateReplicaOnNode recreates a replica on a specific node
func (rs *RecoveryService) recreateReplicaOnNode(corrupted CorruptedReplica) error {
	// Get the file metadata
	fileMetadata, err := rs.fileRepo.GetFileByID(corrupted.FileID)
	if err != nil {
		return fmt.Errorf("failed to get file metadata: %w", err)
	}

	// Find a healthy replica to copy from
	var sourceData []byte
	for _, replica := range fileMetadata.Replicas {
		if replica.NodeID == corrupted.NodeID {
			continue // Skip the corrupted node
		}

		nodeStatus := rs.nodeManager.CheckNodeHealth(replica.NodeID)
		if !nodeStatus.IsHealthy {
			continue
		}

		data, err := rs.retrieveFileFromNode(replica.NodeID, fileMetadata.Filename)
		if err != nil {
			continue
		}

		// Verify checksum
		actualHash := fmt.Sprintf("%x", sha256.Sum256(data))
		if actualHash != fileMetadata.FileHash {
			continue
		}

		sourceData = data
		break
	}

	if sourceData == nil {
		return fmt.Errorf("no healthy replica found to copy from")
	}

	// Store the file on the target node
	err = rs.storeFileOnNode(corrupted.NodeID, fileMetadata.Filename, sourceData, fileMetadata.FileHash)
	if err != nil {
		return fmt.Errorf("failed to store file on node: %w", err)
	}

	// Add replica record back to database
	_, err = rs.fileRepo.AddReplica(fileMetadata.ID, corrupted.NodeID, fileMetadata.Filename)
	if err != nil {
		// Clean up the stored file if database update fails
		rs.deleteFileFromNode(corrupted.NodeID, fileMetadata.Filename)
		return fmt.Errorf("failed to add replica record: %w", err)
	}

	log.Printf("RecoveryService: Successfully recreated replica for file %s on node %s", 
		fileMetadata.Filename, corrupted.NodeID)
	return nil
}

// Helper methods for interacting with storage nodes

// retrieveFileFromNode retrieves a file from a specific storage node
func (rs *RecoveryService) retrieveFileFromNode(nodeID, filename string) ([]byte, error) {
	nodeManager, ok := rs.nodeManager.(*NodeManager)
	if !ok {
		return nil, fmt.Errorf("node manager is not the expected type")
	}

	nodeManager.mu.RLock()
	client, exists := nodeManager.nodeClients[nodeID]
	nodeManager.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("no gRPC client for node %s", nodeID)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.RetrieveFile(ctx, &storagepb.RetrieveFileRequest{
		Filename:       filename,
		VerifyChecksum: false, // We'll verify ourselves
	})

	if err != nil {
		return nil, fmt.Errorf("gRPC call failed: %w", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("retrieve failed: %s", resp.ErrorMessage)
	}

	return resp.Data, nil
}

// storeFileOnNode stores a file on a specific storage node
func (rs *RecoveryService) storeFileOnNode(nodeID, filename string, data []byte, expectedChecksum string) error {
	nodeManager, ok := rs.nodeManager.(*NodeManager)
	if !ok {
		return fmt.Errorf("node manager is not the expected type")
	}

	nodeManager.mu.RLock()
	client, exists := nodeManager.nodeClients[nodeID]
	nodeManager.mu.RUnlock()

	if !exists {
		return fmt.Errorf("no gRPC client for node %s", nodeID)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	resp, err := client.StoreFile(ctx, &storagepb.StoreFileRequest{
		Filename: filename,
		Data:     data,
		Checksum: expectedChecksum,
	})

	if err != nil {
		return fmt.Errorf("gRPC call failed: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("store failed: %s", resp.ErrorMessage)
	}

	// Verify the checksum matches
	if resp.ActualChecksum != expectedChecksum {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedChecksum, resp.ActualChecksum)
	}

	return nil
}

// deleteFileFromNode deletes a file from a specific storage node
func (rs *RecoveryService) deleteFileFromNode(nodeID, filename string) error {
	nodeManager, ok := rs.nodeManager.(*NodeManager)
	if !ok {
		return fmt.Errorf("node manager is not the expected type")
	}

	nodeManager.mu.RLock()
	client, exists := nodeManager.nodeClients[nodeID]
	nodeManager.mu.RUnlock()

	if !exists {
		return fmt.Errorf("no gRPC client for node %s", nodeID)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := client.DeleteFile(ctx, &storagepb.DeleteFileRequest{
		Filename: filename,
	})

	if err != nil {
		return fmt.Errorf("gRPC call failed: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("delete failed: %s", resp.ErrorMessage)
	}

	return nil
}

// TriggerManualReReplication manually triggers re-replication for specific files
func (rs *RecoveryService) TriggerManualReReplication(filenames []string) ([]ReplicationResult, error) {
	log.Printf("RecoveryService: Manual re-replication triggered for %d files", len(filenames))

	var underReplicatedFiles []UnderReplicatedFile
	
	for _, filename := range filenames {
		fileMetadata, err := rs.fileRepo.GetFileByFilename(filename)
		if err != nil {
			log.Printf("RecoveryService: File %s not found: %v", filename, err)
			continue
		}

		replicaCount := len(fileMetadata.Replicas)
		if replicaCount < rs.targetReplicas {
			availableNodes := rs.nodeManager.GetAvailableNodes()
			nodeIDs := make([]string, len(availableNodes))
			for i, node := range availableNodes {
				nodeIDs[i] = node.ID
			}

			underReplicatedFiles = append(underReplicatedFiles, UnderReplicatedFile{
				FileID:           fileMetadata.ID,
				Filename:         fileMetadata.Filename,
				ExpectedReplicas: rs.targetReplicas,
				ActualReplicas:   replicaCount,
				AvailableNodes:   nodeIDs,
				MissingReplicas:  rs.targetReplicas - replicaCount,
			})
		}
	}

	if len(underReplicatedFiles) == 0 {
		log.Println("RecoveryService: No under-replicated files found for manual re-replication")
		return []ReplicationResult{}, nil
	}

	return rs.ReplicateUnderReplicatedFiles(underReplicatedFiles)
}

// SetTargetReplicas sets the target number of replicas for files
func (rs *RecoveryService) SetTargetReplicas(count int) {
	if count > 0 {
		rs.targetReplicas = count
		log.Printf("RecoveryService: Target replica count set to %d", count)
	}
}

// GetTargetReplicas returns the current target replica count
func (rs *RecoveryService) GetTargetReplicas() int {
	return rs.targetReplicas
}

// AutoRecoveryService handles automatic recovery operations
type AutoRecoveryService struct {
	recoveryService     *RecoveryService
	checkInterval       time.Duration
	autoReReplicate     bool
	autoCleanupOrphaned bool
	ticker              *time.Ticker
	stopCh              chan struct{}
	mu                  sync.RWMutex
}

// NewAutoRecoveryService creates a new automatic recovery service
func NewAutoRecoveryService(recoveryService *RecoveryService) *AutoRecoveryService {
	return &AutoRecoveryService{
		recoveryService:     recoveryService,
		checkInterval:       6 * time.Hour, // Default: check every 6 hours
		autoReReplicate:     true,          // Default: automatically re-replicate
		autoCleanupOrphaned: true,          // Default: automatically cleanup orphaned replicas
		stopCh:              make(chan struct{}),
	}
}

// Start begins the automatic recovery process
func (ars *AutoRecoveryService) Start() {
	ars.mu.Lock()
	defer ars.mu.Unlock()

	if ars.ticker != nil {
		return // Already started
	}

	ars.ticker = time.NewTicker(ars.checkInterval)
	go ars.recoveryLoop()
	log.Printf("AutoRecoveryService: Started automatic recovery checks (interval: %v)", ars.checkInterval)
}

// Stop stops the automatic recovery process
func (ars *AutoRecoveryService) Stop() {
	ars.mu.Lock()
	defer ars.mu.Unlock()

	if ars.ticker != nil {
		ars.ticker.Stop()
		ars.ticker = nil
	}

	close(ars.stopCh)
	log.Println("AutoRecoveryService: Stopped automatic recovery checks")
}

// recoveryLoop runs the periodic recovery checks
func (ars *AutoRecoveryService) recoveryLoop() {
	for {
		select {
		case <-ars.ticker.C:
			ars.performAutomaticRecovery()
		case <-ars.stopCh:
			return
		}
	}
}

// performAutomaticRecovery performs a full automatic recovery cycle
func (ars *AutoRecoveryService) performAutomaticRecovery() {
	log.Println("AutoRecoveryService: Starting automatic recovery cycle")
	startTime := time.Now()

	// Perform consistency check
	report, err := ars.recoveryService.CheckReplicaConsistency()
	if err != nil {
		log.Printf("AutoRecoveryService: Error during consistency check: %v", err)
		return
	}

	log.Printf("AutoRecoveryService: Consistency check completed - Healthy: %d, Under-replicated: %d, Corrupted: %d, Orphaned: %d",
		report.HealthyFiles, len(report.UnderReplicated), len(report.CorruptedReplicas), len(report.OrphanedReplicas))

	// Automatic cleanup of orphaned replicas
	if ars.autoCleanupOrphaned && len(report.OrphanedReplicas) > 0 {
		log.Printf("AutoRecoveryService: Cleaning up %d orphaned replicas", len(report.OrphanedReplicas))
		err := ars.recoveryService.CleanupOrphanedReplicas(report.OrphanedReplicas)
		if err != nil {
			log.Printf("AutoRecoveryService: Error cleaning up orphaned replicas: %v", err)
		} else {
			log.Printf("AutoRecoveryService: Successfully cleaned up %d orphaned replicas", len(report.OrphanedReplicas))
		}
	}

	// Automatic cleanup of corrupted replicas (without recreation to avoid conflicts)
	if len(report.CorruptedReplicas) > 0 {
		log.Printf("AutoRecoveryService: Cleaning up %d corrupted replicas", len(report.CorruptedReplicas))
		err := ars.recoveryService.CleanupCorruptedReplicas(report.CorruptedReplicas, false)
		if err != nil {
			log.Printf("AutoRecoveryService: Error cleaning up corrupted replicas: %v", err)
		} else {
			log.Printf("AutoRecoveryService: Successfully cleaned up %d corrupted replicas", len(report.CorruptedReplicas))
		}
	}

	// Automatic re-replication of under-replicated files
	if ars.autoReReplicate && len(report.UnderReplicated) > 0 {
		log.Printf("AutoRecoveryService: Re-replicating %d under-replicated files", len(report.UnderReplicated))
		results, err := ars.recoveryService.ReplicateUnderReplicatedFiles(report.UnderReplicated)
		if err != nil {
			log.Printf("AutoRecoveryService: Error during re-replication: %v", err)
		} else {
			successCount := 0
			for _, result := range results {
				if result.Success {
					successCount++
				}
			}
			log.Printf("AutoRecoveryService: Re-replication completed - Success: %d/%d", successCount, len(results))
		}
	}

	duration := time.Since(startTime)
	log.Printf("AutoRecoveryService: Automatic recovery cycle completed in %v", duration)
}

// SetCheckInterval sets the interval for automatic recovery checks
func (ars *AutoRecoveryService) SetCheckInterval(interval time.Duration) {
	ars.mu.Lock()
	defer ars.mu.Unlock()

	ars.checkInterval = interval
	
	// Restart ticker if running
	if ars.ticker != nil {
		ars.ticker.Stop()
		ars.ticker = time.NewTicker(interval)
	}
	
	log.Printf("AutoRecoveryService: Check interval set to %v", interval)
}

// SetAutoReReplicate enables or disables automatic re-replication
func (ars *AutoRecoveryService) SetAutoReReplicate(enabled bool) {
	ars.mu.Lock()
	defer ars.mu.Unlock()
	
	ars.autoReReplicate = enabled
	log.Printf("AutoRecoveryService: Automatic re-replication set to %v", enabled)
}

// SetAutoCleanupOrphaned enables or disables automatic cleanup of orphaned replicas
func (ars *AutoRecoveryService) SetAutoCleanupOrphaned(enabled bool) {
	ars.mu.Lock()
	defer ars.mu.Unlock()
	
	ars.autoCleanupOrphaned = enabled
	log.Printf("AutoRecoveryService: Automatic orphaned replica cleanup set to %v", enabled)
}

// GetConfiguration returns the current auto-recovery configuration
func (ars *AutoRecoveryService) GetConfiguration() map[string]interface{} {
	ars.mu.RLock()
	defer ars.mu.RUnlock()
	
	return map[string]interface{}{
		"check_interval":         ars.checkInterval.String(),
		"auto_re_replicate":      ars.autoReReplicate,
		"auto_cleanup_orphaned":  ars.autoCleanupOrphaned,
		"is_running":             ars.ticker != nil,
	}
}

// TriggerImmediateRecovery triggers an immediate recovery cycle
func (ars *AutoRecoveryService) TriggerImmediateRecovery() {
	log.Println("AutoRecoveryService: Immediate recovery cycle triggered")
	go ars.performAutomaticRecovery()
}