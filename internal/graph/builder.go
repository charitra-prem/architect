package graph

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/chati/architect/pkg/types"
)

// Builder constructs a unified graph from parsed files
type Builder struct {
	store       types.GraphStore
	registry    *types.ParserRegistry
	
	// Resolution state
	exportsByPath map[string]map[string]*types.Node  // path -> name -> node
	importsByPath map[string][]*ImportInfo           // path -> imports
}

// ImportInfo tracks an import for later resolution
type ImportInfo struct {
	Node       *types.Node
	SourcePath string
	Names      []string
}

// NewBuilder creates a new graph builder
func NewBuilder(store types.GraphStore, registry *types.ParserRegistry) *Builder {
	return &Builder{
		store:         store,
		registry:      registry,
		exportsByPath: make(map[string]map[string]*types.Node),
		importsByPath: make(map[string][]*ImportInfo),
	}
}

// BuildResult contains the results of a build operation
type BuildResult struct {
	FilesProcessed int
	NodesCreated   int
	EdgesCreated   int
	Errors         []error
}

// BuildFromFiles parses multiple files and builds a unified graph
func (b *Builder) BuildFromFiles(ctx context.Context, files []types.File) (*BuildResult, error) {
	result := &BuildResult{}

	// Phase 1: Parse all files and collect nodes
	for _, file := range files {
		if err := b.processFile(ctx, file, result); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("%s: %w", file.Path, err))
		}
	}

	// Phase 2: Resolve imports and create edges
	if err := b.resolveImports(ctx, result); err != nil {
		result.Errors = append(result.Errors, err)
	}

	return result, nil
}

// processFile parses a single file and extracts nodes/imports
func (b *Builder) processFile(ctx context.Context, file types.File, result *BuildResult) error {
	// Get parser for file
	parser, ok := b.registry.GetParserByExtension(getExtension(file.Path))
	if !ok {
		return fmt.Errorf("no parser for file: %s", file.Path)
	}

	// Parse file
	parseResult, err := parser.Parse(ctx, file)
	if err != nil {
		return fmt.Errorf("parse failed: %w", err)
	}

	result.FilesProcessed++

	// Index exports from this file
	exports := make(map[string]*types.Node)
	for _, node := range parseResult.Nodes {
		// Store node
		if err := b.store.CreateNode(ctx, node); err != nil {
			// Node might already exist from another file
			continue
		}
		result.NodesCreated++

		// Track exports for resolution
		if node.Architecture.IsPublic {
			exports[node.Name] = node
		}
	}
	b.exportsByPath[file.Path] = exports

	// Track imports for resolution
	// Each dependency creates an import info
	for _, dep := range parseResult.Dependencies {
		importInfo := &ImportInfo{
			SourcePath: dep,  // The module path being imported
		}
		
		// Extract imported names that likely come from this dependency
		// This is a heuristic - imports without isPublic flag are likely imports
		for _, node := range parseResult.Nodes {
			if !node.Architecture.IsPublic {
				// Check if metadata has package info matching this dep
				if meta, ok := node.Metadata.(*types.TypeScriptMetadata); ok {
					if meta.PackageName == dep {
						importInfo.Names = append(importInfo.Names, node.Name)
						if importInfo.Node == nil {
							importInfo.Node = node
						}
					}
				}
			}
		}
		
		if len(importInfo.Names) > 0 {
			b.importsByPath[file.Path] = append(b.importsByPath[file.Path], importInfo)
		}
	}

	return nil
}

// resolveImports creates edges between imports and exports
func (b *Builder) resolveImports(ctx context.Context, result *BuildResult) error {
	for path, imports := range b.importsByPath {
		for _, imp := range imports {
			// Resolve the import path to actual file path
			targetPath := b.resolveImportPath(path, imp.SourcePath)
			if targetPath == "" {
				continue
			}

			// Look up exports from target file
			targetExports, ok := b.exportsByPath[targetPath]
			if !ok {
				// Target file wasn't processed (might be external package)
				continue
			}

			// Create edges for matching names
			for _, name := range imp.Names {
				if targetNode, ok := targetExports[name]; ok {
					edge := &types.Edge{
						ID:       fmt.Sprintf("%s->%s", imp.Node.ID, targetNode.ID),
						SourceID: imp.Node.ID,
						TargetID: targetNode.ID,
						Type:     types.EdgeTypeImports,
						IsDirect: true,
						Confidence: types.Confidence{
							Score:     0.9,
							Source:    types.MirrorStatic,
							Reasoning: fmt.Sprintf("Import of %s from %s", name, targetPath),
						},
					}

					if err := b.store.CreateEdge(ctx, edge); err != nil {
						result.Errors = append(result.Errors, err)
					} else {
						result.EdgesCreated++
					}
				}
			}
		}
	}

	return nil
}

// resolveImportPath resolves an import path to an actual file path
func (b *Builder) resolveImportPath(currentPath, importPath string) string {
	// Handle relative imports
	if strings.HasPrefix(importPath, "./") || strings.HasPrefix(importPath, "../") {
		dir := filepath.Dir(currentPath)
		resolved := filepath.Join(dir, importPath)
		
		// Try common extensions
		extensions := []string{"", ".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.tsx", "/index.js", "/index.jsx"}
		for _, ext := range extensions {
			candidate := resolved + ext
			if _, ok := b.exportsByPath[candidate]; ok {
				return candidate
			}
		}
	}

	// Handle absolute imports (aliases) - TODO: support tsconfig paths
	// For now, try to match against known files
	for path := range b.exportsByPath {
		if strings.HasSuffix(path, importPath+".ts") ||
			strings.HasSuffix(path, importPath+".tsx") ||
			strings.HasSuffix(path, importPath+"/index.ts") {
			return path
		}
	}

	return ""
}

// Helper function
func getExtension(path string) string {
	return filepath.Ext(path)
}

// GetDependencyGraph returns the dependency graph for a set of nodes
func (b *Builder) GetDependencyGraph(ctx context.Context, nodeIDs []string, depth int) (*types.Graph, error) {
	graph := types.NewGraph()
	visited := make(map[string]bool)

	var traverse func(nodeID string, currentDepth int) error
	traverse = func(nodeID string, currentDepth int) error {
		if currentDepth > depth || visited[nodeID] {
			return nil
		}
		visited[nodeID] = true

		// Get node
		node, err := b.store.GetNode(ctx, nodeID)
		if err != nil {
			return err
		}
		graph.AddNode(node)

		// Get outgoing edges
		edges, err := b.store.GetEdges(ctx, nodeID, types.EdgeOptions{
			Direction: types.DirectionOutgoing,
		})
		if err != nil {
			return err
		}

		for _, edge := range edges {
			graph.AddEdge(edge)
			if err := traverse(edge.TargetID, currentDepth+1); err != nil {
				return err
			}
		}

		return nil
	}

	for _, nodeID := range nodeIDs {
		if err := traverse(nodeID, 0); err != nil {
			return nil, err
		}
	}

	return graph, nil
}

// FindCycles detects circular dependencies in the graph
func (b *Builder) FindCycles(ctx context.Context) ([][]string, error) {
	var cycles [][]string
	visited := make(map[string]bool)
	recStack := make(map[string]bool)
	path := []string{}

	var dfs func(nodeID string) error
	dfs = func(nodeID string) error {
		visited[nodeID] = true
		recStack[nodeID] = true
		path = append(path, nodeID)

		edges, err := b.store.GetEdges(ctx, nodeID, types.EdgeOptions{
			Direction: types.DirectionOutgoing,
		})
		if err != nil {
			return err
		}

		for _, edge := range edges {
			targetID := edge.TargetID
			if !visited[targetID] {
				if err := dfs(targetID); err != nil {
					return err
				}
			} else if recStack[targetID] {
				// Found cycle - extract it from path
				cycle := extractCycle(path, targetID)
				cycles = append(cycles, cycle)
			}
		}

		path = path[:len(path)-1]
		recStack[nodeID] = false
		return nil
	}

	// Get all nodes and run DFS from each
	for path := range b.exportsByPath {
		for _, node := range b.exportsByPath[path] {
			if !visited[node.ID] {
				if err := dfs(node.ID); err != nil {
					return nil, err
				}
			}
		}
	}

	return cycles, nil
}

func extractCycle(path []string, start string) []string {
	for i, node := range path {
		if node == start {
			return append(path[i:], start)
		}
	}
	return nil
}
