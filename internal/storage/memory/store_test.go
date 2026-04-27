package memory

import (
	"context"
	"testing"

	"github.com/chati/architect/pkg/types"
)

func TestStore_CreateAndGetNode(t *testing.T) {
	store := NewStore()
	ctx := context.Background()

	node := &types.Node{
		ID:   "test-1",
		Type: types.NodeTypeFunction,
		Name: "TestFunction",
		Location: types.Location{
			FilePath:  "src/test.ts",
			StartLine: 1,
		},
		Architecture: types.ArchitectureMetadata{
			Layer: "service",
		},
	}

	// Create node
	if err := store.CreateNode(ctx, node); err != nil {
		t.Fatalf("CreateNode() error = %v", err)
	}

	// Get node
	got, err := store.GetNode(ctx, "test-1")
	if err != nil {
		t.Fatalf("GetNode() error = %v", err)
	}

	if got.Name != node.Name {
		t.Errorf("GetNode() name = %v, want %v", got.Name, node.Name)
	}

	// Test duplicate
	if err := store.CreateNode(ctx, node); err == nil {
		t.Error("CreateNode() should error on duplicate")
	}

	// Test not found
	if _, err := store.GetNode(ctx, "nonexistent"); err == nil {
		t.Error("GetNode() should error on not found")
	}
}

func TestStore_CreateEdge(t *testing.T) {
	store := NewStore()
	ctx := context.Background()

	// Create nodes first
	src := &types.Node{ID: "src", Type: types.NodeTypeFunction, Name: "Source"}
	dst := &types.Node{ID: "dst", Type: types.NodeTypeFunction, Name: "Target"}

	store.CreateNode(ctx, src)
	store.CreateNode(ctx, dst)

	// Create edge
	edge := &types.Edge{
		ID:       "edge-1",
		SourceID: "src",
		TargetID: "dst",
		Type:     types.EdgeTypeCalls,
	}

	if err := store.CreateEdge(ctx, edge); err != nil {
		t.Fatalf("CreateEdge() error = %v", err)
	}

	// Test invalid source
	invalidEdge := &types.Edge{
		SourceID: "nonexistent",
		TargetID: "dst",
	}
	if err := store.CreateEdge(ctx, invalidEdge); err == nil {
		t.Error("CreateEdge() should error on invalid source")
	}
}

func TestStore_GetNodesByLayer(t *testing.T) {
	store := NewStore()
	ctx := context.Background()

	// Create nodes in different layers
	nodes := []*types.Node{
		{ID: "ui-1", Type: types.NodeTypeComponent, Name: "Button", Architecture: types.ArchitectureMetadata{Layer: "ui"}},
		{ID: "ui-2", Type: types.NodeTypeComponent, Name: "Input", Architecture: types.ArchitectureMetadata{Layer: "ui"}},
		{ID: "svc-1", Type: types.NodeTypeService, Name: "AuthService", Architecture: types.ArchitectureMetadata{Layer: "service"}},
	}

	for _, n := range nodes {
		store.CreateNode(ctx, n)
	}

	// Get UI nodes
	uiNodes, err := store.GetNodesByLayer("ui")
	if err != nil {
		t.Fatalf("GetNodesByLayer() error = %v", err)
	}
	if len(uiNodes) != 2 {
		t.Errorf("GetNodesByLayer() returned %d nodes, want 2", len(uiNodes))
	}

	// Get all layers
	layers := store.GetAllLayers()
	if len(layers) != 2 {
		t.Errorf("GetAllLayers() returned %d layers, want 2", len(layers))
	}
}

func TestStore_Traverse(t *testing.T) {
	store := NewStore()
	ctx := context.Background()

	// Create a simple chain: A -> B -> C
	nodes := []*types.Node{
		{ID: "a", Type: types.NodeTypeFunction, Name: "A"},
		{ID: "b", Type: types.NodeTypeFunction, Name: "B"},
		{ID: "c", Type: types.NodeTypeFunction, Name: "C"},
	}
	edges := []*types.Edge{
		{ID: "e1", SourceID: "a", TargetID: "b", Type: types.EdgeTypeCalls},
		{ID: "e2", SourceID: "b", TargetID: "c", Type: types.EdgeTypeCalls},
	}

	store.BulkInsert(ctx, nodes, edges)

	// Traverse from A
	path, err := store.Traverse(ctx, "a", types.TraverseOptions{MaxDepth: 3})
	if err != nil {
		t.Fatalf("Traverse() error = %v", err)
	}

	if len(path.Nodes) != 3 {
		t.Errorf("Traverse() found %d nodes, want 3", len(path.Nodes))
	}
}

func TestStore_Search(t *testing.T) {
	store := NewStore()
	ctx := context.Background()

	nodes := []*types.Node{
		{ID: "1", Type: types.NodeTypeFunction, Name: "getUser"},
		{ID: "2", Type: types.NodeTypeFunction, Name: "getUsers"},
		{ID: "3", Type: types.NodeTypeClass, Name: "UserService"},
	}

	for _, n := range nodes {
		store.CreateNode(ctx, n)
	}

	// Search for "User" (matches getUser, getUsers, UserService)
	results, err := store.Search(ctx, "User", types.SearchOptions{})
	if err != nil {
		t.Fatalf("Search() error = %v", err)
	}

	if len(results) != 3 {
		t.Errorf("Search() found %d results, want 3", len(results))
	}

	// Search with limit
	results, _ = store.Search(ctx, "get", types.SearchOptions{Limit: 1})
	if len(results) != 1 {
		t.Errorf("Search() with limit returned %d results, want 1", len(results))
	}
}

func TestStore_Stats(t *testing.T) {
	store := NewStore()
	ctx := context.Background()

	stats := store.Stats()
	if stats["nodes"] != 0 {
		t.Errorf("Stats() nodes = %d, want 0", stats["nodes"])
	}

	// Add nodes
	store.CreateNode(ctx, &types.Node{
		ID:   "1",
		Type: types.NodeTypeFunction,
		Name: "Test",
		Architecture: types.ArchitectureMetadata{Layer: "ui"},
	})

	stats = store.Stats()
	if stats["nodes"] != 1 {
		t.Errorf("Stats() nodes = %d, want 1", stats["nodes"])
	}
	if stats["layers"] != 1 {
		t.Errorf("Stats() layers = %d, want 1", stats["layers"])
	}
}
