package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"distributed-backup-recovery/internal/coordinator"
	"distributed-backup-recovery/internal/config"
)

func main() {
	// Setup structured logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	// Check for CLI commands
	if len(os.Args) > 1 && os.Args[1] == "recovery" {
		handleCLIRecoveryCommands()
		return
	}
	
	log.Println("Starting Distributed Backup & Recovery Coordinator...")

	// Load configuration
	cfg, err := config.LoadCoordinatorConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Log configuration (without sensitive data)
	log.Printf("Configuration loaded:")
	log.Printf("  - Address: %s:%d", cfg.Address, cfg.Port)
	log.Printf("  - Database Driver: %s", cfg.DatabaseDriver)
	log.Printf("  - Replication Factor: %d", cfg.DefaultReplicationFactor)
	log.Printf("  - Health Check Interval: %v", cfg.HealthCheckInterval)
	log.Printf("  - Max File Size: %d bytes", cfg.MaxFileSize)
	log.Printf("  - Version Retention: %d days", cfg.VersionRetentionDays)
	log.Printf("  - Log Level: %s", cfg.LogLevel)

	// Create coordinator service
	coordinatorService, err := coordinator.NewService(cfg)
	if err != nil {
		log.Fatalf("Failed to create coordinator service: %v", err)
	}

	// Start the service
	log.Println("Starting coordinator service...")
	if err := coordinatorService.Start(); err != nil {
		log.Fatalf("Failed to start coordinator service: %v", err)
	}

	log.Printf("Coordinator service started successfully!")
	log.Printf("REST API available at: http://%s:%d/api/v1", cfg.Address, cfg.Port)
	log.Printf("Health check endpoint: http://%s:%d/api/v1/health", cfg.Address, cfg.Port)

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Wait for shutdown signal
	sig := <-sigChan
	log.Printf("Received signal: %v", sig)
	log.Println("Initiating graceful shutdown...")

	// Create shutdown context with timeout
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Stop the service
	done := make(chan error, 1)
	go func() {
		done <- coordinatorService.Stop()
	}()

	// Wait for shutdown to complete or timeout
	select {
	case err := <-done:
		if err != nil {
			log.Printf("Error during shutdown: %v", err)
			os.Exit(1)
		}
		log.Println("Coordinator service stopped successfully")
	case <-shutdownCtx.Done():
		log.Println("Shutdown timeout exceeded, forcing exit")
		os.Exit(1)
	}

	log.Println("Goodbye!")
}

// handleCLIRecoveryCommands handles recovery commands from CLI
func handleCLIRecoveryCommands() {
	if len(os.Args) < 3 {
		printCLIUsage()
		return
	}

	// Load configuration for CLI commands
	cfg, err := config.LoadCoordinatorConfig()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Create coordinator service (but don't start the HTTP server)
	coordinatorService, err := coordinator.NewService(cfg)
	if err != nil {
		log.Fatalf("Failed to create coordinator service: %v", err)
	}

	// Handle the recovery command
	recoveryArgs := os.Args[2:]
	handleRecoveryCommand(coordinatorService, recoveryArgs)
}

// printCLIUsage prints CLI usage information
func printCLIUsage() {
	log.Println("Usage:")
	log.Println("  coordinator                    - Start the coordinator service")
	log.Println("  coordinator recovery <command> - Run recovery commands")
	log.Println("")
	printRecoveryUsage()
}