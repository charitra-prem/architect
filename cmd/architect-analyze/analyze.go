package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chati/architect/internal/graph"
	"github.com/chati/architect/internal/parser/typescript"
	"github.com/chati/architect/internal/storage/memory"
	"github.com/chati/architect/pkg/types"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <project-directory>\n", os.Args[0])
		os.Exit(1)
	}

	rootDir := os.Args[1]
	
	fmt.Printf("🔍 Analyzing project: %s\n\n", rootDir)

	// Setup components
	store := memory.NewStore()
	registry := types.NewParserRegistry()
	registry.Register(typescript.NewParser())
	builder := graph.NewBuilder(store, registry)

	// Collect TypeScript files
	var files []types.File
	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			// Skip node_modules
			if info.Name() == "node_modules" || info.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		// Check if it's a TypeScript/JavaScript file
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".ts" || ext == ".tsx" || ext == ".js" || ext == ".jsx" {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			
			relPath, _ := filepath.Rel(rootDir, path)
			files = append(files, types.File{
				Path:    relPath,
				Content: content,
			})
		}

		return nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error walking directory: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("📁 Found %d TypeScript/JavaScript files\n", len(files))

	// Build the graph
	ctx := context.Background()
	result, err := builder.BuildFromFiles(ctx, files)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error building graph: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Built graph: %d nodes, %d edges\n\n", result.NodesCreated, result.EdgesCreated)

	if len(result.Errors) > 0 {
		fmt.Printf("⚠️  %d errors during parsing:\n", len(result.Errors))
		for _, err := range result.Errors {
			fmt.Printf("   - %v\n", err)
		}
		fmt.Println()
	}

	// Print statistics
	stats := store.Stats()
	fmt.Println("📊 Architecture Statistics:")
	fmt.Printf("   Nodes:   %d\n", stats["nodes"])
	fmt.Printf("   Edges:   %d\n", stats["edges"])
	fmt.Printf("   Layers:  %d\n", stats["layers"])
	fmt.Printf("   Domains: %d\n\n", stats["domains"])

	// Print layers breakdown
	fmt.Println("🏗️  Layers:")
	layers := []string{"ui", "api", "service", "data", "platform"}
	for _, layer := range layers {
		nodes, _ := store.GetNodesByLayer(layer)
		if len(nodes) > 0 {
			fmt.Printf("   %s: %d nodes\n", layer, len(nodes))
		}
	}
	fmt.Println()

	// Print sample nodes
	fmt.Println("📝 Sample Nodes (first 10):")
	searchResults, _ := store.Search(ctx, "", types.SearchOptions{Limit: 10})
	for _, node := range searchResults {
		exported := ""
		if node.Architecture.IsPublic {
			exported = " (exported)"
		}
		fmt.Printf("   - %s (%s) in %s%s\n", 
			node.Name, 
			node.Type, 
			node.Architecture.Layer,
			exported)
	}

	// Check for cycles
	cycles, err := builder.FindCycles(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error finding cycles: %v\n", err)
	} else if len(cycles) > 0 {
		fmt.Printf("\n🔄 Found %d circular dependencies:\n", len(cycles))
		for _, cycle := range cycles {
			fmt.Printf("   %s\n", strings.Join(cycle, " -> "))
		}
	} else {
		fmt.Println("\n✅ No circular dependencies found")
	}

	// Output full graph as JSON (optional)
	if os.Getenv("OUTPUT_JSON") == "1" {
		output := map[string]interface{}{
			"stats": stats,
			"cycles": cycles,
		}
		
		jsonData, _ := json.MarshalIndent(output, "", "  ")
		fmt.Printf("\n📤 JSON Output:\n%s\n", string(jsonData))
	}
}
