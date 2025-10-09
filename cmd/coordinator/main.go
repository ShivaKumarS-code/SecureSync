package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"distributed-backup-recovery/internal/coordinator"
	"distributed-backup-recovery/internal/config"
	"distributed-backup-recovery/internal/logging"
)

func main() {
	ctx := context.Background()
	
	// Setup structured logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	
	// Check for CLI commands
	if len(os.Args) > 1 && os.Args[1] == "recovery" {
		handleCLIRecoveryCommands()
		return
	}
	
	logging.CoordinatorLogger.Info(ctx, "Starting Distributed Backup & Recovery Coordinator", map[string]interface{}{
		"operation": "main_start",
	})

	// Load .env file if it exists
	config.LoadEnvFile(".env")

	// Load configuration
	cfg, err := config.LoadCoordinatorConfig()
	if err != nil {
		logging.CoordinatorLogger.Fatal(ctx, "Failed to load configuration", map[string]interface{}{
			"operation": "config_load",
			"error":     err,
		})
	}

	// Log configuration (without sensitive data)
	logging.CoordinatorLogger.Info(ctx, "Configuration loaded", map[string]interface{}{
		"operation":           "config_load",
		"address":             cfg.Address,
		"port":                cfg.Port,
		"database_driver":     cfg.DatabaseDriver,
		"replication_factor":  cfg.DefaultReplicationFactor,
		"health_check_interval": cfg.HealthCheckInterval.String(),
		"max_file_size":       cfg.MaxFileSize,
		"version_retention":   cfg.VersionRetentionDays,
		"log_level":           cfg.LogLevel,
	})

	// Create coordinator service
	coordinatorService, err := coordinator.NewService(cfg)
	if err != nil {
		logging.CoordinatorLogger.Fatal(ctx, "Failed to create coordinator service", map[string]interface{}{
			"operation": "service_create",
			"error":     err,
		})
	}

	// Start the service
	if err := coordinatorService.Start(); err != nil {
		logging.CoordinatorLogger.Fatal(ctx, "Failed to start coordinator service", map[string]interface{}{
			"operation": "service_start",
			"error":     err,
		})
	}

	logging.CoordinatorLogger.Info(ctx, "Coordinator service started successfully", map[string]interface{}{
		"operation":     "service_start",
		"api_endpoint":  fmt.Sprintf("http://%s:%d/api/v1", cfg.Address, cfg.Port),
		"health_endpoint": fmt.Sprintf("http://%s:%d/api/v1/health", cfg.Address, cfg.Port),
		"metrics_endpoint": fmt.Sprintf("http://%s:%d/api/v1/metrics", cfg.Address, cfg.Port),
	})

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Wait for shutdown signal
	sig := <-sigChan
	logging.CoordinatorLogger.Info(ctx, "Received shutdown signal", map[string]interface{}{
		"operation": "shutdown",
		"signal":    sig.String(),
	})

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
			logging.CoordinatorLogger.Error(ctx, "Error during shutdown", map[string]interface{}{
				"operation": "shutdown",
				"error":     err,
			})
			os.Exit(1)
		}
		logging.CoordinatorLogger.Info(ctx, "Coordinator service stopped successfully", map[string]interface{}{
			"operation": "shutdown",
		})
	case <-shutdownCtx.Done():
		logging.CoordinatorLogger.Error(ctx, "Shutdown timeout exceeded, forcing exit", map[string]interface{}{
			"operation": "shutdown",
		})
		os.Exit(1)
	}

	logging.CoordinatorLogger.Info(ctx, "Coordinator shutdown complete", map[string]interface{}{
		"operation": "shutdown",
	})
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