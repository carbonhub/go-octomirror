package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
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
	// Global flags can be added here
}
