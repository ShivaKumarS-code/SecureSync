package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"distributed-backup-recovery/internal/config"
	"distributed-backup-recovery/internal/storage"
)

func main() {
	// Setup structured logging
	setupLogging()

	log.Println("Starting Distributed Backup Storage Node...")

	// Load configuration
	cfg, err := config.LoadStorageNodeConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Log configuration details
	log.Printf("Configuration loaded:")
	log.Printf("  Node ID: %s", cfg.NodeID)
	log.Printf("  Address: %s:%d", cfg.Address, cfg.Port)
	log.Printf("  Storage Type: %s", cfg.StorageType)
	log.Printf("  Storage Path: %s", cfg.StoragePath)
	log.Printf("  Max Storage: %d bytes (%.2f GB)", cfg.MaxStorage, float64(cfg.MaxStorage)/(1024*1024*1024))

	// Create storage node service
	storageService, err := storage.NewNodeService(cfg)
	if err != nil {
		log.Fatalf("Failed to create storage node service: %v", err)
	}

	// Start the service
	log.Println("Starting storage node service...")
	if err := storageService.Start(); err != nil {
		log.Fatalf("Failed to start storage node service: %v", err)
	}

	log.Printf("✓ Storage node successfully started on %s:%d", cfg.Address, cfg.Port)
	log.Printf("✓ Storage backend: %s", cfg.StorageType)
	log.Printf("✓ Ready to accept connections")

	// Setup graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Block until we receive a signal
	sig := <-sigChan
	log.Printf("Received signal: %v", sig)
	log.Println("Initiating graceful shutdown...")

	// Cancel context to signal shutdown
	cancel()

	// Create a timeout context for shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Shutdown the service
	shutdownComplete := make(chan error, 1)
	go func() {
		shutdownComplete <- storageService.Stop()
	}()

	// Wait for shutdown to complete or timeout
	select {
	case err := <-shutdownComplete:
		if err != nil {
			log.Printf("Error during shutdown: %v", err)
		} else {
			log.Println("✓ Storage node service stopped successfully")
		}
	case <-shutdownCtx.Done():
		log.Println("⚠ Shutdown timeout reached, forcing exit")
	}

	log.Println("Storage node shutdown complete")
}

// setupLogging configures structured logging for the storage node
func setupLogging() {
	// Set log format with timestamp and caller info
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	// Set log prefix
	log.SetPrefix("[STORAGE-NODE] ")

	// Log to stdout by default, can be overridden by LOG_FILE env var
	if logFile := os.Getenv("LOG_FILE"); logFile != "" {
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Printf("Failed to open log file %s: %v", logFile, err)
			log.Println("Continuing with stdout logging")
		} else {
			log.SetOutput(file)
			log.Printf("Logging to file: %s", logFile)
		}
	}
}