package database

import (
	"context"
	"embed"
	"fmt"
	"time"
)

//go:embed schema.sql
var schemaFS embed.FS

// RunMigrations executes the database schema migrations
func (db *DB) RunMigrations() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Read the schema file
	schemaSQL, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema file: %w", err)
	}

	// Execute the schema
	if _, err := db.ExecContext(ctx, string(schemaSQL)); err != nil {
		return fmt.Errorf("failed to execute schema migrations: %w", err)
	}

	return nil
}

// CreateMigrationTable creates a table to track migrations (for future use)
func (db *DB) CreateMigrationTable() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	query := `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		);
	`

	if _, err := db.ExecContext(ctx, query); err != nil {
		return fmt.Errorf("failed to create migration table: %w", err)
	}

	return nil
}

// RecordMigration records that a migration has been applied
func (db *DB) RecordMigration(version string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
		INSERT INTO schema_migrations (version) 
		VALUES ($1) 
		ON CONFLICT (version) DO NOTHING;
	`

	if _, err := db.ExecContext(ctx, query, version); err != nil {
		return fmt.Errorf("failed to record migration: %w", err)
	}

	return nil
}

// IsMigrationApplied checks if a migration has been applied
func (db *DB) IsMigrationApplied(version string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var count int
	query := `SELECT COUNT(*) FROM schema_migrations WHERE version = $1;`
	
	err := db.QueryRowContext(ctx, query, version).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to check migration status: %w", err)
	}

	return count > 0, nil
}