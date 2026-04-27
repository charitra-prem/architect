package types

import "context"

// GraphStore defines the interface for graph storage implementations
type GraphStore interface {
	// Node operations
	CreateNode(ctx context.Context, node *Node) error
	GetNode(ctx context.Context, id string) (*Node, error)
	UpdateNode(ctx context.Context, node *Node) error
	DeleteNode(ctx context.Context, id string) error

	// Edge operations
	CreateEdge(ctx context.Context, edge *Edge) error
	GetEdges(ctx context.Context, nodeID string, opts EdgeOptions) ([]*Edge, error)

	// Graph traversal
	Traverse(ctx context.Context, startID string, opts TraverseOptions) (*Path, error)

	// Search
	Search(ctx context.Context, query string, opts SearchOptions) ([]*Node, error)

	// Bulk operations
	BulkInsert(ctx context.Context, nodes []*Node, edges []*Edge) error
}

// EdgeOptions configures edge queries
type EdgeOptions struct {
	Types     []EdgeType     // Filter by edge types (empty = all)
	Direction Direction      // Incoming, Outgoing, or Both
}

// Direction specifies edge direction for queries
type Direction int

const (
	DirectionBoth Direction = iota
	DirectionIncoming
	DirectionOutgoing
)

// TraverseOptions configures graph traversal
type TraverseOptions struct {
	MaxDepth     int      // Maximum depth to traverse
	Bidirectional bool    // Include edges in both directions
	EdgeTypes    []EdgeType // Filter by edge types
}

// SearchOptions configures search queries
type SearchOptions struct {
	Limit   int      // Maximum results (0 = unlimited)
	Types   []NodeType // Filter by node types
	Exact   bool     // Match exact names only
}

// Path represents a traversal result
type Path struct {
	StartID string
	Nodes   []*Node
	Edges   []*Edge
	Depth   int
}
