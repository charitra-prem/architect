package types

import (
	"fmt"
	"time"
)

// NodeType represents the type of a node in the architecture graph
type NodeType string

const (
	// Code entities
	NodeTypeFile      NodeType = "file"
	NodeTypeModule    NodeType = "module"
	NodeTypePackage   NodeType = "package"
	NodeTypeClass     NodeType = "class"
	NodeTypeInterface NodeType = "interface"
	NodeTypeFunction  NodeType = "function"
	NodeTypeMethod    NodeType = "method"
	NodeTypeVariable  NodeType = "variable"
	NodeTypeConstant  NodeType = "constant"

	// Architecture entities
	NodeTypeComponent NodeType = "component"
	NodeTypeService   NodeType = "service"
	NodeTypeDomain    NodeType = "domain"
	NodeTypeLayer     NodeType = "layer"

	// Infrastructure entities
	NodeTypeResource NodeType = "resource"
	NodeTypeDatabase NodeType = "database"
	NodeTypeAPI      NodeType = "api"
	NodeTypeQueue    NodeType = "queue"
	NodeTypeCache    NodeType = "cache"
)

// EdgeType represents the type of relationship between nodes
type EdgeType string

const (
	// Static relationships
	EdgeTypeImports     EdgeType = "imports"
	EdgeTypeExports     EdgeType = "exports"
	EdgeTypeCalls       EdgeType = "calls"
	EdgeTypeExtends     EdgeType = "extends"
	EdgeTypeImplements  EdgeType = "implements"
	EdgeTypeContains    EdgeType = "contains"
	EdgeTypeDependsOn   EdgeType = "depends_on"

	// Architecture relationships
	EdgeTypePartOf      EdgeType = "part_of"
	EdgeTypeBelongsTo   EdgeType = "belongs_to"
	EdgeTypeDeploysTo   EdgeType = "deploys_to"

	// Temporal relationships
	EdgeTypeCoChanged   EdgeType = "co_changed"
	EdgeTypeReplaces    EdgeType = "replaces"
	EdgeTypeEvolvesTo   EdgeType = "evolves_to"
)

// MirrorSource represents which information source contributed to a confidence score
type MirrorSource string

const (
	MirrorStatic  MirrorSource = "static"
	MirrorSocial  MirrorSource = "social"
	MirrorRuntime MirrorSource = "runtime"
	MirrorMerged  MirrorSource = "merged"
)

// Location represents the source location of a node
type Location struct {
	FilePath   string `json:"file_path"`
	StartLine  int    `json:"start_line"`
	StartCol   int    `json:"start_column"`
	EndLine    int    `json:"end_line"`
	EndCol     int    `json:"end_column"`
	GitCommit  string `json:"git_commit,omitempty"`
}

// ArchitectureMetadata contains architectural classification
type ArchitectureMetadata struct {
	Layer       string   `json:"layer"`        // ui, api, service, data, etc.
	Domain      string   `json:"domain"`       // auth, payment, user, etc.
	Component   string   `json:"component"`    // Button, AuthService, etc.
	Tags        []string `json:"tags"`
	IsPublic    bool     `json:"is_public"`    // Exported API
	IsEntryPoint bool    `json:"is_entry_point"` // Main, index, etc.
}

// MirrorContribution represents a single mirror's contribution to confidence
type MirrorContribution struct {
	Mirror   MirrorSource `json:"mirror"`
	Weight   float64      `json:"weight"`
	RawScore float64      `json:"raw_score"`
	Evidence string       `json:"evidence"`
}

// Confidence represents the confidence score for a node or edge
type Confidence struct {
	Score        float64              `json:"score"`         // 0.0 - 1.0
	Source       MirrorSource         `json:"source"`
	Contributions []MirrorContribution `json:"contributions"`
	Reasoning    string               `json:"reasoning"`     // Human-readable
}

// ChangeFrequency tracks how often a node changes
type ChangeFrequency struct {
	Changes7d   int     `json:"changes_7d"`
	Changes30d  int     `json:"changes_30d"`
	Changes90d  int     `json:"changes_90d"`
	Trend       float64 `json:"trend"`       // -1.0 to 1.0
}

// TemporalMetadata tracks historical information
type TemporalMetadata struct {
	CreatedAt       string          `json:"created_at"`
	ModifiedAt      string          `json:"modified_at"`
	CommitCount     int             `json:"commit_count"`
	Authors         []string        `json:"authors"`
	ChangeFrequency ChangeFrequency `json:"change_frequency"`
}

// RuntimeMetadata contains observed runtime information (Phase 2)
type RuntimeMetadata struct {
	CallCount24h  int     `json:"call_count_24h"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	ErrorRate     float64 `json:"error_rate"`
	IsActive      bool    `json:"is_active"`
}

// Node represents an entity in the architecture graph
type Node struct {
	ID           string               `json:"id"`
	Type         NodeType             `json:"type"`
	Name         string               `json:"name"`
	DisplayName  string               `json:"display_name"`
	Location     Location             `json:"location"`
	Architecture ArchitectureMetadata `json:"architecture"`
	Confidence   Confidence           `json:"confidence"`
	Temporal     TemporalMetadata     `json:"temporal"`
	Runtime      *RuntimeMetadata     `json:"runtime,omitempty"`
	Metadata     interface{}          `json:"metadata,omitempty"` // Language-specific
}

// Edge represents a relationship between nodes
type Edge struct {
	ID        string           `json:"id"`
	SourceID  string           `json:"source_id"`
	TargetID  string           `json:"target_id"`
	Type      EdgeType         `json:"type"`
	IsDirect  bool             `json:"is_direct"`
	Distance  int              `json:"distance"`
	Confidence Confidence      `json:"confidence"`
	Temporal  TemporalMetadata `json:"temporal"`
	Runtime   *RuntimeMetadata `json:"runtime,omitempty"`
}

// Graph represents a collection of nodes and edges
type Graph struct {
	Nodes map[string]*Node `json:"nodes"`
	Edges []*Edge          `json:"edges"`
}

// NewGraph creates a new empty graph
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[string]*Node),
		Edges: make([]*Edge, 0),
	}
}

// AddNode adds a node to the graph
func (g *Graph) AddNode(n *Node) {
	g.Nodes[n.ID] = n
}

// AddEdge adds an edge to the graph
func (g *Graph) AddEdge(e *Edge) {
	g.Edges = append(g.Edges, e)
}

// GetNode retrieves a node by ID
func (g *Graph) GetNode(id string) (*Node, bool) {
	n, ok := g.Nodes[id]
	return n, ok
}

// GetNeighbors returns all nodes connected to the given node
func (g *Graph) GetNeighbors(nodeID string) []*Node {
	var neighbors []*Node
	seen := make(map[string]bool)

	for _, edge := range g.Edges {
		if edge.SourceID == nodeID {
			if n, ok := g.Nodes[edge.TargetID]; ok && !seen[n.ID] {
				neighbors = append(neighbors, n)
				seen[n.ID] = true
			}
		} else if edge.TargetID == nodeID {
			if n, ok := g.Nodes[edge.SourceID]; ok && !seen[n.ID] {
				neighbors = append(neighbors, n)
				seen[n.ID] = true
			}
		}
	}

	return neighbors
}

// GenerateID creates a unique ID for a node based on its location
func GenerateID(filePath string, startLine int, name string) string {
	return fmt.Sprintf("%s:%d:%s", filePath, startLine, name)
}

// CalculateConfidence computes weighted confidence from contributions
func CalculateConfidence(contributions []MirrorContribution) Confidence {
	if len(contributions) == 0 {
		return Confidence{
			Score:     0,
			Source:    MirrorStatic,
			Reasoning: "No confidence contributions available",
		}
	}

	var weightedSum, totalWeight float64
	sources := make(map[MirrorSource]bool)

	for _, c := range contributions {
		weightedSum += c.RawScore * c.Weight
		totalWeight += c.Weight
		sources[c.Mirror] = true
	}

	score := weightedSum / totalWeight

	// Determine merged source
	source := MirrorStatic
	if len(sources) > 1 {
		source = MirrorMerged
	}

	return Confidence{
		Score:         score,
		Source:        source,
		Contributions: contributions,
		Reasoning:     generateReasoning(contributions, score),
	}
}

func generateReasoning(contributions []MirrorContribution, score float64) string {
	if len(contributions) == 1 {
		return fmt.Sprintf("Based on %s analysis (%.0f%% confidence)",
			contributions[0].Mirror, score*100)
	}

	var parts []string
	for _, c := range contributions {
		parts = append(parts, fmt.Sprintf("%s (%.0f%%)", c.Mirror, c.RawScore*100))
	}
	return fmt.Sprintf("Merged from %s = %.0f%% confidence",
		joinStrings(parts, ", "), score*100)
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	result := strs[0]
	for i := 1; i < len(strs)-1; i++ {
		result += sep + strs[i]
	}
	result += " and " + strs[len(strs)-1]
	return result
}

// Helper functions for temporal analysis
func (t *TemporalMetadata) IsHot() bool {
	return t.ChangeFrequency.Changes30d > 10
}

func (t *TemporalMetadata) IsStale() bool {
	modified, _ := time.Parse(time.RFC3339, t.ModifiedAt)
	return time.Since(modified) > 90*24*time.Hour
}

// File represents a source file to be parsed
type File struct {
	Path    string
	Content []byte
	Language string
}

// ParseResult contains the output of parsing a file
type ParseResult struct {
	Language     string
	Framework    string
	Nodes        []*Node
	Edges        []*Edge
	Dependencies []string // External package dependencies
	Diagnostics  []Diagnostic
}

// Diagnostic represents a parsing issue
type Diagnostic struct {
	Severity string // error, warning, info
	Message  string
	Location Location
}
