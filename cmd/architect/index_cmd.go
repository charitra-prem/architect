package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
	"github.com/spf13/cobra"
)

var indexCmd = &cobra.Command{
	Use:   "index",
	Short: "Generate index.json from system.yaml",
	Long: `Scans the filesystem and matches files to components defined in system.yaml.
Generates an index.json file with the mapping.`,
	RunE: runIndex,
}

func init() {
	rootCmd.AddCommand(indexCmd)
}

func runIndex(cmd *cobra.Command, args []string) error {
	startTime := time.Now()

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

	// Load system.yaml
	systemPath := filepath.Join(architectDir, "system.yaml")
	fmt.Printf("Loading %s...\n", systemPath)

	sys, err := model.LoadSystem(systemPath)
	if err != nil {
		return fmt.Errorf("failed to load system: %w", err)
	}

	fmt.Printf("✓ Loaded system '%s'\n", sys.Project.Name)
	fmt.Printf("  - %d domains\n", len(sys.Domains))

	// Count components
	totalComponents := 0
	for _, domain := range sys.Domains {
		totalComponents += len(domain.Components)
	}
	fmt.Printf("  - %d components\n", totalComponents)
	fmt.Printf("  - %d layers\n", len(sys.Layers))

	// Generate index
	fmt.Printf("\nScanning filesystem...\n")
	engine := index.NewEngine(sys, cwd)
	idx, err := engine.Generate()
	if err != nil {
		return fmt.Errorf("failed to generate index: %w", err)
	}

	// Save index
	indexPath := filepath.Join(architectDir, "index.json")
	if err := idx.Save(indexPath); err != nil {
		return fmt.Errorf("failed to save index: %w", err)
	}

	// Report stats
	duration := time.Since(startTime)
	fmt.Printf("\n✓ Generated index in %v\n", duration.Round(time.Millisecond))
	fmt.Printf("\nStatistics:\n")
	fmt.Printf("  Total files scanned:   %d\n", idx.Stats.TotalFiles)
	fmt.Printf("  Files mapped:          %d\n", idx.Stats.CoveredFiles)
	fmt.Printf("  Uncovered files:       %d\n", len(idx.Uncovered))
	fmt.Printf("  Coverage:              %.1f%%\n", idx.Stats.CoveragePercent)

	if len(idx.Uncovered) > 0 {
		fmt.Printf("\n⚠  %d files are not mapped to any component\n", len(idx.Uncovered))
		if len(idx.Uncovered) <= 10 {
			fmt.Printf("\nUncovered files:\n")
			for _, file := range idx.Uncovered {
				fmt.Printf("  - %s\n", file)
			}
		} else {
			fmt.Printf("\nShowing first 10 uncovered files:\n")
			for i := 0; i < 10; i++ {
				fmt.Printf("  - %s\n", idx.Uncovered[i])
			}
			fmt.Printf("  ... and %d more\n", len(idx.Uncovered)-10)
		}
	}

	fmt.Printf("\nSaved to %s\n", indexPath)
	return nil
}
