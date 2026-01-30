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
	Short: "Watch system diff in real-time",
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()

		if _, err := os.Stat(filepath.Join(cwd, ".architect", "system.yaml")); os.IsNotExist(err) {
			log.Fatal(".architect/system.yaml not found. Run 'architect init' first")
		}

		// Try daemon first, fall back to standalone
		m := tui.NewModel(cwd)

		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(watchCmd)
}
