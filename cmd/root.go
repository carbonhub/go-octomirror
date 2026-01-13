package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// Configuration variables for source and destination GitHub environments
var (
	// Source GitHub environment
	srcAPIURL         string
	srcAppID          string
	srcInstallationID string
	srcPrivateKeyPath string
	srcEnterpriseName string

	// Destination GitHub environment
	destAPIURL         string
	destAppID          string
	destInstallationID string
	destPrivateKeyPath string
	destEnterpriseName string

	// Log level from environment variable
	logLevel string
)

var rootCmd = &cobra.Command{
	Use:   "go-octomirror",
	Short: "Mirror GHEC to GHES",
	Long:  `go-octomirror is a CLI application that mirrors the content from GitHub Enterprise Cloud (GHEC) to GitHub Enterprise Server (GHES).`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Source GitHub App flags
	rootCmd.PersistentFlags().StringVar(&srcAPIURL, "src-api-url", getEnv("SRC_API_URL", "https://api.github.com"), "Source GitHub API base URL (github.com, GHES, or GHEC-DR)")
	rootCmd.PersistentFlags().StringVar(&srcAppID, "src-app-id", os.Getenv("SRC_APP_ID"), "Source GitHub App ID")
	rootCmd.PersistentFlags().StringVar(&srcInstallationID, "src-installation-id", os.Getenv("SRC_INSTALLATION_ID"), "Source GitHub App Installation ID")
	rootCmd.PersistentFlags().StringVar(&srcPrivateKeyPath, "src-private-key-path", os.Getenv("SRC_PRIVATE_KEY_PATH"), "Path to source GitHub App private key file")
	rootCmd.PersistentFlags().StringVar(&srcEnterpriseName, "src-enterprise-name", os.Getenv("SRC_ENTERPRISE_NAME"), "Source GitHub Enterprise name")

	// Destination GitHub App flags
	rootCmd.PersistentFlags().StringVar(&destAPIURL, "dest-api-url", getEnv("DEST_API_URL", "https://api.github.com"), "Destination GitHub API base URL (github.com, GHES, or GHEC-DR)")
	rootCmd.PersistentFlags().StringVar(&destAppID, "dest-app-id", os.Getenv("DEST_APP_ID"), "Destination GitHub App ID")
	rootCmd.PersistentFlags().StringVar(&destInstallationID, "dest-installation-id", os.Getenv("DEST_INSTALLATION_ID"), "Destination GitHub App Installation ID")
	rootCmd.PersistentFlags().StringVar(&destPrivateKeyPath, "dest-private-key-path", os.Getenv("DEST_PRIVATE_KEY_PATH"), "Path to destination GitHub App private key file")
	rootCmd.PersistentFlags().StringVar(&destEnterpriseName, "dest-enterprise-name", os.Getenv("DEST_ENTERPRISE_NAME"), "Destination GitHub Enterprise name")

	// Read log level from environment variable
	logLevel = os.Getenv("LOG_LEVEL")
}

// getEnv retrieves an environment variable with a fallback default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetLogLevel returns the current log level setting from LOG_LEVEL environment variable
func GetLogLevel() string {
	return logLevel
}
