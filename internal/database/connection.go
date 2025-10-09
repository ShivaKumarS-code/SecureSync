package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq"
)

// Config holds database configuration
type Config struct {
	Host             string
	Port             int
	User             string
	Password         string
	DBName           string
	SSLMode          string
	ConnectionString string // Direct connection string (takes precedence if provided)
}

// DB wraps the sql.DB with additional functionality
type DB struct {
	*sql.DB
	config Config
}

// NewConnection creates a new database connection with connection pooling
func NewConnection(config Config) (*DB, error) {
	var connStr string
	
	// Use connection string if provided, otherwise build from individual fields
	if config.ConnectionString != "" {
		connStr = config.ConnectionString
	} else {
		connStr = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			config.Host, config.Port, config.User, config.Password, config.DBName, config.SSLMode)
	}
	
	// Add connection parameters to help with prepared statement issues
	if strings.Contains(connStr, "?") {
		connStr += "&binary_parameters=yes"
	} else {
		connStr += "?binary_parameters=yes"
	}

	// Open database connection
	sqlDB, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool with optimized settings for prepared statement stability
	sqlDB.SetMaxOpenConns(3)                  // Limited connections to reduce conflicts while allowing concurrency
	sqlDB.SetMaxIdleConns(1)                  // Keep minimal idle connections
	sqlDB.SetConnMaxLifetime(1 * time.Minute) // Short connection lifetime to reset prepared statements

	// Test the connection
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{
		DB:     sqlDB,
		config: config,
	}, nil
}

// Close closes the database connection
func (db *DB) Close() error {
	return db.DB.Close()
}

// HealthCheck performs a health check on the database connection
func (db *DB) HealthCheck() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	
	return db.PingContext(ctx)
}