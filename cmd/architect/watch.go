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
	Short: "Watch the system in real-time with an interactive TUI",
	Long: `Opens an interactive terminal UI that shows the system architecture
and tracks changes in real-time. Press 4 or D to see semantic diffs.`,
	Run: runWatch,
}

func init() {
	rootCmd.AddCommand(watchCmd)
}

func runWatch(cmd *cobra.Command, args []string) {
	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current directory: %v", err)
	}

	// Check for .architect directory
	architectDir := filepath.Join(cwd, ".architect")
	if _, err := os.Stat(architectDir); os.IsNotExist(err) {
		log.Fatalf(".architect/ directory not found. Run 'architect init' first")
	}

	// Create TUI model (connects to daemon)
	m := tui.NewModel(cwd)

	// Run the TUI
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running TUI: %v\n", err)
	}
}
