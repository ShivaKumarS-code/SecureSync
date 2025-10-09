package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"distributed-backup-recovery/internal/config"
	"distributed-backup-recovery/pkg/client"
)

const (
	version = "1.0.0"
	appName = "backup-client"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "upload":
		handleUpload(args)
	case "download":
		handleDownload(args)
	case "list":
		handleList(args)
	case "versions":
		handleVersions(args)
	case "status":
		handleStatus(args)
	case "config":
		handleConfig(args)
	case "help", "-h", "--help":
		printUsage()
	case "version", "-v", "--version":
		fmt.Printf("%s version %s\n", appName, version)
	default:
		fmt.Printf("Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`%s - Distributed Backup System Client

USAGE:
    %s <command> [options]

COMMANDS:
    upload <file> <local-path>     Upload a file to the backup system
    download <file> <local-path>   Download a file from the backup system
    list                          List all files in the backup system
    versions <file>               List all versions of a specific file
    status                        Show system status
    config                        Manage client configuration
    help                          Show this help message
    version                       Show version information

GLOBAL OPTIONS:
    --config <path>               Path to configuration file
    --coordinator <address>       Coordinator address (default: localhost:8080)
    --timeout <duration>          Request timeout (default: 30s)
    --retries <count>             Max retry attempts (default: 3)
    --verbose                     Enable verbose output
    --quiet                       Suppress non-error output

EXAMPLES:
    %s upload myfile.txt /path/to/local/file.txt
    %s download myfile.txt /path/to/save/file.txt
    %s list
    %s versions myfile.txt
    %s status
    %s config init

For more information about a specific command, use:
    %s <command> --help

`, appName, appName, appName, appName, appName, appName, appName, appName, appName)
}

func handleUpload(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: upload <filename> <local-path> [options]")
		fmt.Println("\nOptions:")
		fmt.Println("  --config <path>     Configuration file path")
		fmt.Println("  --verbose           Show detailed progress")
		fmt.Println("  --no-verify         Skip checksum verification")
		os.Exit(1)
	}

	filename := args[0]
	localPath := args[1]
	
	opts := parseGlobalOptions(args[2:])
	cfg := loadConfig(opts.configPath, opts)

	if opts.verbose {
		fmt.Printf("Uploading %s as %s...\n", localPath, filename)
	}

	client := client.NewBackupClient(cfg)
	
	// Show progress for large files
	if opts.verbose {
		if info, err := os.Stat(localPath); err == nil {
			fmt.Printf("File size: %s\n", formatBytes(info.Size()))
		}
		fmt.Print("Progress: ")
	}

	start := time.Now()
	err := client.Upload(filename, localPath)
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ Upload failed: %v\n", err)
		os.Exit(1)
	}

	if !opts.quiet {
		fmt.Printf("✅ Upload completed successfully in %v\n", duration.Round(time.Millisecond))
	}
}

func handleDownload(args []string) {
	if len(args) < 2 {
		fmt.Println("Usage: download <filename> <local-path> [options]")
		fmt.Println("\nOptions:")
		fmt.Println("  --version <num>     Download specific version")
		fmt.Println("  --config <path>     Configuration file path")
		fmt.Println("  --verbose           Show detailed progress")
		fmt.Println("  --no-verify         Skip checksum verification")
		os.Exit(1)
	}

	filename := args[0]
	localPath := args[1]
	
	opts := parseGlobalOptions(args[2:])
	cfg := loadConfig(opts.configPath, opts)

	if opts.verbose {
		if opts.version != "" {
			fmt.Printf("Downloading %s (version %s) to %s...\n", filename, opts.version, localPath)
		} else {
			fmt.Printf("Downloading %s to %s...\n", filename, localPath)
		}
	}

	client := client.NewBackupClient(cfg)
	
	start := time.Now()
	var err error
	
	if opts.version != "" {
		err = client.DownloadVersion(filename, opts.version, localPath)
	} else {
		err = client.Download(filename, localPath)
	}
	
	duration := time.Since(start)

	if err != nil {
		fmt.Printf("❌ Download failed: %v\n", err)
		os.Exit(1)
	}

	if !opts.quiet {
		if info, statErr := os.Stat(localPath); statErr == nil {
			fmt.Printf("✅ Download completed successfully in %v (%s)\n", 
				duration.Round(time.Millisecond), formatBytes(info.Size()))
		} else {
			fmt.Printf("✅ Download completed successfully in %v\n", duration.Round(time.Millisecond))
		}
	}
}

func handleList(args []string) {
	opts := parseGlobalOptions(args)
	cfg := loadConfig(opts.configPath, opts)

	if opts.verbose {
		fmt.Println("Fetching file list...")
	}

	client := client.NewBackupClient(cfg)
	files, err := client.List()
	if err != nil {
		fmt.Printf("❌ Failed to list files: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		if !opts.quiet {
			fmt.Println("No files found in backup system")
		}
		return
	}

	if !opts.quiet {
		fmt.Printf("\n📁 Found %d file(s):\n\n", len(files))
		
		// Print table header
		fmt.Printf("%-30s %-12s %-8s %-8s %-20s\n", "FILENAME", "SIZE", "VERSIONS", "REPLICAS", "CREATED")
		fmt.Println(strings.Repeat("-", 80))
		
		for _, file := range files {
			fmt.Printf("%-30s %-12s %-8d %-8d %-20s\n",
				truncateString(file.Filename, 30),
				formatBytes(file.Size),
				file.Versions,
				file.Replicas,
				file.CreatedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Println()
	}
}

func handleVersions(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: versions <filename> [options]")
		fmt.Println("\nOptions:")
		fmt.Println("  --config <path>     Configuration file path")
		fmt.Println("  --verbose           Show detailed information")
		os.Exit(1)
	}

	filename := args[0]
	opts := parseGlobalOptions(args[1:])
	cfg := loadConfig(opts.configPath, opts)

	if opts.verbose {
		fmt.Printf("Fetching versions for %s...\n", filename)
	}

	client := client.NewBackupClient(cfg)
	versions, err := client.GetVersions(filename)
	if err != nil {
		fmt.Printf("❌ Failed to get versions: %v\n", err)
		os.Exit(1)
	}

	if len(versions) == 0 {
		if !opts.quiet {
			fmt.Printf("No versions found for file: %s\n", filename)
		}
		return
	}

	if !opts.quiet {
		fmt.Printf("\n📋 Found %d version(s) for %s:\n\n", len(versions), filename)
		
		// Print table header
		fmt.Printf("%-8s %-12s %-32s %-20s\n", "VERSION", "SIZE", "HASH", "CREATED")
		fmt.Println(strings.Repeat("-", 75))
		
		for _, v := range versions {
			fmt.Printf("%-8d %-12s %-32s %-20s\n",
				v.Version,
				formatBytes(v.Size),
				truncateString(v.Hash, 32),
				v.CreatedAt.Format("2006-01-02 15:04:05"))
		}
		fmt.Println()
	}
}

func handleStatus(args []string) {
	opts := parseGlobalOptions(args)
	cfg := loadConfig(opts.configPath, opts)

	if opts.verbose {
		fmt.Println("Fetching system status...")
	}

	client := client.NewBackupClient(cfg)
	status, err := client.GetSystemStatus()
	if err != nil {
		fmt.Printf("❌ Failed to get system status: %v\n", err)
		os.Exit(1)
	}

	if !opts.quiet {
		fmt.Println("\n🖥️  System Status:")
		fmt.Println(strings.Repeat("-", 40))
		fmt.Printf("Health:           %s\n", getHealthEmoji(status.SystemHealth))
		fmt.Printf("Total Nodes:      %d\n", status.TotalNodes)
		fmt.Printf("Healthy Nodes:    %d\n", status.HealthyNodes)
		fmt.Printf("Total Files:      %d\n", status.TotalFiles)
		fmt.Printf("Total Size:       %s\n", formatBytes(status.TotalSize))
		fmt.Printf("Replication:      %dx\n", status.ReplicationFactor)
		fmt.Println()
	}
}

func handleConfig(args []string) {
	if len(args) < 1 {
		fmt.Println("Usage: config <subcommand> [options]")
		fmt.Println("\nSubcommands:")
		fmt.Println("  init                Create default configuration file")
		fmt.Println("  show                Show current configuration")
		fmt.Println("  set <key> <value>   Set configuration value")
		os.Exit(1)
	}

	subcommand := args[0]
	opts := parseGlobalOptions(args[1:])

	switch subcommand {
	case "init":
		initConfig(opts)
	case "show":
		showConfig(opts)
	case "set":
		if len(args) < 3 {
			fmt.Println("Usage: config set <key> <value>")
			os.Exit(1)
		}
		setConfig(args[1], args[2], opts)
	default:
		fmt.Printf("Unknown config subcommand: %s\n", subcommand)
		os.Exit(1)
	}
}

type globalOptions struct {
	configPath   string
	coordinator  string
	timeout      string
	retries      string
	version      string
	verbose      bool
	quiet        bool
}

func parseGlobalOptions(args []string) globalOptions {
	opts := globalOptions{}
	
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--config":
			if i+1 < len(args) {
				opts.configPath = args[i+1]
				i++
			}
		case "--coordinator":
			if i+1 < len(args) {
				opts.coordinator = args[i+1]
				i++
			}
		case "--timeout":
			if i+1 < len(args) {
				opts.timeout = args[i+1]
				i++
			}
		case "--retries":
			if i+1 < len(args) {
				opts.retries = args[i+1]
				i++
			}
		case "--version":
			if i+1 < len(args) {
				opts.version = args[i+1]
				i++
			}
		case "--verbose":
			opts.verbose = true
		case "--quiet":
			opts.quiet = true
		}
	}
	
	return opts
}

func loadConfig(configPath string, opts globalOptions) *config.ClientConfig {
	cfg, err := config.LoadClientConfig(configPath)
	if err != nil {
		fmt.Printf("❌ Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	// Override with command line options
	if opts.coordinator != "" {
		parts := strings.Split(opts.coordinator, ":")
		cfg.CoordinatorAddress = parts[0]
		if len(parts) > 1 {
			fmt.Sscanf(parts[1], "%d", &cfg.CoordinatorPort)
		}
	}

	if opts.timeout != "" {
		if duration, err := time.ParseDuration(opts.timeout); err == nil {
			cfg.RequestTimeout = duration
		}
	}

	if opts.retries != "" {
		fmt.Sscanf(opts.retries, "%d", &cfg.MaxRetries)
	}

	return cfg
}

func initConfig(opts globalOptions) {
	configPath := opts.configPath
	if configPath == "" {
		homeDir, _ := os.UserHomeDir()
		configPath = filepath.Join(homeDir, ".backup-client.json")
	}

	cfg, _ := config.LoadClientConfig("")
	
	if err := cfg.SaveConfig(configPath); err != nil {
		fmt.Printf("❌ Failed to create configuration file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Configuration file created at: %s\n", configPath)
	fmt.Println("\nYou can now edit this file or use environment variables to configure the client.")
}

func showConfig(opts globalOptions) {
	cfg := loadConfig(opts.configPath, opts)
	
	fmt.Println("\n⚙️  Current Configuration:")
	fmt.Println(strings.Repeat("-", 40))
	fmt.Printf("Coordinator:      %s:%d\n", cfg.CoordinatorAddress, cfg.CoordinatorPort)
	fmt.Printf("HTTPS:            %t\n", cfg.UseHTTPS)
	fmt.Printf("Timeout:          %v\n", cfg.RequestTimeout)
	fmt.Printf("Max Retries:      %d\n", cfg.MaxRetries)
	fmt.Printf("Retry Delay:      %v\n", cfg.RetryDelay)
	fmt.Printf("Chunk Size:       %s\n", formatBytes(int64(cfg.ChunkSize)))
	fmt.Printf("Verify Uploads:   %t\n", cfg.VerifyUploads)
	fmt.Printf("Verify Downloads: %t\n", cfg.VerifyDownloads)
	fmt.Printf("Default Replication: %d\n", cfg.DefaultReplication)
	fmt.Printf("Log Level:        %s\n", cfg.LogLevel)
	fmt.Println()
}

func setConfig(key, value string, opts globalOptions) {
	fmt.Printf("Setting %s = %s (not implemented yet)\n", key, value)
	// This would require extending the config package to support individual key updates
}

// Utility functions
func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

func getHealthEmoji(health string) string {
	switch strings.ToLower(health) {
	case "healthy":
		return "🟢 Healthy"
	case "degraded":
		return "🟡 Degraded"
	case "critical":
		return "🔴 Critical"
	default:
		return "❓ Unknown"
	}
}