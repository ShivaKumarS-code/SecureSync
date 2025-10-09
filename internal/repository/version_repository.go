package repository

import (
	"distributed-backup-recovery/internal/database"
	"distributed-backup-recovery/internal/models"
	"fmt"
)

// VersionRepository handles file version-related database operations
type VersionRepository struct {
	db *database.DB
}

// NewVersionRepository creates a new version repository
func NewVersionRepository(db *database.DB) *VersionRepository {
	return &VersionRepository{db: db}
}

// CreateNewVersion creates a new version for an existing file
func (r *VersionRepository) CreateNewVersion(fileID int, fileHash string, fileSize int64) (*models.FileVersion, error) {
	// Get the latest version number
	latestVersion, err := r.db.GetLatestVersionNumber(fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get latest version: %w", err)
	}

	// Create new version record
	versionRecord := database.VersionRecord{
		FileID:        fileID,
		VersionNumber: latestVersion + 1,
		FileHash:      fileHash,
		FileSize:      fileSize,
	}

	createdVersion, err := r.db.CreateVersion(versionRecord)
	if err != nil {
		return nil, fmt.Errorf("failed to create version: %w", err)
	}

	// Update the main file record with new hash and size
	fileRecord := database.FileRecord{
		ID:       fileID,
		FileHash: fileHash,
		FileSize: fileSize,
	}

	// Get existing file data first
	existingFile, err := r.db.GetFileByID(fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing file: %w", err)
	}

	// Update with new data
	fileRecord.Filename = existingFile.Filename
	fileRecord.OriginalName = existingFile.OriginalName
	
	err = r.db.UpdateFile(fileRecord)
	if err != nil {
		return nil, fmt.Errorf("failed to update file record: %w", err)
	}

	version := &models.FileVersion{
		ID:            createdVersion.ID,
		FileID:        createdVersion.FileID,
		VersionNumber: createdVersion.VersionNumber,
		FileHash:      createdVersion.FileHash,
		FileSize:      createdVersion.FileSize,
		CreatedAt:     createdVersion.CreatedAt,
	}

	return version, nil
}

// GetVersionsByFileID retrieves all versions for a file
func (r *VersionRepository) GetVersionsByFileID(fileID int) ([]models.FileVersion, error) {
	versionRecords, err := r.db.GetVersionsByFileID(fileID)
	if err != nil {
		return nil, err
	}

	versions := make([]models.FileVersion, len(versionRecords))
	for i, version := range versionRecords {
		versions[i] = models.FileVersion{
			ID:            version.ID,
			FileID:        version.FileID,
			VersionNumber: version.VersionNumber,
			FileHash:      version.FileHash,
			FileSize:      version.FileSize,
			CreatedAt:     version.CreatedAt,
		}
	}

	return versions, nil
}

// GetVersionsByFilename retrieves all versions for a file by filename
func (r *VersionRepository) GetVersionsByFilename(filename string) ([]models.VersionInfo, error) {
	// First get the file
	fileRecord, err := r.db.GetFileByFilename(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	// Get versions
	versionRecords, err := r.db.GetVersionsByFileID(fileRecord.ID)
	if err != nil {
		return nil, err
	}

	versions := make([]models.VersionInfo, len(versionRecords))
	for i, version := range versionRecords {
		versions[i] = models.VersionInfo{
			VersionNumber: version.VersionNumber,
			FileSize:      version.FileSize,
			FileHash:      version.FileHash,
			CreatedAt:     version.CreatedAt,
		}
	}

	return versions, nil
}

// GetSpecificVersion retrieves a specific version of a file
func (r *VersionRepository) GetSpecificVersion(fileID, versionNumber int) (*models.FileVersion, error) {
	versionRecord, err := r.db.GetVersionByNumber(fileID, versionNumber)
	if err != nil {
		return nil, err
	}

	version := &models.FileVersion{
		ID:            versionRecord.ID,
		FileID:        versionRecord.FileID,
		VersionNumber: versionRecord.VersionNumber,
		FileHash:      versionRecord.FileHash,
		FileSize:      versionRecord.FileSize,
		CreatedAt:     versionRecord.CreatedAt,
	}

	return version, nil
}

// GetSpecificVersionByFilename retrieves a specific version by filename and version number
func (r *VersionRepository) GetSpecificVersionByFilename(filename string, versionNumber int) (*models.FileVersion, error) {
	// First get the file
	fileRecord, err := r.db.GetFileByFilename(filename)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	return r.GetSpecificVersion(fileRecord.ID, versionNumber)
}

// GetLatestVersion retrieves the latest version of a file
func (r *VersionRepository) GetLatestVersion(fileID int) (*models.FileVersion, error) {
	latestVersionNumber, err := r.db.GetLatestVersionNumber(fileID)
	if err != nil {
		return nil, err
	}

	if latestVersionNumber == 0 {
		return nil, fmt.Errorf("no versions found for file")
	}

	return r.GetSpecificVersion(fileID, latestVersionNumber)
}

// CleanupOldVersions removes old versions based on retention policy
func (r *VersionRepository) CleanupOldVersions(fileID, keepCount int) error {
	if keepCount <= 0 {
		return fmt.Errorf("keep count must be positive")
	}

	return r.db.DeleteOldVersions(fileID, keepCount)
}

// CleanupOldVersionsForAllFiles applies version cleanup to all files
func (r *VersionRepository) CleanupOldVersionsForAllFiles(keepCount int) error {
	// Get all files
	files, err := r.db.ListFiles(1000, 0) // Get a large batch
	if err != nil {
		return fmt.Errorf("failed to list files: %w", err)
	}

	for _, file := range files {
		err := r.CleanupOldVersions(file.ID, keepCount)
		if err != nil {
			// Log error but continue with other files
			fmt.Printf("Warning: failed to cleanup versions for file %d: %v\n", file.ID, err)
		}
	}

	return nil
}