package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
	"github.com/spf13/cobra"
)

var diffCmd = &cobra.Command{
	Use:   "diff [base] [head]",
	Short: "Show semantic diff between two git references",
	Long: `Shows changes grouped by domain and component, not just files.
This is the core feature - seeing WHAT changed in your system architecture.

Examples:
  architect diff              # Compare main...HEAD
  architect diff main HEAD    # Compare main to HEAD
  architect diff abc123       # Compare abc123...HEAD`,
	RunE: runDiff,
}

var (
	diffBase string
	diffHead string
)

func init() {
	rootCmd.AddCommand(diffCmd)
	diffCmd.Flags().StringVarP(&diffBase, "base", "b", "main", "Base reference (branch, commit, tag)")
	diffCmd.Flags().StringVarP(&diffHead, "head", "H", "HEAD", "Head reference (branch, commit, tag)")
}

func runDiff(cmd *cobra.Command, args []string) error {
	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Parse args
	if len(args) >= 1 {
		diffBase = args[0]
	}
	if len(args) >= 2 {
		diffHead = args[1]
	}

	// Check for .architect directory
	architectDir := filepath.Join(cwd, ".architect")
	if _, err := os.Stat(architectDir); os.IsNotExist(err) {
		return fmt.Errorf(".architect/ directory not found. Run 'architect init' first")
	}

	// Load system.yaml
	systemPath := filepath.Join(architectDir, "system.yaml")
	sys, err := model.LoadSystem(systemPath)
	if err != nil {
		return fmt.Errorf("failed to load system: %w", err)
	}

	// Load index.json
	indexPath := filepath.Join(architectDir, "index.json")
	idx, err := index.LoadIndex(indexPath)
	if err != nil {
		return fmt.Errorf("failed to load index: %w\nHint: Run 'architect index' to generate the index", err)
	}

	// Get diff
	diff, err := git.GetDiff(cwd, diffBase, diffHead, idx)
	if err != nil {
		return fmt.Errorf("failed to get diff: %w", err)
	}

	// Render
	renderDiff(sys, idx, diff)

	return nil
}

func renderDiff(sys *model.System, idx *index.Index, diff *git.DiffResult) {
	fmt.Printf("\n%s - Semantic Diff\n\n", sys.Project.Name)
	fmt.Printf("Compare: %s → %s\n\n", diff.Base, diff.Head)

	if len(diff.Changes) == 0 {
		fmt.Println("No changes detected")
		return
	}

	// Calculate impact
	totalFiles := len(diff.Changes)
	totalAdditions := 0
	totalDeletions := 0
	affectedDomains := make(map[string]bool)
	affectedComponents := make(map[string]bool)

	for _, change := range diff.Changes {
		totalAdditions += change.Additions
		totalDeletions += change.Deletions

		if change.Domain != "" {
			affectedDomains[change.Domain] = true
			if change.Component != "" {
				fullName := change.Domain + "/" + change.Component
				affectedComponents[fullName] = true
			}
		}
	}

	fmt.Printf("Impact Summary:\n")
	fmt.Printf("  %d files changed  •  +%d -%d\n", totalFiles, totalAdditions, totalDeletions)
	fmt.Printf("  %d domains affected  •  %d components affected\n\n", len(affectedDomains), len(affectedComponents))

	// Group by domain
	changesByDomain := make(map[string][]git.FileDiff)
	for _, change := range diff.Changes {
		domain := change.Domain
		if domain == "" {
			domain = "uncategorized"
		}
		changesByDomain[domain] = append(changesByDomain[domain], change)
	}

	fmt.Println("Changes by Domain:\n")

	for domainName, changes := range changesByDomain {
		domainAdditions := 0
		domainDeletions := 0
		for _, change := range changes {
			domainAdditions += change.Additions
			domainDeletions += change.Deletions
		}

		fmt.Printf("▼ %s  (%d files, +%d -%d)\n", domainName, len(changes), domainAdditions, domainDeletions)

		// Group by component
		changesByComponent := make(map[string][]git.FileDiff)
		for _, change := range changes {
			component := change.Component
			if component == "" {
				component = "uncategorized"
			}
			changesByComponent[component] = append(changesByComponent[component], change)
		}

		for componentName, compChanges := range changesByComponent {
			compAdditions := 0
			compDeletions := 0
			for _, change := range compChanges {
				compAdditions += change.Additions
				compDeletions += change.Deletions
			}

			fmt.Printf("  ▼ %s  (%d files, +%d -%d)\n", componentName, len(compChanges), compAdditions, compDeletions)

			for _, change := range compChanges {
				statusIcon := getStatusIcon(change.Status)
				filename := filepath.Base(change.Path)
				fmt.Printf("    %s %s  (+%d -%d)\n", statusIcon, filename, change.Additions, change.Deletions)
			}
		}
		fmt.Println()
	}
}

func getStatusIcon(status string) string {
	switch status {
	case "A":
		return "+"
	case "M":
		return "~"
	case "D":
		return "-"
	case "R":
		return "→"
	default:
		return "?"
	}
}
