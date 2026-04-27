package graph

import (
	"math"
	"math/rand"
)

// Node represents a node in the graph
type Node struct {
	ID       string
	Label    string
	X, Y     float64
	Changed  bool
	Domain   string
	Layer    string
	VX, VY   float64 // velocity for force-directed layout
	Fixed    bool
}

// Edge represents a connection between nodes
type Edge struct {
	From   string
	To     string
	Weight int
}

// Layout represents a force-directed graph layout
type Layout struct {
	Nodes     map[string]*Node
	Edges     []Edge
	Width     float64
	Height    float64
	Iterations int
}

// LayoutConfig holds configuration for the layout algorithm
type LayoutConfig struct {
	RepulsionForce float64
	SpringLength   float64
	SpringConstant float64
	Damping        float64
	MaxDisplacement float64
}

// DefaultConfig returns a default layout configuration
func DefaultConfig() LayoutConfig {
	return LayoutConfig{
		RepulsionForce:   5000.0,
		SpringLength:     100.0,
		SpringConstant:   0.05,
		Damping:          0.9,
		MaxDisplacement:  50.0,
	}
}

// NewLayout creates a new graph layout
func NewLayout(width, height float64) *Layout {
	return &Layout{
		Nodes:      make(map[string]*Node),
		Edges:      []Edge{},
		Width:      width,
		Height:     height,
		Iterations: 100,
	}
}

// AddNode adds a node to the layout
func (l *Layout) AddNode(node *Node) {
	l.Nodes[node.ID] = node
}

// AddEdge adds an edge to the layout
func (l *Layout) AddEdge(edge Edge) {
	l.Edges = append(l.Edges, edge)
}

// InitializePositions randomly positions nodes within the canvas
func (l *Layout) InitializePositions() {
	// Use a simple grid-based initial placement to avoid total randomness
	nodeCount := len(l.Nodes)
	if nodeCount == 0 {
		return
	}

	// Calculate grid dimensions
	cols := int(math.Ceil(math.Sqrt(float64(nodeCount))))
	rows := int(math.Ceil(float64(nodeCount) / float64(cols)))

	// Calculate cell size with padding
	cellWidth := l.Width / float64(cols+1)
	cellHeight := l.Height / float64(rows+1)

	// Add some randomness within cells
	i := 0
	for _, node := range l.Nodes {
		if node.Fixed {
			continue
		}
		row := i / cols
		col := i % cols

		// Position in center of cell with some jitter
		node.X = cellWidth*float64(col+1) + (rand.Float64()-0.5)*cellWidth*0.5
		node.Y = cellHeight*float64(row+1) + (rand.Float64()-0.5)*cellHeight*0.5

		// Ensure within bounds
		node.X = math.Max(10, math.Min(l.Width-10, node.X))
		node.Y = math.Max(5, math.Min(l.Height-5, node.Y))

		i++
	}
}

// Compute performs the force-directed layout computation
func (l *Layout) Compute(config LayoutConfig) {
	if len(l.Nodes) == 0 {
		return
	}

	// Initialize positions if not already set
	allZero := true
	for _, node := range l.Nodes {
		if node.X != 0 || node.Y != 0 {
			allZero = false
			break
		}
	}
	if allZero {
		l.InitializePositions()
	}

	// Run iterations
	for iter := 0; iter < l.Iterations; iter++ {
		l.applyForces(config)
	}

	// Final fit to bounds
	l.fitToBounds()
}

// applyForces applies repulsion and attraction forces for one iteration
func (l *Layout) applyForces(config LayoutConfig) {
	// Initialize force accumulators
	forces := make(map[string]struct{ FX, FY float64 })
	for id := range l.Nodes {
		forces[id] = struct{ FX, FY float64 }{0, 0}
	}

	// Apply repulsion between all node pairs (Coulomb's law)
	nodeList := make([]*Node, 0, len(l.Nodes))
	for _, node := range l.Nodes {
		nodeList = append(nodeList, node)
	}

	for i := 0; i < len(nodeList); i++ {
		for j := i + 1; j < len(nodeList); j++ {
			n1, n2 := nodeList[i], nodeList[j]
			dx := n1.X - n2.X
			dy := n1.Y - n2.Y
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < 1 {
				dist = 1
			}

			// Repulsion force (inverse square law)
			force := config.RepulsionForce / (dist * dist)
			if force > config.MaxDisplacement {
				force = config.MaxDisplacement
			}

			fx := (dx / dist) * force
			fy := (dy / dist) * force

			f1 := forces[n1.ID]
			f1.FX += fx
			f1.FY += fy
			forces[n1.ID] = f1

			f2 := forces[n2.ID]
			f2.FX -= fx
			f2.FY -= fy
			forces[n2.ID] = f2
		}
	}

	// Apply attraction along edges (Hooke's law)
	for _, edge := range l.Edges {
		n1, ok1 := l.Nodes[edge.From]
		n2, ok2 := l.Nodes[edge.To]
		if !ok1 || !ok2 {
			continue
		}

		dx := n2.X - n1.X
		dy := n2.Y - n1.Y
		dist := math.Sqrt(dx*dx + dy*dy)

		if dist < 1 {
			dist = 1
		}

		// Spring force with weight affecting strength
		springLength := config.SpringLength
		if edge.Weight > 1 {
			springLength = springLength * (1.0 - float64(edge.Weight)*0.1)
			if springLength < 30 {
				springLength = 30
			}
		}

		force := (dist - springLength) * config.SpringConstant
		if edge.Weight > 0 {
			force *= float64(edge.Weight)
		}

		fx := (dx / dist) * force
		fy := (dy / dist) * force

		f1 := forces[n1.ID]
		f1.FX += fx
		f1.FY += fy
		forces[n1.ID] = f1

		f2 := forces[n2.ID]
		f2.FX -= fx
		f2.FY -= fy
		forces[n2.ID] = f2
	}

	// Apply forces to update positions
	for id, node := range l.Nodes {
		if node.Fixed {
			continue
		}

		force := forces[id]

		// Update velocity with damping
		node.VX = (node.VX + force.FX) * config.Damping
		node.VY = (node.VY + force.FY) * config.Damping

		// Limit velocity
		maxVel := config.MaxDisplacement
		vel := math.Sqrt(node.VX*node.VX + node.VY*node.VY)
		if vel > maxVel {
			node.VX = (node.VX / vel) * maxVel
			node.VY = (node.VY / vel) * maxVel
		}

		// Update position
		node.X += node.VX
		node.Y += node.VY

		// Keep within bounds with soft constraint
		margin := 10.0
		if node.X < margin {
			node.X = margin
			node.VX *= -0.5
		}
		if node.X > l.Width-margin {
			node.X = l.Width - margin
			node.VX *= -0.5
		}
		if node.Y < margin {
			node.Y = margin
			node.VY *= -0.5
		}
		if node.Y > l.Height-margin {
			node.Y = l.Height - margin
			node.VY *= -0.5
		}
	}
}

// fitToBounds scales the layout to fit within bounds while preserving aspect ratio
func (l *Layout) fitToBounds() {
	if len(l.Nodes) == 0 {
		return
	}

	// Find bounds
	minX, minY := l.Width, l.Height
	maxX, maxY := 0.0, 0.0

	for _, node := range l.Nodes {
		if node.X < minX {
			minX = node.X
		}
		if node.X > maxX {
			maxX = node.X
		}
		if node.Y < minY {
			minY = node.Y
		}
		if node.Y > maxY {
			maxY = node.Y
		}
	}

	// Calculate scale factor
	padding := 15.0
	availableWidth := l.Width - 2*padding
	availableHeight := l.Height - 2*padding

	currentWidth := maxX - minX
	currentHeight := maxY - minY

	if currentWidth == 0 || currentHeight == 0 {
		return
	}

	scaleX := availableWidth / currentWidth
	scaleY := availableHeight / currentHeight

	// Use smaller scale to preserve aspect ratio
	scale := scaleX
	if scaleY < scale {
		scale = scaleY
	}

	// Limit max scale to avoid spreading small graphs too much
	if scale > 2.0 {
		scale = 2.0
	}

	// Apply scaling centered in the canvas
	centerX := (minX + maxX) / 2
	centerY := (minY + maxY) / 2
	targetCenterX := l.Width / 2
	targetCenterY := l.Height / 2

	for _, node := range l.Nodes {
		node.X = targetCenterX + (node.X-centerX)*scale
		node.Y = targetCenterY + (node.Y-centerY)*scale
	}
}

// GetNode retrieves a node by ID
func (l *Layout) GetNode(id string) (*Node, bool) {
	node, ok := l.Nodes[id]
	return node, ok
}

// GetNodes returns all nodes as a slice
func (l *Layout) GetNodes() []*Node {
	result := make([]*Node, 0, len(l.Nodes))
	for _, node := range l.Nodes {
		result = append(result, node)
	}
	return result
}

// GetEdges returns all edges
func (l *Layout) GetEdges() []Edge {
	return l.Edges
}
