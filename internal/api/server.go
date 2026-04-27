package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/chati/architect/pkg/types"
)

// Server provides the Architect API
type Server struct {
	store  types.GraphStore
	server *http.Server
}

// NewServer creates a new API server
func NewServer(store types.GraphStore, port int) *Server {
	s := &Server{
		store: store,
	}

	mux := http.NewServeMux()
	
	// Health check
	mux.HandleFunc("/health", s.handleHealth)
	
	// Graph queries
	mux.HandleFunc("/v1/nodes/", s.handleNode)
	mux.HandleFunc("/v1/nodes", s.handleNodes)
	mux.HandleFunc("/v1/edges/", s.handleEdges)
	mux.HandleFunc("/v1/search", s.handleSearch)
	mux.HandleFunc("/v1/layers", s.handleLayers)
	mux.HandleFunc("/v1/layers/", s.handleLayerNodes)
	mux.HandleFunc("/v1/impact", s.handleImpact)
	
	// Mutations
	mux.HandleFunc("/v1/index", s.handleIndex)

	s.server = &http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: mux,
	}

	return s
}

// Start starts the API server
func (s *Server) Start() error {
	return s.server.ListenAndServe()
}

// Stop stops the API server
func (s *Server) Stop(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

// Health check
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	jsonResponse(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// Get single node by ID
func (s *Server) handleNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract ID from path: /v1/nodes/{id}
	id := strings.TrimPrefix(r.URL.Path, "/v1/nodes/")
	id = strings.TrimSpace(id)
	
	if id == "" {
		http.Error(w, "Node ID required", http.StatusBadRequest)
		return
	}

	node, err := s.store.GetNode(r.Context(), id)
	if err != nil {
		jsonResponse(w, http.StatusNotFound, map[string]string{
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, http.StatusOK, node)
}

// List/search nodes
func (s *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get query parameters
	query := r.URL.Query().Get("q")
	limitStr := r.URL.Query().Get("limit")
	
	limit := 100
	if limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil {
			limit = n
		}
	}

	var nodes []*types.Node
	var err error

	if query != "" {
		nodes, err = s.store.Search(r.Context(), query, types.SearchOptions{
			Limit: limit,
		})
	} else {
		// TODO: Implement list all with pagination
		nodes = []*types.Node{}
	}

	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"nodes": nodes,
		"count": len(nodes),
	})
}

// Get edges for a node
func (s *Server) handleEdges(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract node ID from path: /v1/edges/{nodeId}
	nodeID := strings.TrimPrefix(r.URL.Path, "/v1/edges/")
	
	// Parse options
	direction := r.URL.Query().Get("direction")
	
	opts := types.EdgeOptions{
		Direction: types.DirectionBoth,
	}
	
	switch direction {
	case "incoming":
		opts.Direction = types.DirectionIncoming
	case "outgoing":
		opts.Direction = types.DirectionOutgoing
	}

	edges, err := s.store.GetEdges(r.Context(), nodeID, opts)
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"edges": edges,
		"count": len(edges),
	})
}

// Search nodes
func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query().Get("q")
	if query == "" {
		http.Error(w, "Query parameter 'q' required", http.StatusBadRequest)
		return
	}

	limitStr := r.URL.Query().Get("limit")
	limit := 20
	if limitStr != "" {
		if n, err := strconv.Atoi(limitStr); err == nil {
			limit = n
		}
	}

	results, err := s.store.Search(r.Context(), query, types.SearchOptions{
		Limit: limit,
	})
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"query":   query,
		"results": results,
		"count":   len(results),
	})
}

// List all layers
func (s *Server) handleLayers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get layers from store
	// TODO: Add GetAllLayers to interface
	layers := []string{"ui", "api", "service", "data", "platform"}

	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"layers": layers,
	})
}

// Get nodes in a layer
func (s *Server) handleLayerNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract layer from path: /v1/layers/{layer}
	layer := strings.TrimPrefix(r.URL.Path, "/v1/layers/")

	// TODO: Add GetNodesByLayer to interface
	// For now, search for nodes in this layer
	nodes, err := s.store.Search(r.Context(), "", types.SearchOptions{})
	if err != nil {
		jsonResponse(w, http.StatusInternalServerError, map[string]string{
			"error": err.Error(),
		})
		return
	}

	// Filter by layer
	var filtered []*types.Node
	for _, node := range nodes {
		if node.Architecture.Layer == layer {
			filtered = append(filtered, node)
		}
	}

	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"layer": layer,
		"nodes": filtered,
		"count": len(filtered),
	})
}

// Impact analysis
func (s *Server) handleImpact(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		NodeIDs []string `json:"node_ids"`
		Depth   int      `json:"depth"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if len(req.NodeIDs) == 0 {
		http.Error(w, "node_ids required", http.StatusBadRequest)
		return
	}

	if req.Depth == 0 {
		req.Depth = 3
	}

	// Perform traversal from each node
	impactedNodes := make(map[string]*types.Node)
	var edges []*types.Edge

	for _, nodeID := range req.NodeIDs {
		path, err := s.store.Traverse(r.Context(), nodeID, types.TraverseOptions{
			MaxDepth: req.Depth,
		})
		if err != nil {
			continue
		}

		for _, node := range path.Nodes {
			if node.ID != nodeID { // Don't include starting node
				impactedNodes[node.ID] = node
			}
		}
		edges = append(edges, path.Edges...)
	}

	// Convert map to slice
	var nodes []*types.Node
	for _, node := range impactedNodes {
		nodes = append(nodes, node)
	}

	jsonResponse(w, http.StatusOK, map[string]interface{}{
		"source_nodes": req.NodeIDs,
		"depth":        req.Depth,
		"impacted": map[string]interface{}{
			"nodes": nodes,
			"edges": edges,
			"count": len(nodes),
		},
	})
}

// Index new files
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// TODO: Implement indexing
	jsonResponse(w, http.StatusAccepted, map[string]string{
		"status": "indexing_started",
	})
}

// Helper function for JSON responses
func jsonResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
