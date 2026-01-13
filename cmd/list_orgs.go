package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/carbonhub/go-octomirror/pkg/github"
	"github.com/spf13/cobra"
)

var listOrgsCmd = &cobra.Command{
	Use:   "list-orgs",
	Short: "List organizations from source or destination environment",
	Long:  `List all organizations that the GitHub App installation has access to in the specified environment (src or dest).`,
	Run:   runListOrgs,
}

var envFlag string

func init() {
	rootCmd.AddCommand(listOrgsCmd)
	listOrgsCmd.Flags().StringVarP(&envFlag, "env", "e", "", "Environment to list organizations from (src or dest)")
	listOrgsCmd.MarkFlagRequired("env")
}

func runListOrgs(cmd *cobra.Command, args []string) {
	var config github.AppConfig

	// Select configuration based on environment flag
	switch envFlag {
	case "src":
		config = github.AppConfig{
			APIBaseURL:     srcAPIURL,
			AppID:          srcAppID,
			InstallationID: srcInstallationID,
			PrivateKeyPath: srcPrivateKeyPath,
			EnterpriseName: srcEnterpriseName,
			LogLevel:       logLevel,
		}
	case "dest":
		config = github.AppConfig{
			APIBaseURL:     destAPIURL,
			AppID:          destAppID,
			InstallationID: destInstallationID,
			PrivateKeyPath: destPrivateKeyPath,
			EnterpriseName: destEnterpriseName,
			LogLevel:       logLevel,
		}
	default:
		fmt.Fprintf(os.Stderr, "Error: env must be either 'src' or 'dest'\n")
		os.Exit(1)
	}

	// Validate required configuration
	if config.AppID == "" || config.InstallationID == "" || config.PrivateKeyPath == "" {
		fmt.Fprintf(os.Stderr, "Error: missing required %s environment configuration\n", envFlag)
		fmt.Fprintf(os.Stderr, "Required: app-id, installation-id, and private-key-path\n")
		os.Exit(1)
	}

	// Create GitHub client
	client, err := github.NewClientForApp(config)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating GitHub client: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// List all organizations accessible by the installation
	orgs, err := client.ListAppInstallableOrganizations(ctx, config.EnterpriseName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing organizations: %v\n", err)
		os.Exit(1)
	}

	// Display results
	fmt.Printf("Organizations in %s environment\nEnterprise: %s\nAPI URL: %s\n\n", envFlag, config.EnterpriseName, config.APIBaseURL)
	if len(orgs) == 0 {
		fmt.Println("No organizations found")
		return
	}

	for _, org := range orgs {
		fmt.Printf("  - %s\n", org)
	}
	fmt.Printf("\nTotal: %d organization(s)\n", len(orgs))
}
