package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/chati/architect/internal/tui"
	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Launch interactive TUI for codebase analysis",
	Long: `Launch the interactive TUI for searching and analyzing your codebase.

The TUI provides:
  - Symbol search with full-text search
  - Multiple analysis modes (Symbol, Diff, Arch, Impact)
  - Automatic indexing on startup
  - Query history

Key bindings:
  tab         Cycle through modes
  enter       Submit query
  ↑/↓         Navigate history
  ctrl+r      Re-index codebase
  q/esc       Quit`,
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()

		// Check for initialization
		dbPath := filepath.Join(cwd, ".architect", "symbols.db")
		if _, err := os.Stat(dbPath); os.IsNotExist(err) {
			log.Fatal("architect not initialized. Run 'architect init' first")
		}

		// Get current branch
		branch, err := getCurrentBranch(cwd)
		if err != nil {
			log.Fatalf("failed to get current branch: %v", err)
		}

		// Create TUI model
		m, err := tui.NewSearchModel(cwd, branch)
		if err != nil {
			log.Fatalf("failed to create TUI: %v", err)
		}

		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(watchCmd)
}
