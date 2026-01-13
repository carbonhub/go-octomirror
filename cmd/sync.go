package cmd

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync"

	"github.com/carbonhub/go-octomirror/pkg/github"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync organizations from source to destination environment",
	Long:  `Retrieve organizations from source environment and process them in parallel threads.`,
	Run:   runSync,
}

var numOrgThreads int

func init() {
	rootCmd.AddCommand(syncCmd)

	// Get org thread count from environment variable with default of 5
	defaultOrgThreads := 5
	if threadsEnv := os.Getenv("SRC_ORG_THREAD"); threadsEnv != "" {
		if parsed, err := strconv.Atoi(threadsEnv); err == nil && parsed > 0 {
			defaultOrgThreads = parsed
		}
	}

	syncCmd.Flags().IntVarP(&numOrgThreads, "threads", "t", defaultOrgThreads, "Number of threads to process organizations in parallel")
}

func runSync(cmd *cobra.Command, args []string) {
	// Configure source environment
	srcConfig := github.AppConfig{
		APIBaseURL:     srcAPIURL,
		AppID:          srcAppID,
		InstallationID: srcInstallationID,
		PrivateKeyPath: srcPrivateKeyPath,
		EnterpriseName: srcEnterpriseName,
		LogLevel:       logLevel,
	}

	// Validate required configuration
	if srcConfig.AppID == "" || srcConfig.InstallationID == "" || srcConfig.PrivateKeyPath == "" {
		fmt.Fprintf(os.Stderr, "Error: missing required source environment configuration\n")
		fmt.Fprintf(os.Stderr, "Required: src-app-id, src-installation-id, and src-private-key-path\n")
		os.Exit(1)
	}

	// Create GitHub client for source
	client, err := github.NewClientForApp(srcConfig)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating GitHub client: %v\n", err)
		os.Exit(1)
	}

	ctx := context.Background()

	// Retrieve list of organizations from source environment
	fmt.Printf("Retrieving organizations from source environment...\n")
	fmt.Printf("Enterprise: %s\n", srcConfig.EnterpriseName)
	fmt.Printf("API URL: %s\n\n", srcConfig.APIBaseURL)

	orgs, err := client.ListEnterpriseOrganizations(ctx, srcConfig.EnterpriseName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error listing organizations: %v\n", err)
		os.Exit(1)
	}

	if len(orgs) == 0 {
		fmt.Println("No organizations found to sync")
		return
	}

	fmt.Printf("Found %d organization(s) to process\n", len(orgs))
	fmt.Printf("Processing with %d thread(s)...\n\n", numOrgThreads)

	// Process organizations in parallel
	processOrganizationsParallel(orgs, numOrgThreads)

	fmt.Printf("\nSync completed successfully!\n")
}

// processOrganizationsParallel processes organizations using a worker pool pattern
func processOrganizationsParallel(orgs []string, numThreads int) {
	// Create a channel to distribute organizations to workers
	orgChan := make(chan string, len(orgs))

	// Create a WaitGroup to wait for all workers to finish
	var wg sync.WaitGroup

	// Start worker goroutines
	for i := 0; i < numThreads; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for org := range orgChan {
				processOrganization(workerID, org)
			}
		}(i + 1)
	}

	// Send all organizations to the channel
	for _, org := range orgs {
		orgChan <- org
	}
	close(orgChan)

	// Wait for all workers to complete
	wg.Wait()
}

// processOrganization processes a single organization
func processOrganization(workerID int, orgName string) {
	// For now, just display the organization name
	fmt.Printf("[Worker %d] Processing organization: %s\n", workerID, orgName)
}
