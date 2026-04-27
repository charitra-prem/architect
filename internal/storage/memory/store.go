package memory

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/chati/architect/pkg/types"
)

// Store is an in-memory graph storage implementation
// Suitable for MVP and testing. Production should use Neo4j.
type Store struct {
	mu    sync.RWMutex
	nodes map[string]*types.Node
	edges []*types.Edge
	
	// Indexes for fast lookups
	nodeByLayer   map[string][]string   // layer -> node IDs
	nodeByDomain  map[string][]string   // domain -> node IDs
	nodeByPath    map[string][]string   // file path -> node IDs
}

// NewStore creates a new in-memory store
func NewStore() *Store {
	return &Store{
		nodes:        make(map[string]*types.Node),
		edges:        make([]*types.Edge, 0),
		nodeByLayer:  make(map[string][]string),
		nodeByDomain: make(map[string][]string),
		nodeByPath:   make(map[string][]string),
	}
}

// CreateNode adds a node to the store
func (s *Store) CreateNode(ctx context.Context, node *types.Node) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.nodes[node.ID]; exists {
		return fmt.Errorf("node with ID %s already exists", node.ID)
	}

	s.nodes[node.ID] = node

	// Update indexes
	if node.Architecture.Layer != "" {
		s.nodeByLayer[node.Architecture.Layer] = append(s.nodeByLayer[node.Architecture.Layer], node.ID)
	}
	if node.Architecture.Domain != "" {
		s.nodeByDomain[node.Architecture.Domain] = append(s.nodeByDomain[node.Architecture.Domain], node.ID)
	}
	if node.Location.FilePath != "" {
		s.nodeByPath[node.Location.FilePath] = append(s.nodeByPath[node.Location.FilePath], node.ID)
	}

	return nil
}

// GetNode retrieves a node by ID
func (s *Store) GetNode(ctx context.Context, id string) (*types.Node, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	node, ok := s.nodes[id]
	if !ok {
		return nil, fmt.Errorf("node not found: %s", id)
	}

	return node, nil
}

// UpdateNode updates an existing node
func (s *Store) UpdateNode(ctx context.Context, node *types.Node) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.nodes[node.ID]; !exists {
		return fmt.Errorf("node not found: %s", node.ID)
	}

	// Remove from old indexes
	oldNode := s.nodes[node.ID]
	s.removeFromIndexes(oldNode)

	// Update node
	s.nodes[node.ID] = node

	// Add to new indexes
	if node.Architecture.Layer != "" {
		s.nodeByLayer[node.Architecture.Layer] = append(s.nodeByLayer[node.Architecture.Layer], node.ID)
	}
	if node.Architecture.Domain != "" {
		s.nodeByDomain[node.Architecture.Domain] = append(s.nodeByDomain[node.Architecture.Domain], node.ID)
	}
	if node.Location.FilePath != "" {
		s.nodeByPath[node.Location.FilePath] = append(s.nodeByPath[node.Location.FilePath], node.ID)
	}

	return nil
}

// DeleteNode removes a node and its edges
func (s *Store) DeleteNode(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	node, ok := s.nodes[id]
	if !ok {
		return fmt.Errorf("node not found: %s", id)
	}

	// Remove from indexes
	s.removeFromIndexes(node)

	// Remove node
	delete(s.nodes, id)

	// Remove associated edges
	var newEdges []*types.Edge
	for _, edge := range s.edges {
		if edge.SourceID != id && edge.TargetID != id {
			newEdges = append(newEdges, edge)
		}
	}
	s.edges = newEdges

	return nil
}

// CreateEdge adds an edge to the store
func (s *Store) CreateEdge(ctx context.Context, edge *types.Edge) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Validate nodes exist
	if _, ok := s.nodes[edge.SourceID]; !ok {
		return fmt.Errorf("source node not found: %s", edge.SourceID)
	}
	if _, ok := s.nodes[edge.TargetID]; !ok {
		return fmt.Errorf("target node not found: %s", edge.TargetID)
	}

	s.edges = append(s.edges, edge)
	return nil
}

// GetEdges returns edges for a node
func (s *Store) GetEdges(ctx context.Context, nodeID string, opts types.EdgeOptions) ([]*types.Edge, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*types.Edge
	for _, edge := range s.edges {
		// Filter by node
		if edge.SourceID != nodeID && edge.TargetID != nodeID {
			continue
		}

		// Filter by direction
		if opts.Direction == types.DirectionOutgoing && edge.SourceID != nodeID {
			continue
		}
		if opts.Direction == types.DirectionIncoming && edge.TargetID != nodeID {
			continue
		}

		// Filter by type
		if len(opts.Types) > 0 {
			found := false
			for _, t := range opts.Types {
				if edge.Type == t {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}

		result = append(result, edge)
	}

	return result, nil
}

// Traverse walks the graph starting from a node
func (s *Store) Traverse(ctx context.Context, startID string, opts types.TraverseOptions) (*types.Path, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.nodes[startID]; !ok {
		return nil, fmt.Errorf("start node not found: %s", startID)
	}

	visited := make(map[string]bool)
	path := &types.Path{
		Nodes: []*types.Node{s.nodes[startID]},
		Edges: []*types.Edge{},
	}

	queue := []string{startID}
	depth := 0

	for len(queue) > 0 && depth < opts.MaxDepth {
		size := len(queue)
		for i := 0; i < size; i++ {
			current := queue[0]
			queue = queue[1:]

			if visited[current] {
				continue
			}
			visited[current] = true

			// Find neighbors
			for _, edge := range s.edges {
				if edge.SourceID == current {
					if !visited[edge.TargetID] {
						queue = append(queue, edge.TargetID)
						if node, ok := s.nodes[edge.TargetID]; ok {
							path.Nodes = append(path.Nodes, node)
							path.Edges = append(path.Edges, edge)
						}
					}
				} else if edge.TargetID == current && opts.Bidirectional {
					if !visited[edge.SourceID] {
						queue = append(queue, edge.SourceID)
						if node, ok := s.nodes[edge.SourceID]; ok {
							path.Nodes = append(path.Nodes, node)
							path.Edges = append(path.Edges, edge)
						}
					}
				}
			}
		}
		depth++
	}

	return path, nil
}

// Search finds nodes matching a query
func (s *Store) Search(ctx context.Context, query string, opts types.SearchOptions) ([]*types.Node, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	query = strings.ToLower(query)
	var results []*types.Node

	for _, node := range s.nodes {
		// Simple substring search
		if strings.Contains(strings.ToLower(node.Name), query) ||
			strings.Contains(strings.ToLower(node.DisplayName), query) {
			results = append(results, node)
		}
	}

	// Apply limit
	if opts.Limit > 0 && len(results) > opts.Limit {
		results = results[:opts.Limit]
	}

	return results, nil
}

// GetNodesByLayer returns all nodes in a layer
func (s *Store) GetNodesByLayer(layer string) ([]*types.Node, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	ids, ok := s.nodeByLayer[layer]
	if !ok {
		return []*types.Node{}, nil
	}

	var result []*types.Node
	for _, id := range ids {
		if node, ok := s.nodes[id]; ok {
			result = append(result, node)
		}
	}

	return result, nil
}

// GetAllLayers returns all known layers
func (s *Store) GetAllLayers() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	layers := make([]string, 0, len(s.nodeByLayer))
	for layer := range s.nodeByLayer {
		layers = append(layers, layer)
	}
	return layers
}

// GetAllDomains returns all known domains
func (s *Store) GetAllDomains() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	domains := make([]string, 0, len(s.nodeByDomain))
	for domain := range s.nodeByDomain {
		domains = append(domains, domain)
	}
	return domains
}

// BulkInsert inserts multiple nodes and edges efficiently
func (s *Store) BulkInsert(ctx context.Context, nodes []*types.Node, edges []*types.Edge) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Insert nodes
	for _, node := range nodes {
		s.nodes[node.ID] = node

		if node.Architecture.Layer != "" {
			s.nodeByLayer[node.Architecture.Layer] = append(s.nodeByLayer[node.Architecture.Layer], node.ID)
		}
		if node.Architecture.Domain != "" {
			s.nodeByDomain[node.Architecture.Domain] = append(s.nodeByDomain[node.Architecture.Domain], node.ID)
		}
		if node.Location.FilePath != "" {
			s.nodeByPath[node.Location.FilePath] = append(s.nodeByPath[node.Location.FilePath], node.ID)
		}
	}

	// Insert edges
	s.edges = append(s.edges, edges...)

	return nil
}

// Stats returns store statistics
func (s *Store) Stats() map[string]int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return map[string]int{
		"nodes":       len(s.nodes),
		"edges":       len(s.edges),
		"layers":      len(s.nodeByLayer),
		"domains":     len(s.nodeByDomain),
	}
}

// Helper method to remove a node from indexes
func (s *Store) removeFromIndexes(node *types.Node) {
	// Remove from layer index
	if node.Architecture.Layer != "" {
		ids := s.nodeByLayer[node.Architecture.Layer]
		for i, id := range ids {
			if id == node.ID {
				s.nodeByLayer[node.Architecture.Layer] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}

	// Remove from domain index
	if node.Architecture.Domain != "" {
		ids := s.nodeByDomain[node.Architecture.Domain]
		for i, id := range ids {
			if id == node.ID {
				s.nodeByDomain[node.Architecture.Domain] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}

	// Remove from path index
	if node.Location.FilePath != "" {
		ids := s.nodeByPath[node.Location.FilePath]
		for i, id := range ids {
			if id == node.ID {
				s.nodeByPath[node.Location.FilePath] = append(ids[:i], ids[i+1:]...)
				break
			}
		}
	}
}
