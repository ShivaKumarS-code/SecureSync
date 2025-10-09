-- Distributed Backup & Recovery System Database Schema

-- Files table: stores metadata about uploaded files
CREATE TABLE IF NOT EXISTS files (
    id SERIAL PRIMARY KEY,
    filename TEXT NOT NULL,
    original_name TEXT NOT NULL,
    file_hash TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- File replicas table: tracks where each file is stored
CREATE TABLE IF NOT EXISTS file_replicas (
    id SERIAL PRIMARY KEY,
    file_id INTEGER NOT NULL,
    node_id TEXT NOT NULL,
    storage_path TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE
);

-- File versions table: manages file versioning
CREATE TABLE IF NOT EXISTS file_versions (
    id SERIAL PRIMARY KEY,
    file_id INTEGER NOT NULL,
    version_number INTEGER NOT NULL,
    file_hash TEXT NOT NULL,
    file_size BIGINT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (file_id) REFERENCES files(id) ON DELETE CASCADE,
    UNIQUE(file_id, version_number)
);

-- Storage nodes table: tracks available storage nodes
CREATE TABLE IF NOT EXISTS storage_nodes (
    id TEXT PRIMARY KEY,
    address TEXT NOT NULL,
    port INTEGER NOT NULL,
    storage_type TEXT NOT NULL CHECK (storage_type IN ('filesystem', 'minio')),
    status TEXT DEFAULT 'active' CHECK (status IN ('active', 'inactive', 'failed')),
    last_heartbeat TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_files_filename ON files(filename);
CREATE INDEX IF NOT EXISTS idx_files_hash ON files(file_hash);
CREATE INDEX IF NOT EXISTS idx_file_replicas_file_id ON file_replicas(file_id);
CREATE INDEX IF NOT EXISTS idx_file_replicas_node_id ON file_replicas(node_id);
CREATE INDEX IF NOT EXISTS idx_file_versions_file_id ON file_versions(file_id);
CREATE INDEX IF NOT EXISTS idx_storage_nodes_status ON storage_nodes(status);
CREATE INDEX IF NOT EXISTS idx_storage_nodes_last_heartbeat ON storage_nodes(last_heartbeat);