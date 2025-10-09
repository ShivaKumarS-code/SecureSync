package coordinator

import (
	"context"
	"distributed-backup-recovery/internal/config"
	"distributed-backup-recovery/internal/database"
	"distributed-backup-recovery/internal/interfaces"
	"distributed-backup-recovery/internal/repository"
	"distributed-backup-recovery/internal/types"
	"fmt"
	"log"
	"time"
)

// Service implements the CoordinatorService interface
type Service struct {
	config            *config.CoordinatorConfig
	db                *database.DB
	nodeManager       interfaces.NodeManager
	uploadHandler     *UploadHandler
	downloadHandler   *DownloadHandler
	fileRepo          *repository.FileRepository
	versionRepo       *repository.VersionRepository
	httpServer        *HTTPServer
	recoveryService   *RecoveryService
	autoRecoveryService *AutoRecoveryService
}

// NewService creates a new coordinator service instance
func NewService(cfg *config.CoordinatorConfig) (*Service, error) {
	// Initialize database connection
	dbConfig := database.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Password: "password",
		DBName:   "distributed_backup",
		SSLMode:  "disable",
	}
	
	db, err := database.NewConnection(dbConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	// Run database migrations
	if err := db.RunMigrations(); err != nil {
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	}

	// Initialize repositories
	nodeRepo := repository.NewNodeRepository(db)
	fileRepo := repository.NewFileRepository(db)
	versionRepo := repository.NewVersionRepository(db)

	// Initialize node manager
	nodeManager := NewNodeManager(nodeRepo)

	// Initialize upload handler
	uploadHandler := NewUploadHandler(nodeManager, fileRepo)

	// Initialize download handler
	downloadHandler := NewDownloadHandler(nodeManager, fileRepo)

	// Initialize recovery service
	recoveryService := NewRecoveryService(db, nodeManager, fileRepo, nodeRepo, uploadHandler)
	
	// Initialize auto-recovery service
	autoRecoveryService := NewAutoRecoveryService(recoveryService)

	service := &Service{
		config:              cfg,
		db:                  db,
		nodeManager:         nodeManager,
		uploadHandler:       uploadHandler,
		downloadHandler:     downloadHandler,
		fileRepo:            fileRepo,
		versionRepo:         versionRepo,
		recoveryService:     recoveryService,
		autoRecoveryService: autoRecoveryService,
	}

	// Initialize HTTP server
	httpServer := NewHTTPServer(service, cfg.Address, cfg.Port)
	service.httpServer = httpServer

	return service, nil
}

// Start starts the coordinator service
func (s *Service) Start() error {
	// Start the node manager for health checking
	if nodeManager, ok := s.nodeManager.(*NodeManager); ok {
		nodeManager.Start()
	}
	
	// Start the auto-recovery service
	s.autoRecoveryService.Start()
	
	// Start the HTTP server
	if err := s.httpServer.Start(); err != nil {
		return fmt.Errorf("failed to start HTTP server: %w", err)
	}
	
	return nil
}

// Stop stops the coordinator service
func (s *Service) Stop() error {
	// Stop the HTTP server with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if s.httpServer != nil {
		if err := s.httpServer.Stop(ctx); err != nil {
			log.Printf("Error stopping HTTP server: %v", err)
		}
	}
	
	// Stop the auto-recovery service
	if s.autoRecoveryService != nil {
		s.autoRecoveryService.Stop()
	}
	
	// Stop the node manager
	if nodeManager, ok := s.nodeManager.(*NodeManager); ok {
		nodeManager.Stop()
	}
	
	// Close database connection
	if s.db != nil {
		s.db.Close()
	}
	
	return nil
}

// UploadFile uploads a file to the distributed storage system
func (s *Service) UploadFile(filename string, data []byte) error {
	return s.uploadHandler.UploadFile(filename, data)
}

// DownloadFile downloads a file from the distributed storage system
func (s *Service) DownloadFile(filename string) ([]byte, error) {
	return s.downloadHandler.DownloadFile(filename)
}

// DownloadFileVersion downloads a specific version of a file
func (s *Service) DownloadFileVersion(filename string, version string) ([]byte, error) {
	return s.downloadHandler.DownloadFileVersion(filename, version)
}

// ListFiles lists all files in the system
func (s *Service) ListFiles() ([]interfaces.FileMetadata, error) {
	// Get files from repository with a reasonable limit
	fileInfos, err := s.fileRepo.ListFiles(100, 0)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}

	// Convert to interface format
	result := make([]interfaces.FileMetadata, len(fileInfos))
	for i, fileInfo := range fileInfos {
		result[i] = interfaces.FileMetadata{
			Filename:     fileInfo.Filename,
			OriginalName: fileInfo.OriginalName,
			FileSize:     fileInfo.FileSize,
			CreatedAt:    fileInfo.CreatedAt,
			// Note: We're not loading full metadata here for performance
			// In a real implementation, we might want pagination or lazy loading
		}
	}

	return result, nil
}

// GetFileVersions gets all versions of a specific file
func (s *Service) GetFileVersions(filename string) ([]interfaces.FileVersion, error) {
	versions, err := s.versionRepo.GetVersionsByFilename(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to get file versions: %w", err)
	}

	// Convert to interface format
	result := make([]interfaces.FileVersion, len(versions))
	for i, version := range versions {
		result[i] = interfaces.FileVersion{
			ID:            version.VersionNumber, // Use version number as ID for API
			FileID:        0, // Not needed for API response
			VersionNumber: version.VersionNumber,
			FileHash:      version.FileHash,
			FileSize:      version.FileSize,
			CreatedAt:     version.CreatedAt,
		}
	}

	return result, nil
}

// HealthCheck returns the health status of all storage nodes
func (s *Service) HealthCheck() map[string]types.NodeStatus {
	if nodeManager, ok := s.nodeManager.(*NodeManager); ok {
		return nodeManager.GetAllNodeStatuses()
	}
	return make(map[string]types.NodeStatus)
}

// RegisterNode registers a new storage node with the coordinator
func (s *Service) RegisterNode(node types.StorageNode) error {
	return s.nodeManager.RegisterNode(node)
}

// UnregisterNode removes a storage node from the coordinator
func (s *Service) UnregisterNode(nodeID string) error {
	return s.nodeManager.UnregisterNode(nodeID)
}

// GetAvailableNodes returns all healthy storage nodes
func (s *Service) GetAvailableNodes() []types.StorageNode {
	return s.nodeManager.GetAvailableNodes()
}

// GetNode retrieves a specific storage node by ID
func (s *Service) GetNode(nodeID string) (types.StorageNode, error) {
	return s.nodeManager.GetNode(nodeID)
}

// CheckNodeHealth performs a health check on a specific node
func (s *Service) CheckNodeHealth(nodeID string) types.NodeStatus {
	return s.nodeManager.CheckNodeHealth(nodeID)
}

// CleanupFileVersions cleans up old versions for a specific file
func (s *Service) CleanupFileVersions(filename string, keepCount int) error {
	// Get file metadata to get the file ID
	fileMetadata, err := s.fileRepo.GetFileByFilename(filename)
	if err != nil {
		return fmt.Errorf("file not found: %w", err)
	}

	// Perform cleanup
	return s.versionRepo.CleanupOldVersions(fileMetadata.ID, keepCount)
}

// CleanupAllFileVersions cleans up old versions for all files
func (s *Service) CleanupAllFileVersions(keepCount int) error {
	return s.versionRepo.CleanupOldVersionsForAllFiles(keepCount)
}

// Recovery and maintenance operations

// CheckReplicaConsistency performs a comprehensive consistency check on all files
func (s *Service) CheckReplicaConsistency() (*ConsistencyReport, error) {
	return s.recoveryService.CheckReplicaConsistency()
}

// ReplicateUnderReplicatedFiles automatically creates new replicas for under-replicated files
func (s *Service) ReplicateUnderReplicatedFiles(underReplicatedFiles []UnderReplicatedFile) ([]ReplicationResult, error) {
	return s.recoveryService.ReplicateUnderReplicatedFiles(underReplicatedFiles)
}

// CleanupOrphanedReplicas removes replica records for replicas on failed nodes
func (s *Service) CleanupOrphanedReplicas(orphanedReplicas []OrphanedReplica) error {
	return s.recoveryService.CleanupOrphanedReplicas(orphanedReplicas)
}

// CleanupCorruptedReplicas removes corrupted replica records and optionally recreates them
func (s *Service) CleanupCorruptedReplicas(corruptedReplicas []CorruptedReplica, recreate bool) error {
	return s.recoveryService.CleanupCorruptedReplicas(corruptedReplicas, recreate)
}

// TriggerManualReReplication manually triggers re-replication for specific files
func (s *Service) TriggerManualReReplication(filenames []string) ([]ReplicationResult, error) {
	return s.recoveryService.TriggerManualReReplication(filenames)
}

// SetTargetReplicas sets the target number of replicas for files
func (s *Service) SetTargetReplicas(count int) {
	s.recoveryService.SetTargetReplicas(count)
}

// GetTargetReplicas returns the current target replica count
func (s *Service) GetTargetReplicas() int {
	return s.recoveryService.GetTargetReplicas()
}

// Auto-recovery operations

// StartAutoRecovery starts the automatic recovery service
func (s *Service) StartAutoRecovery() {
	s.autoRecoveryService.Start()
}

// StopAutoRecovery stops the automatic recovery service
func (s *Service) StopAutoRecovery() {
	s.autoRecoveryService.Stop()
}

// SetAutoRecoveryInterval sets the interval for automatic recovery checks
func (s *Service) SetAutoRecoveryInterval(interval time.Duration) {
	s.autoRecoveryService.SetCheckInterval(interval)
}

// SetAutoReReplicate enables or disables automatic re-replication
func (s *Service) SetAutoReReplicate(enabled bool) {
	s.autoRecoveryService.SetAutoReReplicate(enabled)
}

// SetAutoCleanupOrphaned enables or disables automatic cleanup of orphaned replicas
func (s *Service) SetAutoCleanupOrphaned(enabled bool) {
	s.autoRecoveryService.SetAutoCleanupOrphaned(enabled)
}

// GetAutoRecoveryConfiguration returns the current auto-recovery configuration
func (s *Service) GetAutoRecoveryConfiguration() map[string]interface{} {
	return s.autoRecoveryService.GetConfiguration()
}

// TriggerImmediateRecovery triggers an immediate recovery cycle
func (s *Service) TriggerImmediateRecovery() {
	s.autoRecoveryService.TriggerImmediateRecovery()
}