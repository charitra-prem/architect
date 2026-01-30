package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chati/architect/internal/discover"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	initDryRun      bool
	initForce       bool
	initSkipFlows   bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize .architect/ directory with auto-discovered system.yaml",
	Long: `Automatically discovers your project structure and generates a system.yaml file.

This command scans your project for:
  - Package manifests (Cargo.toml, package.json, go.mod, etc.)
  - Directory structure (apps/, packages/, crates/, etc.)
  - Entry points (routes, main files, workers)
  - Dependencies (by analyzing imports)
  - Data flows (by tracing from entry points)

The generated system.yaml will include:
  - Automatically detected domains and components
  - Inferred layer assignments based on naming conventions
  - Auto-discovered flows through the system

Flags:
  --dry-run    Preview the generated YAML without writing to disk
  --force      Overwrite existing system.yaml if it exists`,
	RunE: runInit,
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().BoolVar(&initDryRun, "dry-run", false, "Preview the generated YAML without writing")
	initCmd.Flags().BoolVar(&initForce, "force", false, "Overwrite existing system.yaml")
	initCmd.Flags().BoolVar(&initSkipFlows, "skip-flows", false, "Skip flow detection (faster for large projects)")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Get current directory
	cwd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Check if system.yaml already exists
	architectDir := filepath.Join(cwd, ".architect")
	systemPath := filepath.Join(architectDir, "system.yaml")

	if !initForce && !initDryRun {
		if _, err := os.Stat(systemPath); err == nil {
			return fmt.Errorf("system.yaml already exists at %s (use --force to overwrite)", systemPath)
		}
	}

	fmt.Println("🔍 Discovering project structure...")

	// Step 1: Detect project type
	project, err := discover.DetectProject(cwd)
	if err != nil {
		return fmt.Errorf("failed to detect project: %w", err)
	}

	fmt.Printf("   Project type: %s\n", project.Type)
	fmt.Printf("   Languages: %s\n", strings.Join(project.Languages, ", "))
	if len(project.WorkspaceDirs) > 0 {
		fmt.Printf("   Workspace dirs: %s\n", strings.Join(project.WorkspaceDirs, ", "))
	}

	// Step 2: Discover components
	fmt.Println("\n📦 Discovering components...")
	domains, err := discover.DiscoverComponents(project)
	if err != nil {
		return fmt.Errorf("failed to discover components: %w", err)
	}

	totalComponents := 0
	for _, domain := range domains {
		totalComponents += len(domain.Components)
		fmt.Printf("   %s: %d components\n", domain.Name, len(domain.Components))
	}
	fmt.Printf("   Total: %d domains, %d components\n", len(domains), totalComponents)

	var significantFlows []*discover.DetectedFlow

	if !initSkipFlows {
		// Step 3: Build dependency graph
		fmt.Println("\n🔗 Analyzing dependencies...")
		graph, err := discover.BuildDependencyGraph(cwd, domains)
		if err != nil {
			fmt.Printf("   Warning: Failed to build dependency graph: %v\n", err)
			graph = discover.NewDependencyGraph()
		} else {
			fmt.Printf("   Analyzed %d files\n", len(graph.Files))
		}

		// Step 4: Find entry points
		fmt.Println("\n🚀 Finding entry points...")
		entryPoints, err := discover.FindEntryPoints(cwd, domains)
		if err != nil {
			fmt.Printf("   Warning: Failed to find entry points: %v\n", err)
			entryPoints = []*discover.EntryPoint{}
		} else {
			fmt.Printf("   Found %d entry points\n", len(entryPoints))
		}

		// Step 5: Detect flows
		fmt.Println("\n🌊 Detecting flows...")
		flows := discover.TraceFlows(graph, entryPoints, domains)
		significantFlows = discover.FindSignificantFlows(flows, 0.5)
		fmt.Printf("   Detected %d significant flows\n", len(significantFlows))

		// Step 6: Validate layers
		fmt.Println("\n✅ Validating layers...")
		var allComponents []*discover.DiscoveredComponent
		for _, domain := range domains {
			allComponents = append(allComponents, domain.Components...)
		}

		// Build component dependencies from graph
		compDeps := make(map[string][]string)
		for compName, compNode := range graph.Components {
			compDeps[compName] = compNode.Imports
		}

		warnings := discover.ValidateLayers(allComponents, compDeps)
		if len(warnings) > 0 {
			fmt.Printf("   ⚠️  %d layer violations detected:\n", len(warnings))
			for _, w := range warnings {
				fmt.Printf("      - %s\n", w)
			}
		} else {
			fmt.Println("   No layer violations detected")
		}
	} else {
		fmt.Println("\n⏭️  Skipping flow detection (use without --skip-flows to detect flows)")
	}

	// Generate YAML
	fmt.Println("\n📝 Generating system.yaml...")
	yamlContent, err := generateSystemYAML(project, domains, significantFlows)
	if err != nil {
		return fmt.Errorf("failed to generate YAML: %w", err)
	}

	if initDryRun {
		fmt.Println("\n--- Generated system.yaml (dry-run) ---")
		fmt.Println(yamlContent)
		fmt.Println("--- End of preview ---")
		return nil
	}

	// Create directory and write file
	if err := os.MkdirAll(architectDir, 0755); err != nil {
		return fmt.Errorf("failed to create .architect directory: %w", err)
	}

	if err := os.WriteFile(systemPath, []byte(yamlContent), 0644); err != nil {
		return fmt.Errorf("failed to write system.yaml: %w", err)
	}

	fmt.Printf("\n✓ Created %s\n", systemPath)
	fmt.Printf("\nNext steps:\n")
	fmt.Printf("1. Review and customize .architect/system.yaml\n")
	fmt.Printf("2. Run 'architect index' to generate the file index\n")
	fmt.Printf("3. Run 'architect watch' to view your system\n")

	return nil
}

// generateSystemYAML creates the YAML content for system.yaml
func generateSystemYAML(project *discover.ProjectInfo, domains []*discover.DiscoveredDomain, flows []*discover.DetectedFlow) (string, error) {
	// Build the system structure
	system := map[string]interface{}{
		"project": map[string]interface{}{
			"name":        project.Name,
			"description": project.Description,
		},
		"layers": discover.GetDefaultLayers(),
	}

	// Build domains
	domainsMap := make(map[string]interface{})
	for _, domain := range domains {
		componentsMap := make(map[string]interface{})

		for _, comp := range domain.Components {
			compData := map[string]interface{}{
				"description": comp.Description,
				"layer":       comp.Layer,
				"files":       comp.Files,
			}
			componentsMap[comp.Name] = compData
		}

		domainsMap[domain.Name] = map[string]interface{}{
			"description": domain.Description,
			"components":  componentsMap,
		}
	}
	system["domains"] = domainsMap

	// Build flows
	if len(flows) > 0 {
		flowsMap := discover.ConvertToYAMLFlows(flows, domains)
		system["flows"] = flowsMap
	}

	// Marshal to YAML
	data, err := yaml.Marshal(system)
	if err != nil {
		return "", err
	}

	// Add header comment
	header := `# Auto-generated by architect init
# Review and customize as needed

`

	return header + string(data), nil
}
