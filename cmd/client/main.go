package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"distributed-backup-recovery/pkg/client"
	"distributed-backup-recovery/internal/config"
)

func main() {
	var (
		command    = flag.String("cmd", "", "Command to execute: upload, download, list, versions")
		filename   = flag.String("file", "", "Filename for upload/download operations")
		filepath   = flag.String("path", "", "Local file path for upload/download")
		version    = flag.String("version", "", "Version number for version-specific download")
		configPath = flag.String("config", "", "Path to client configuration file")
	)
	flag.Parse()

	if *command == "" {
		fmt.Println("Usage: client -cmd <upload|download|list|versions> [options]")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Load client configuration
	cfg, err := config.LoadClientConfig(*configPath)
	if err != nil {
		log.Fatalf("Failed to load client configuration: %v", err)
	}

	// Create backup client
	backupClient := client.NewBackupClient(cfg)

	// Execute command
	switch *command {
	case "upload":
		if *filename == "" || *filepath == "" {
			log.Fatal("Upload requires both -file and -path parameters")
		}
		err = backupClient.Upload(*filename, *filepath)
	case "download":
		if *filename == "" || *filepath == "" {
			log.Fatal("Download requires both -file and -path parameters")
		}
		if *version != "" {
			err = backupClient.DownloadVersion(*filename, *version, *filepath)
		} else {
			err = backupClient.Download(*filename, *filepath)
		}
	case "list":
		files, listErr := backupClient.List()
		if listErr != nil {
			err = listErr
		} else {
			for _, file := range files {
				fmt.Printf("%s (size: %d, created: %s)\n", file.Filename, file.Size, file.CreatedAt)
			}
		}
	case "versions":
		if *filename == "" {
			log.Fatal("Versions command requires -file parameter")
		}
		versions, versionsErr := backupClient.GetVersions(*filename)
		if versionsErr != nil {
			err = versionsErr
		} else {
			for _, v := range versions {
				fmt.Printf("Version %d (size: %d, created: %s)\n", v.Version, v.Size, v.CreatedAt)
			}
		}
	default:
		log.Fatalf("Unknown command: %s", *command)
	}

	if err != nil {
		log.Fatalf("Command failed: %v", err)
	}
}