package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/chati/architect/internal/ipc"
	"github.com/spf13/cobra"
)

var testIPCCmd = &cobra.Command{
	Use:   "test-ipc",
	Short: "Test IPC connection to daemon",
	Run:   runTestIPC,
}

func init() {
	rootCmd.AddCommand(testIPCCmd)
}

func runTestIPC(cmd *cobra.Command, args []string) {
	cwd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get current directory: %v", err)
	}

	architectDir := filepath.Join(cwd, ".architect")
	if _, err := os.Stat(architectDir); os.IsNotExist(err) {
		log.Fatalf(".architect/ directory not found")
	}

	fmt.Println("Connecting to daemon...")
	client, err := ipc.ConnectClient(cwd)
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer client.Close()

	fmt.Println("✓ Connected to daemon")

	fmt.Println("\nGetting state...")
	system, index, diff, err := client.GetState()
	if err != nil {
		log.Fatalf("Failed to get state: %v", err)
	}

	fmt.Println("✓ Got state from daemon")
	fmt.Println()

	// Print results
	if system != nil {
		fmt.Printf("Project: %s\n", system.Project.Name)
		fmt.Printf("Domains: %d\n", len(system.Domains))
	} else {
		fmt.Println("System: nil")
	}

	if index != nil {
		fmt.Printf("Files indexed: %d\n", len(index.Files))
		fmt.Printf("Coverage: %.1f%%\n", index.Stats.CoveragePercent)
	} else {
		fmt.Println("Index: nil")
	}

	if diff != nil {
		fmt.Printf("\nDiff (%s → %s):\n", diff.Base, diff.Head)
		fmt.Printf("  Files changed: %d\n", len(diff.Changes))

		// Group by domain
		byDomain := make(map[string]int)
		for _, change := range diff.Changes {
			domain := change.Domain
			if domain == "" {
				domain = "uncategorized"
			}
			byDomain[domain]++
		}

		fmt.Println("\n  By domain:")
		for domain, count := range byDomain {
			fmt.Printf("    %s: %d files\n", domain, count)
		}
	} else {
		fmt.Println("Diff: nil")
	}

	fmt.Println("\n✓ All checks passed!")
}
