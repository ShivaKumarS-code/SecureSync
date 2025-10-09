package repository

import (
	"distributed-backup-recovery/internal/database"
	"distributed-backup-recovery/internal/models"
	"fmt"
	"log"
)

// FileRepository handles file-related database operations
type FileRepository struct {
	db *database.DB
}

// NewFileRepository creates a new file repository
func NewFileRepository(db *database.DB) *FileRepository {
	return &FileRepository{db: db}
}

// CreateFile creates a new file record with its first version
func (r *FileRepository) CreateFile(filename, originalName, fileHash string, fileSize int64) (*models.FileMetadata, error) {
	// Create file record
	fileRecord := database.FileRecord{
		Filename:     filename,
		OriginalName: originalName,
		FileHash:     fileHash,
		FileSize:     fileSize,
	}

	createdFile, err := r.db.CreateFile(fileRecord)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}

	// Create initial version (version 1)
	versionRecord := database.VersionRecord{
		FileID:        createdFile.ID,
		VersionNumber: 1,
		FileHash:      fileHash,
		FileSize:      fileSize,
	}

	_, err = r.db.CreateVersion(versionRecord)
	if err != nil {
		// If version creation fails, we should clean up the file record
		r.db.DeleteFile(createdFile.ID)
		return nil, fmt.Errorf("failed to create initial version: %w", err)
	}

	// Convert to model
	fileMetadata := &models.FileMetadata{
		ID:           createdFile.ID,
		Filename:     createdFile.Filename,
		OriginalName: createdFile.OriginalName,
		FileHash:     createdFile.FileHash,
		FileSize:     createdFile.FileSize,
		CreatedAt:    createdFile.CreatedAt,
		UpdatedAt:    createdFile.UpdatedAt,
		Replicas:     []models.Replica{},
		Versions:     []models.FileVersion{},
	}

	return fileMetadata, nil
}

// GetFileByFilename retrieves a file by filename with its replicas
func (r *FileRepository) GetFileByFilename(filename string) (*models.FileMetadata, error) {
	fileRecord, err := r.db.GetFileByFilename(filename)
	if err != nil {
		return nil, err
	}

	// Get replicas
	replicaRecords, err := r.db.GetReplicasByFileID(fileRecord.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get replicas: %w", err)
	}

	// Convert to models
	replicas := make([]models.Replica, len(replicaRecords))
	for i, replica := range replicaRecords {
		replicas[i] = models.Replica{
			ID:          replica.ID,
			FileID:      replica.FileID,
			NodeID:      replica.NodeID,
			StoragePath: replica.StoragePath,
			CreatedAt:   replica.CreatedAt,
		}
	}

	fileMetadata := &models.FileMetadata{
		ID:           fileRecord.ID,
		Filename:     fileRecord.Filename,
		OriginalName: fileRecord.OriginalName,
		FileHash:     fileRecord.FileHash,
		FileSize:     fileRecord.FileSize,
		CreatedAt:    fileRecord.CreatedAt,
		UpdatedAt:    fileRecord.UpdatedAt,
		Replicas:     replicas,
	}

	return fileMetadata, nil
}

// GetFileByID retrieves a file by ID with its replicas
func (r *FileRepository) GetFileByID(id int) (*models.FileMetadata, error) {
	fileRecord, err := r.db.GetFileByID(id)
	if err != nil {
		return nil, err
	}

	// Get replicas
	replicaRecords, err := r.db.GetReplicasByFileID(fileRecord.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get replicas: %w", err)
	}

	// Convert to models
	replicas := make([]models.Replica, len(replicaRecords))
	for i, replica := range replicaRecords {
		replicas[i] = models.Replica{
			ID:          replica.ID,
			FileID:      replica.FileID,
			NodeID:      replica.NodeID,
			StoragePath: replica.StoragePath,
			CreatedAt:   replica.CreatedAt,
		}
	}

	fileMetadata := &models.FileMetadata{
		ID:           fileRecord.ID,
		Filename:     fileRecord.Filename,
		OriginalName: fileRecord.OriginalName,
		FileHash:     fileRecord.FileHash,
		FileSize:     fileRecord.FileSize,
		CreatedAt:    fileRecord.CreatedAt,
		UpdatedAt:    fileRecord.UpdatedAt,
		Replicas:     replicas,
	}

	return fileMetadata, nil
}

// ListFiles retrieves all files with basic information
func (r *FileRepository) ListFiles(limit, offset int) ([]models.FileInfo, error) {
	fileRecords, err := r.db.ListFiles(limit, offset)
	if err != nil {
		return nil, err
	}

	fileInfos := make([]models.FileInfo, len(fileRecords))
	for i, file := range fileRecords {
		// Get replica count with error handling
		replicaCount := 0
		replicas, err := r.db.GetReplicasByFileID(file.ID)
		if err != nil {
			// Log error but don't fail the entire listing
			log.Printf("Warning: failed to get replica count for file %d: %v", file.ID, err)
		} else {
			replicaCount = len(replicas)
		}

		// Get version count with error handling
		versionCount := 0
		versions, err := r.db.GetVersionsByFileID(file.ID)
		if err != nil {
			// Log error but don't fail the entire listing
			log.Printf("Warning: failed to get version count for file %d: %v", file.ID, err)
		} else {
			versionCount = len(versions)
		}

		fileInfos[i] = models.FileInfo{
			Filename:     file.Filename,
			OriginalName: file.OriginalName,
			FileSize:     file.FileSize,
			CreatedAt:    file.CreatedAt,
			ReplicaCount: replicaCount,
			VersionCount: versionCount,
		}
	}

	return fileInfos, nil
}

// AddReplica adds a replica for a file
func (r *FileRepository) AddReplica(fileID int, nodeID, storagePath string) (*models.Replica, error) {
	replicaRecord := database.ReplicaRecord{
		FileID:      fileID,
		NodeID:      nodeID,
		StoragePath: storagePath,
	}

	createdReplica, err := r.db.CreateReplica(replicaRecord)
	if err != nil {
		return nil, err
	}

	replica := &models.Replica{
		ID:          createdReplica.ID,
		FileID:      createdReplica.FileID,
		NodeID:      createdReplica.NodeID,
		StoragePath: createdReplica.StoragePath,
		CreatedAt:   createdReplica.CreatedAt,
	}

	return replica, nil
}

// RemoveReplica removes a replica
func (r *FileRepository) RemoveReplica(replicaID int) error {
	return r.db.DeleteReplica(replicaID)
}

// GetReplicasByNodeID gets all replicas on a specific node
func (r *FileRepository) GetReplicasByNodeID(nodeID string) ([]models.Replica, error) {
	replicaRecords, err := r.db.GetReplicasByNodeID(nodeID)
	if err != nil {
		return nil, err
	}

	replicas := make([]models.Replica, len(replicaRecords))
	for i, replica := range replicaRecords {
		replicas[i] = models.Replica{
			ID:          replica.ID,
			FileID:      replica.FileID,
			NodeID:      replica.NodeID,
			StoragePath: replica.StoragePath,
			CreatedAt:   replica.CreatedAt,
		}
	}

	return replicas, nil
}

// DeleteFile deletes a file and all its replicas and versions
func (r *FileRepository) DeleteFile(id int) error {
	return r.db.DeleteFile(id)
}