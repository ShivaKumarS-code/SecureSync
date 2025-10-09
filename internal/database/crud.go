package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// FileRecord represents a file record in the database
type FileRecord struct {
	ID           int       `json:"id"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	FileHash     string    `json:"file_hash"`
	FileSize     int64     `json:"file_size"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ReplicaRecord represents a file replica record
type ReplicaRecord struct {
	ID          int       `json:"id"`
	FileID      int       `json:"file_id"`
	NodeID      string    `json:"node_id"`
	StoragePath string    `json:"storage_path"`
	CreatedAt   time.Time `json:"created_at"`
}

// VersionRecord represents a file version record
type VersionRecord struct {
	ID            int       `json:"id"`
	FileID        int       `json:"file_id"`
	VersionNumber int       `json:"version_number"`
	FileHash      string    `json:"file_hash"`
	FileSize      int64     `json:"file_size"`
	CreatedAt     time.Time `json:"created_at"`
}

// NodeRecord represents a storage node record
type NodeRecord struct {
	ID            string    `json:"id"`
	Address       string    `json:"address"`
	Port          int       `json:"port"`
	StorageType   string    `json:"storage_type"`
	Status        string    `json:"status"`
	LastHeartbeat time.Time `json:"last_heartbeat"`
}

// File CRUD Operations

// CreateFile inserts a new file record
func (db *DB) CreateFile(file FileRecord) (*FileRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO files (filename, original_name, file_hash, file_size)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at;
	`

	err := db.QueryRowContext(ctx, query, file.Filename, file.OriginalName, file.FileHash, file.FileSize).
		Scan(&file.ID, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create file record: %w", err)
	}

	return &file, nil
}

// GetFileByID retrieves a file by its ID
func (db *DB) GetFileByID(id int) (*FileRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var file FileRecord
	query := `
		SELECT id, filename, original_name, file_hash, file_size, created_at, updated_at
		FROM files WHERE id = $1;
	`

	err := db.QueryRowContext(ctx, query, id).Scan(
		&file.ID, &file.Filename, &file.OriginalName, &file.FileHash,
		&file.FileSize, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("file not found")
		}
		return nil, fmt.Errorf("failed to get file: %w", err)
	}

	return &file, nil
}

// GetFileByFilename retrieves a file by its filename
func (db *DB) GetFileByFilename(filename string) (*FileRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var file FileRecord
	query := `
		SELECT id, filename, original_name, file_hash, file_size, created_at, updated_at
		FROM files WHERE filename = $1;
	`

	err := db.QueryRowContext(ctx, query, filename).Scan(
		&file.ID, &file.Filename, &file.OriginalName, &file.FileHash,
		&file.FileSize, &file.CreatedAt, &file.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("file not found")
		}
		return nil, fmt.Errorf("failed to get file: %w", err)
	}

	return &file, nil
}

// ListFiles retrieves all files with pagination
func (db *DB) ListFiles(limit, offset int) ([]FileRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
		SELECT id, filename, original_name, file_hash, file_size, created_at, updated_at
		FROM files ORDER BY created_at DESC LIMIT $1 OFFSET $2;
	`

	rows, err := db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list files: %w", err)
	}
	defer rows.Close()

	var files []FileRecord
	for rows.Next() {
		var file FileRecord
		err := rows.Scan(&file.ID, &file.Filename, &file.OriginalName,
			&file.FileHash, &file.FileSize, &file.CreatedAt, &file.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan file row: %w", err)
		}
		files = append(files, file)
	}

	return files, nil
}

// UpdateFile updates a file record
func (db *DB) UpdateFile(file FileRecord) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		UPDATE files 
		SET filename = $2, original_name = $3, file_hash = $4, file_size = $5, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1;
	`

	result, err := db.ExecContext(ctx, query, file.ID, file.Filename, file.OriginalName, file.FileHash, file.FileSize)
	if err != nil {
		return fmt.Errorf("failed to update file: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("file not found")
	}

	return nil
}

// DeleteFile deletes a file record and its associated replicas and versions
func (db *DB) DeleteFile(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `DELETE FROM files WHERE id = $1;`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("file not found")
	}

	return nil
}

// Replica CRUD Operations

// CreateReplica inserts a new replica record
func (db *DB) CreateReplica(replica ReplicaRecord) (*ReplicaRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `INSERT INTO file_replicas (file_id, node_id, storage_path) VALUES ($1, $2, $3) RETURNING id, created_at`

	// Add debug logging
	fmt.Printf("CreateReplica: FileID=%d, NodeID=%s, StoragePath=%s\n", replica.FileID, replica.NodeID, replica.StoragePath)
	
	err := db.QueryRowContext(ctx, query, replica.FileID, replica.NodeID, replica.StoragePath).
		Scan(&replica.ID, &replica.CreatedAt)
	if err != nil {
		fmt.Printf("CreateReplica error: %v\n", err)
		return nil, fmt.Errorf("failed to create replica record: %w", err)
	}

	return &replica, nil
}

// GetReplicasByFileID retrieves all replicas for a file
func (db *DB) GetReplicasByFileID(fileID int) ([]ReplicaRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	query := `
		SELECT id, file_id, node_id, storage_path, created_at
		FROM file_replicas WHERE file_id = $1;
	`

	rows, err := db.QueryContext(ctx, query, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get replicas: %w", err)
	}
	defer rows.Close()

	var replicas []ReplicaRecord
	for rows.Next() {
		var replica ReplicaRecord
		err := rows.Scan(&replica.ID, &replica.FileID, &replica.NodeID,
			&replica.StoragePath, &replica.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan replica row: %w", err)
		}
		replicas = append(replicas, replica)
	}

	return replicas, nil
}

// GetReplicasByNodeID retrieves all replicas on a specific node
func (db *DB) GetReplicasByNodeID(nodeID string) ([]ReplicaRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		SELECT id, file_id, node_id, storage_path, created_at
		FROM file_replicas WHERE node_id = $1;
	`

	rows, err := db.QueryContext(ctx, query, nodeID)
	if err != nil {
		return nil, fmt.Errorf("failed to get replicas by node: %w", err)
	}
	defer rows.Close()

	var replicas []ReplicaRecord
	for rows.Next() {
		var replica ReplicaRecord
		err := rows.Scan(&replica.ID, &replica.FileID, &replica.NodeID,
			&replica.StoragePath, &replica.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan replica row: %w", err)
		}
		replicas = append(replicas, replica)
	}

	return replicas, nil
}

// DeleteReplica deletes a replica record
func (db *DB) DeleteReplica(id int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `DELETE FROM file_replicas WHERE id = $1;`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete replica: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("replica not found")
	}

	return nil
}

// DeleteReplicasByNodeID deletes all replicas on a specific node
func (db *DB) DeleteReplicasByNodeID(nodeID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `DELETE FROM file_replicas WHERE node_id = $1;`

	_, err := db.ExecContext(ctx, query, nodeID)
	if err != nil {
		return fmt.Errorf("failed to delete replicas by node: %w", err)
	}

	return nil
}

// Version CRUD Operations

// CreateVersion inserts a new version record
func (db *DB) CreateVersion(version VersionRecord) (*VersionRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO file_versions (file_id, version_number, file_hash, file_size)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at;
	`

	err := db.QueryRowContext(ctx, query, version.FileID, version.VersionNumber, version.FileHash, version.FileSize).
		Scan(&version.ID, &version.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create version record: %w", err)
	}

	return &version, nil
}

// GetVersionsByFileID retrieves all versions for a file
func (db *DB) GetVersionsByFileID(fileID int) ([]VersionRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	query := `
		SELECT id, file_id, version_number, file_hash, file_size, created_at
		FROM file_versions WHERE file_id = $1 ORDER BY version_number DESC;
	`

	rows, err := db.QueryContext(ctx, query, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to get versions: %w", err)
	}
	defer rows.Close()

	var versions []VersionRecord
	for rows.Next() {
		var version VersionRecord
		err := rows.Scan(&version.ID, &version.FileID, &version.VersionNumber,
			&version.FileHash, &version.FileSize, &version.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan version row: %w", err)
		}
		versions = append(versions, version)
	}

	return versions, nil
}

// GetLatestVersionNumber gets the latest version number for a file
func (db *DB) GetLatestVersionNumber(fileID int) (int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var versionNumber int
	query := `
		SELECT COALESCE(MAX(version_number), 0) 
		FROM file_versions WHERE file_id = $1;
	`

	err := db.QueryRowContext(ctx, query, fileID).Scan(&versionNumber)
	if err != nil {
		return 0, fmt.Errorf("failed to get latest version number: %w", err)
	}

	return versionNumber, nil
}

// GetVersionByNumber retrieves a specific version of a file
func (db *DB) GetVersionByNumber(fileID, versionNumber int) (*VersionRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var version VersionRecord
	query := `
		SELECT id, file_id, version_number, file_hash, file_size, created_at
		FROM file_versions WHERE file_id = $1 AND version_number = $2;
	`

	err := db.QueryRowContext(ctx, query, fileID, versionNumber).Scan(
		&version.ID, &version.FileID, &version.VersionNumber,
		&version.FileHash, &version.FileSize, &version.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("version not found")
		}
		return nil, fmt.Errorf("failed to get version: %w", err)
	}

	return &version, nil
}

// DeleteOldVersions deletes versions older than the specified count for a file
func (db *DB) DeleteOldVersions(fileID, keepCount int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		DELETE FROM file_versions 
		WHERE file_id = $1 AND version_number NOT IN (
			SELECT version_number FROM file_versions 
			WHERE file_id = $1 
			ORDER BY version_number DESC 
			LIMIT $2
		);
	`

	_, err := db.ExecContext(ctx, query, fileID, keepCount)
	if err != nil {
		return fmt.Errorf("failed to delete old versions: %w", err)
	}

	return nil
}

// Storage Node CRUD Operations

// CreateOrUpdateNode inserts or updates a storage node record
func (db *DB) CreateOrUpdateNode(node NodeRecord) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO storage_nodes (id, address, port, storage_type, status, last_heartbeat)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (id) DO UPDATE SET
			address = EXCLUDED.address,
			port = EXCLUDED.port,
			storage_type = EXCLUDED.storage_type,
			status = EXCLUDED.status,
			last_heartbeat = EXCLUDED.last_heartbeat;
	`

	_, err := db.ExecContext(ctx, query, node.ID, node.Address, node.Port,
		node.StorageType, node.Status, node.LastHeartbeat)
	if err != nil {
		return fmt.Errorf("failed to create or update node: %w", err)
	}

	return nil
}

// GetNodeByID retrieves a storage node by its ID
func (db *DB) GetNodeByID(id string) (*NodeRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var node NodeRecord
	query := `
		SELECT id, address, port, storage_type, status, last_heartbeat
		FROM storage_nodes WHERE id = $1;
	`

	err := db.QueryRowContext(ctx, query, id).Scan(
		&node.ID, &node.Address, &node.Port, &node.StorageType,
		&node.Status, &node.LastHeartbeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("node not found")
		}
		return nil, fmt.Errorf("failed to get node: %w", err)
	}

	return &node, nil
}

// ListActiveNodes retrieves all active storage nodes
func (db *DB) ListActiveNodes() ([]NodeRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	query := `
		SELECT id, address, port, storage_type, status, last_heartbeat
		FROM storage_nodes WHERE status = 'active' ORDER BY last_heartbeat DESC;
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list active nodes: %w", err)
	}
	defer rows.Close()

	var nodes []NodeRecord
	for rows.Next() {
		var node NodeRecord
		err := rows.Scan(&node.ID, &node.Address, &node.Port,
			&node.StorageType, &node.Status, &node.LastHeartbeat)
		if err != nil {
			return nil, fmt.Errorf("failed to scan node row: %w", err)
		}
		nodes = append(nodes, node)
	}

	return nodes, nil
}

// ListAllNodes retrieves all storage nodes regardless of status
func (db *DB) ListAllNodes() ([]NodeRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	query := `
		SELECT id, address, port, storage_type, status, last_heartbeat
		FROM storage_nodes ORDER BY last_heartbeat DESC;
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list all nodes: %w", err)
	}
	defer rows.Close()

	var nodes []NodeRecord
	for rows.Next() {
		var node NodeRecord
		err := rows.Scan(&node.ID, &node.Address, &node.Port,
			&node.StorageType, &node.Status, &node.LastHeartbeat)
		if err != nil {
			return nil, fmt.Errorf("failed to scan node row: %w", err)
		}
		nodes = append(nodes, node)
	}

	return nodes, nil
}

// UpdateNodeStatus updates the status of a storage node
func (db *DB) UpdateNodeStatus(nodeID, status string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		UPDATE storage_nodes 
		SET status = $2, last_heartbeat = CURRENT_TIMESTAMP
		WHERE id = $1;
	`

	result, err := db.ExecContext(ctx, query, nodeID, status)
	if err != nil {
		return fmt.Errorf("failed to update node status: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("node not found")
	}

	return nil
}

// UpdateNodeHeartbeat updates the last heartbeat timestamp for a node
func (db *DB) UpdateNodeHeartbeat(nodeID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		UPDATE storage_nodes 
		SET last_heartbeat = CURRENT_TIMESTAMP
		WHERE id = $1;
	`

	result, err := db.ExecContext(ctx, query, nodeID)
	if err != nil {
		return fmt.Errorf("failed to update node heartbeat: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("node not found")
	}

	return nil
}

// DeleteNode deletes a storage node record
func (db *DB) DeleteNode(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `DELETE FROM storage_nodes WHERE id = $1;`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete node: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("node not found")
	}

	return nil
}