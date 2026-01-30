package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
	"github.com/chati/architect/internal/views"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show system architecture view",
	Long: `Displays the current system architecture based on system.yaml and index.json.

By default shows the domain view.`,
	RunE: runStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Check for .architect directory
	architectDir := filepath.Join(cwd, ".architect")
	if _, err := os.Stat(architectDir); os.IsNotExist(err) {
		return fmt.Errorf(".architect/ directory not found. Run 'architect init' first")
	}

	// Load system.yaml (pass root path, not file path)
	sys, err := model.LoadSystem(cwd)
	if err != nil {
		return fmt.Errorf("failed to load system: %w", err)
	}

	// Load index.json (pass root path, not file path)
	idx, err := index.LoadIndex(cwd)
	if err != nil {
		return fmt.Errorf("failed to load index: %w\nHint: Run 'architect index' to generate the index", err)
	}

	// Render domain view
	domainView := views.NewDomainView(sys, idx)
	output := domainView.Render()

	fmt.Println(output)

	return nil
}
