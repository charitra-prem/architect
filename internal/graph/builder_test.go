package graph

import (
	"context"
	"testing"

	"github.com/chati/architect/internal/parser/typescript"
	"github.com/chati/architect/internal/storage/memory"
	"github.com/chati/architect/pkg/types"
)

func TestBuilder_BuildFromFiles(t *testing.T) {
	store := memory.NewStore()
	registry := types.NewParserRegistry()
	registry.Register(typescript.NewParser())
	
	builder := NewBuilder(store, registry)
	ctx := context.Background()

	// Create test files with imports
	files := []types.File{
		{
			Path: "src/utils/helpers.ts",
			Content: []byte(`
export function formatDate(date: Date): string {
	return date.toISOString();
}

export const CONSTANTS = {
	API_URL: 'https://api.example.com'
};
`),
		},
		{
			Path: "src/services/UserService.ts",
			Content: []byte(`
import { formatDate, CONSTANTS } from '../utils/helpers';

export class UserService {
	async getUser(id: string): Promise<any> {
		const url = CONSTANTS.API_URL + '/users/' + id;
		return fetch(url);
	}
	
	formatCreatedAt(date: Date): string {
		return formatDate(date);
	}
}
`),
		},
		{
			Path: "src/components/UserProfile.tsx",
			Content: []byte(`
import { UserService } from '../services/UserService';
import React from 'react';

export const UserProfile: React.FC = () => {
	const service = new UserService();
	return <div>User Profile</div>;
};
`),
		},
	}

	result, err := builder.BuildFromFiles(ctx, files)
	if err != nil {
		t.Fatalf("BuildFromFiles() error = %v", err)
	}

	// Check results
	if result.FilesProcessed != 3 {
		t.Errorf("FilesProcessed = %d, want 3", result.FilesProcessed)
	}
	if result.NodesCreated < 5 {
		t.Errorf("NodesCreated = %d, want at least 5", result.NodesCreated)
	}
	
	t.Logf("Created %d nodes, %d edges", result.NodesCreated, result.EdgesCreated)
	if len(result.Errors) > 0 {
		for _, err := range result.Errors {
			t.Logf("Error: %v", err)
		}
	}

	// Verify stats
	stats := store.Stats()
	t.Logf("Store stats: %+v", stats)
}

func TestBuilder_GetDependencyGraph(t *testing.T) {
	store := memory.NewStore()
	registry := types.NewParserRegistry()
	registry.Register(typescript.NewParser())
	
	builder := NewBuilder(store, registry)
	ctx := context.Background()

	// Build simple chain: A -> B -> C
	files := []types.File{
		{
			Path: "src/C.ts",
			Content: []byte(`
export function helperC() {
	return "C";
}
`),
		},
		{
			Path: "src/B.ts",
			Content: []byte(`
import { helperC } from './C';

export function helperB() {
	return helperC() + "B";
}
`),
		},
		{
			Path: "src/A.ts",
			Content: []byte(`
import { helperB } from './B';

export function mainA() {
	return helperB() + "A";
}
`),
		},
	}

	_, err := builder.BuildFromFiles(ctx, files)
	if err != nil {
		t.Fatalf("BuildFromFiles() error = %v", err)
	}

	// Find the mainA node
	results, _ := store.Search(ctx, "mainA", types.SearchOptions{})
	if len(results) == 0 {
		t.Fatal("mainA node not found")
	}
	mainA := results[0]

	// Get dependency graph with depth 2
	depGraph, err := builder.GetDependencyGraph(ctx, []string{mainA.ID}, 2)
	if err != nil {
		t.Fatalf("GetDependencyGraph() error = %v", err)
	}

	t.Logf("Dependency graph has %d nodes", len(depGraph.Nodes))
	for _, node := range depGraph.Nodes {
		t.Logf("  - %s (%s)", node.Name, node.Location.FilePath)
	}
}

func TestResolveImportPath(t *testing.T) {
	builder := &Builder{
		exportsByPath: map[string]map[string]*types.Node{
			"src/utils/helpers.ts": {},
			"src/utils/index.ts":   {},
			"src/components/Button.tsx": {},
		},
	}

	tests := []struct {
		current    string
		importPath string
		want       string
	}{
		{"src/services/Test.ts", "../utils/helpers", "src/utils/helpers.ts"},
		{"src/services/Test.ts", "../utils", "src/utils/index.ts"},
		{"src/app/page.tsx", "../components/Button", "src/components/Button.tsx"},
	}

	for _, tt := range tests {
		got := builder.resolveImportPath(tt.current, tt.importPath)
		if got != tt.want {
			t.Errorf("resolveImportPath(%q, %q) = %q, want %q", tt.current, tt.importPath, got, tt.want)
		}
	}
}

func TestExtractCycle(t *testing.T) {
	path := []string{"A", "B", "C", "D"}
	cycle := extractCycle(path, "B")
	
	want := []string{"B", "C", "D", "B"}
	if len(cycle) != len(want) {
		t.Errorf("extractCycle() = %v, want %v", cycle, want)
	}
}
