package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"distributed-backup-recovery/internal/coordinator"
)

// handleRecoveryCommand handles recovery-related CLI commands
func handleRecoveryCommand(service *coordinator.Service, args []string) {
	if len(args) < 1 {
		printRecoveryUsage()
		return
	}

	command := args[0]
	switch command {
	case "check":
		handleConsistencyCheck(service)
	case "replicate":
		handleReplication(service, args[1:])
	case "cleanup-orphaned":
		handleCleanupOrphaned(service)
	case "cleanup-corrupted":
		handleCleanupCorrupted(service, args[1:])
	case "set-target":
		handleSetTargetReplicas(service, args[1:])
	case "get-target":
		handleGetTargetReplicas(service)
	case "auto-config":
		handleAutoRecoveryConfig(service, args[1:])
	case "auto-start":
		handleAutoRecoveryStart(service)
	case "auto-stop":
		handleAutoRecoveryStop(service)
	case "auto-trigger":
		handleAutoRecoveryTrigger(service)
	default:
		fmt.Printf("Unknown recovery command: %s\n", command)
		printRecoveryUsage()
	}
}

// printRecoveryUsage prints usage information for recovery commands
func printRecoveryUsage() {
	fmt.Println("Recovery Commands:")
	fmt.Println("  check                    - Perform consistency check on all files")
	fmt.Println("  replicate <file1> <file2> - Manually replicate specific files")
	fmt.Println("  cleanup-orphaned         - Clean up orphaned replicas")
	fmt.Println("  cleanup-corrupted [recreate] - Clean up corrupted replicas (optionally recreate)")
	fmt.Println("  set-target <count>       - Set target replica count")
	fmt.Println("  get-target               - Get current target replica count")
	fmt.Println("  auto-config [interval] [re-replicate] [cleanup] - Configure auto-recovery")
	fmt.Println("  auto-start               - Start automatic recovery")
	fmt.Println("  auto-stop                - Stop automatic recovery")
	fmt.Println("  auto-trigger             - Trigger immediate recovery cycle")
}

// handleConsistencyCheck performs a consistency check
func handleConsistencyCheck(service *coordinator.Service) {
	fmt.Println("Starting consistency check...")
	
	report, err := service.CheckReplicaConsistency()
	if err != nil {
		log.Fatalf("Error performing consistency check: %v", err)
	}

	// Print summary
	fmt.Printf("\nConsistency Check Results:\n")
	fmt.Printf("  Total Files: %d\n", report.TotalFiles)
	fmt.Printf("  Healthy Files: %d\n", report.HealthyFiles)
	fmt.Printf("  Under-replicated Files: %d\n", len(report.UnderReplicated))
	fmt.Printf("  Corrupted Replicas: %d\n", len(report.CorruptedReplicas))
	fmt.Printf("  Orphaned Replicas: %d\n", len(report.OrphanedReplicas))
	fmt.Printf("  Check Duration: %dms\n", report.CheckDurationMs)

	// Print details for issues
	if len(report.UnderReplicated) > 0 {
		fmt.Printf("\nUnder-replicated Files:\n")
		for _, file := range report.UnderReplicated {
			fmt.Printf("  - %s: %d/%d replicas (missing %d)\n", 
				file.Filename, file.ActualReplicas, file.ExpectedReplicas, file.MissingReplicas)
		}
	}

	if len(report.CorruptedReplicas) > 0 {
		fmt.Printf("\nCorrupted Replicas:\n")
		for _, replica := range report.CorruptedReplicas {
			fmt.Printf("  - %s on node %s: checksum mismatch\n", 
				replica.Filename, replica.NodeID)
		}
	}

	if len(report.OrphanedReplicas) > 0 {
		fmt.Printf("\nOrphaned Replicas:\n")
		for _, replica := range report.OrphanedReplicas {
			fmt.Printf("  - %s on failed node %s\n", 
				replica.Filename, replica.NodeID)
		}
	}

	// Save report to file
	reportJSON, _ := json.MarshalIndent(report, "", "  ")
	filename := fmt.Sprintf("consistency_report_%d.json", time.Now().Unix())
	err = os.WriteFile(filename, reportJSON, 0644)
	if err != nil {
		fmt.Printf("Warning: Could not save report to file: %v\n", err)
	} else {
		fmt.Printf("\nDetailed report saved to: %s\n", filename)
	}
}

// handleReplication handles manual replication of specific files
func handleReplication(service *coordinator.Service, args []string) {
	if len(args) == 0 {
		fmt.Println("Error: No filenames provided for replication")
		return
	}

	fmt.Printf("Starting manual replication for %d files...\n", len(args))
	
	results, err := service.TriggerManualReReplication(args)
	if err != nil {
		log.Fatalf("Error performing manual replication: %v", err)
	}

	// Print results
	successCount := 0
	for _, result := range results {
		if result.Success {
			successCount++
			fmt.Printf("✓ %s: Successfully created %d new replicas on nodes %v\n", 
				result.Filename, len(result.NewReplicas), result.NewReplicas)
		} else {
			fmt.Printf("✗ %s: Failed - %s\n", result.Filename, result.ErrorMessage)
		}
	}

	fmt.Printf("\nReplication Summary: %d/%d files successfully replicated\n", successCount, len(results))
}

// handleCleanupOrphaned handles cleanup of orphaned replicas
func handleCleanupOrphaned(service *coordinator.Service) {
	fmt.Println("Checking for orphaned replicas...")
	
	// First perform a consistency check to find orphaned replicas
	report, err := service.CheckReplicaConsistency()
	if err != nil {
		log.Fatalf("Error performing consistency check: %v", err)
	}

	if len(report.OrphanedReplicas) == 0 {
		fmt.Println("No orphaned replicas found.")
		return
	}

	fmt.Printf("Found %d orphaned replicas. Cleaning up...\n", len(report.OrphanedReplicas))
	
	err = service.CleanupOrphanedReplicas(report.OrphanedReplicas)
	if err != nil {
		log.Fatalf("Error cleaning up orphaned replicas: %v", err)
	}

	fmt.Printf("Successfully cleaned up %d orphaned replicas.\n", len(report.OrphanedReplicas))
}

// handleCleanupCorrupted handles cleanup of corrupted replicas
func handleCleanupCorrupted(service *coordinator.Service, args []string) {
	recreate := false
	if len(args) > 0 && strings.ToLower(args[0]) == "recreate" {
		recreate = true
	}

	fmt.Println("Checking for corrupted replicas...")
	
	// First perform a consistency check to find corrupted replicas
	report, err := service.CheckReplicaConsistency()
	if err != nil {
		log.Fatalf("Error performing consistency check: %v", err)
	}

	if len(report.CorruptedReplicas) == 0 {
		fmt.Println("No corrupted replicas found.")
		return
	}

	action := "Cleaning up"
	if recreate {
		action = "Cleaning up and recreating"
	}
	fmt.Printf("Found %d corrupted replicas. %s...\n", len(report.CorruptedReplicas), action)
	
	err = service.CleanupCorruptedReplicas(report.CorruptedReplicas, recreate)
	if err != nil {
		log.Fatalf("Error cleaning up corrupted replicas: %v", err)
	}

	if recreate {
		fmt.Printf("Successfully cleaned up and attempted to recreate %d corrupted replicas.\n", len(report.CorruptedReplicas))
	} else {
		fmt.Printf("Successfully cleaned up %d corrupted replicas.\n", len(report.CorruptedReplicas))
	}
}

// handleSetTargetReplicas sets the target replica count
func handleSetTargetReplicas(service *coordinator.Service, args []string) {
	if len(args) == 0 {
		fmt.Println("Error: Target replica count not provided")
		return
	}

	count, err := strconv.Atoi(args[0])
	if err != nil || count <= 0 {
		fmt.Println("Error: Invalid target replica count")
		return
	}

	service.SetTargetReplicas(count)
	fmt.Printf("Target replica count set to %d\n", count)
}

// handleGetTargetReplicas gets the current target replica count
func handleGetTargetReplicas(service *coordinator.Service) {
	count := service.GetTargetReplicas()
	fmt.Printf("Current target replica count: %d\n", count)
}

// handleAutoRecoveryConfig configures auto-recovery settings
func handleAutoRecoveryConfig(service *coordinator.Service, args []string) {
	if len(args) == 0 {
		// Show current configuration
		config := service.GetAutoRecoveryConfiguration()
		fmt.Println("Current Auto-Recovery Configuration:")
		for key, value := range config {
			fmt.Printf("  %s: %v\n", key, value)
		}
		return
	}

	// Set configuration
	if len(args) >= 1 {
		interval, err := time.ParseDuration(args[0])
		if err != nil {
			fmt.Printf("Error: Invalid interval format: %v\n", err)
			return
		}
		service.SetAutoRecoveryInterval(interval)
		fmt.Printf("Auto-recovery interval set to %v\n", interval)
	}

	if len(args) >= 2 {
		reReplicate, err := strconv.ParseBool(args[1])
		if err != nil {
			fmt.Printf("Error: Invalid re-replicate value: %v\n", err)
			return
		}
		service.SetAutoReReplicate(reReplicate)
		fmt.Printf("Auto re-replication set to %v\n", reReplicate)
	}

	if len(args) >= 3 {
		cleanup, err := strconv.ParseBool(args[2])
		if err != nil {
			fmt.Printf("Error: Invalid cleanup value: %v\n", err)
			return
		}
		service.SetAutoCleanupOrphaned(cleanup)
		fmt.Printf("Auto cleanup orphaned set to %v\n", cleanup)
	}
}

// handleAutoRecoveryStart starts automatic recovery
func handleAutoRecoveryStart(service *coordinator.Service) {
	service.StartAutoRecovery()
	fmt.Println("Automatic recovery started")
}

// handleAutoRecoveryStop stops automatic recovery
func handleAutoRecoveryStop(service *coordinator.Service) {
	service.StopAutoRecovery()
	fmt.Println("Automatic recovery stopped")
}

// handleAutoRecoveryTrigger triggers immediate recovery
func handleAutoRecoveryTrigger(service *coordinator.Service) {
	service.TriggerImmediateRecovery()
	fmt.Println("Immediate recovery cycle triggered")
}