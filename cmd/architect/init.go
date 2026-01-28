package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize .architect/ directory in current project",
	Long: `Creates a .architect/ directory with a template system.yaml file.

This command should be run in the root of your project.`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Create .architect directory
	architectDir := filepath.Join(cwd, ".architect")
	if err := os.MkdirAll(architectDir, 0755); err != nil {
		return fmt.Errorf("failed to create .architect directory: %w", err)
	}

	// Check if system.yaml already exists
	systemPath := filepath.Join(architectDir, "system.yaml")
	if _, err := os.Stat(systemPath); err == nil {
		return fmt.Errorf("system.yaml already exists at %s", systemPath)
	}

	// Create template system.yaml
	template := `project:
  name: MyProject
  description: Brief description of your project

layers:
  - api
  - service
  - data
  - worker
  - connector

domains:
  example:
    description: Example domain - replace with your actual domains
    components:
      example_component:
        description: Example component
        layer: service
        files:
          - src/example/**
        exports:
          - ExampleClass
        depends_on: []

# Optional: define flows through your system
flows:
  example_flow:
    name: Example Data Flow
    description: How data moves through the system
    steps:
      - example/example_component
`

	if err := os.WriteFile(systemPath, []byte(template), 0644); err != nil {
		return fmt.Errorf("failed to write system.yaml: %w", err)
	}

	fmt.Printf("✓ Created .architect/ directory\n")
	fmt.Printf("✓ Created system.yaml template\n")
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Edit .architect/system.yaml to describe your system architecture\n")
	fmt.Printf("2. Run 'architect index' to generate the file index\n")
	fmt.Printf("3. Run 'architect status' to view your system\n")

	return nil
}
