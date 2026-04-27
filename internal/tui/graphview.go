package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chati/architect/internal/tui/graph"
)

// GraphViewState holds the state for the graph view
type GraphViewState struct {
	nodes       []*GraphNode
	edges       []GraphEdge
	selected    int
	zoomLevel   int
	panX, panY  int
	initialized bool
}

// GraphNode represents a node in the graph view
type GraphNode struct {
	ID       string
	Label    string
	X, Y     int
	Changed  bool
	Domain   string
}

// GraphEdge represents an edge in the graph view
type GraphEdge struct {
	From   string
	To     string
	Weight int
}

// initGraphView initializes the graph view state
func (m *Model) initGraphView() {
	if m.graphView.initialized {
		return
	}

	m.graphView.nodes = []*GraphNode{}
	m.graphView.edges = []GraphEdge{}
	m.graphView.selected = 0
	m.graphView.zoomLevel = 0
	m.graphView.panX = 0
	m.graphView.panY = 0

	if m.system == nil {
		return
	}

	// Build changed components set from diff
	changedComponents := make(map[string]bool)
	if m.diff != nil {
		for _, change := range m.diff.Changes {
			if change.Domain != "" && change.Component != "" {
				key := change.Domain + "/" + change.Component
				changedComponents[key] = true
			}
		}
	}

	// Collect all components as nodes
	nodeIndex := 0
	for domainName, domain := range m.system.Domains {
		// Sort components for consistent ordering
		compNames := make([]string, 0, len(domain.Components))
		for name := range domain.Components {
			compNames = append(compNames, name)
		}
		sort.Strings(compNames)

		for _, compName := range compNames {
			fullName := domainName + "/" + compName
			node := &GraphNode{
				ID:      fullName,
				Label:   compName,
				Domain:  domainName,
				Changed: changedComponents[fullName],
				X:       nodeIndex % 10, // Will be replaced by layout
				Y:       nodeIndex / 10,
			}
			m.graphView.nodes = append(m.graphView.nodes, node)
			nodeIndex++
		}
	}

	// Build edges from component dependencies
	edgeMap := make(map[string]GraphEdge)
	for domainName, domain := range m.system.Domains {
		for compName, comp := range domain.Components {
			from := domainName + "/" + compName
			for _, dep := range comp.DependsOn {
				// Dependency can be "domain/component" or "component"
				to := dep
				if !strings.Contains(dep, "/") {
					// Same domain dependency
					to = domainName + "/" + dep
				}

				// Create edge key for deduplication
				edgeKey := from + "->" + to
				if existing, ok := edgeMap[edgeKey]; ok {
					existing.Weight++
					edgeMap[edgeKey] = existing
				} else {
					edgeMap[edgeKey] = GraphEdge{
						From:   from,
						To:     to,
						Weight: 1,
					}
				}
			}
		}
	}

	// Convert edge map to slice
	for _, edge := range edgeMap {
		// Only include edges where both nodes exist
		if m.graphView.hasNode(edge.From) && m.graphView.hasNode(edge.To) {
			m.graphView.edges = append(m.graphView.edges, edge)
		}
	}

	// Sort edges for consistent rendering
	sort.Slice(m.graphView.edges, func(i, j int) bool {
		if m.graphView.edges[i].From == m.graphView.edges[j].From {
			return m.graphView.edges[i].To < m.graphView.edges[j].To
		}
		return m.graphView.edges[i].From < m.graphView.edges[j].From
	})

	m.graphView.initialized = true

	// Compute initial layout
	m.computeGraphLayout()
}

// hasNode checks if a node with the given ID exists
func (gvs *GraphViewState) hasNode(id string) bool {
	for _, node := range gvs.nodes {
		if node.ID == id {
			return true
		}
	}
	return false
}

// computeGraphLayout runs the force-directed layout algorithm
func (m *Model) computeGraphLayout() {
	if !m.graphView.initialized || len(m.graphView.nodes) == 0 {
		return
	}

	// Calculate available space
	canvasWidth := float64(m.width)
	canvasHeight := float64(m.height - 6) // Reserve space for header/footer

	if canvasWidth < 50 {
		canvasWidth = 80
	}
	if canvasHeight < 20 {
		canvasHeight = 24
	}

	// Apply zoom level
	zoomFactor := 1.0 + float64(m.graphView.zoomLevel)*0.2
	canvasWidth *= zoomFactor
	canvasHeight *= zoomFactor

	// Create layout
	layout := graph.NewLayout(canvasWidth, canvasHeight)

	// Add nodes
	nodeMap := make(map[string]*graph.Node)
	for _, node := range m.graphView.nodes {
		gNode := &graph.Node{
			ID:      node.ID,
			Label:   node.Label,
			X:       float64(node.X),
			Y:       float64(node.Y),
			Changed: node.Changed,
			Domain:  node.Domain,
		}
		layout.AddNode(gNode)
		nodeMap[node.ID] = gNode
	}

	// Add edges
	for _, edge := range m.graphView.edges {
		layout.AddEdge(graph.Edge{
			From:   edge.From,
			To:     edge.To,
			Weight: edge.Weight,
		})
	}

	// Compute layout
	config := graph.DefaultConfig()
	layout.Compute(config)

	// Update node positions
	for _, node := range m.graphView.nodes {
		if gNode, ok := nodeMap[node.ID]; ok {
			node.X = int(gNode.X) + m.graphView.panX
			node.Y = int(gNode.Y) + m.graphView.panY
		}
	}
}

// renderGraphView renders the graph topology view
func renderGraphView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Graph Topology View"))
	b.WriteString("\n\n")

	if m.system == nil {
		b.WriteString("No system data\n")
		return b.String()
	}

	if len(m.system.Domains) == 0 {
		b.WriteString("No domains defined\n")
		return b.String()
	}

	// Initialize graph view if needed
	if !m.graphView.initialized {
		m.initGraphView()
	}

	// Recompute layout if needed (on resize)
	if m.graphView.initialized && len(m.graphView.nodes) > 0 {
		m.computeGraphLayout()
	}

	// Stats
	changedCount := 0
	for _, node := range m.graphView.nodes {
		if node.Changed {
			changedCount++
		}
	}

	b.WriteString(statsStyle.Render(fmt.Sprintf(
		"%d nodes  •  %d edges  •  %d changed",
		len(m.graphView.nodes), len(m.graphView.edges), changedCount,
	)))
	b.WriteString("\n")
	b.WriteString(descStyle.Render("Components and their dependencies"))
	b.WriteString("\n\n")

	// Render the graph
	graphOutput := m.renderGraphCanvas()
	b.WriteString(graphOutput)

	b.WriteString("\n")

	// Legend
	b.WriteString(descStyle.Render("Legend: "))
	b.WriteString(domainStyle.Render("┌──────┐"))
	b.WriteString(" ")
	b.WriteString(additionStyle.Render("┌──────┐"))
	b.WriteString(" changed ")
	b.WriteString(cursorStyle.Render("┌──────┐"))
	b.WriteString(" selected")
	b.WriteString("\n")

	// Footer
	b.WriteString(footerStyle.Render("arrows navigate  •  +/- zoom  •  g/6 graph  •  q quit"))

	return b.String()
}

// renderGraphCanvas renders the ASCII graph canvas
func (m *Model) renderGraphCanvas() string {
	if len(m.graphView.nodes) == 0 {
		return "No nodes to display"
	}

	// Calculate canvas dimensions
	canvasWidth := m.width - 4
	canvasHeight := m.height - 12

	if canvasWidth < 40 {
		canvasWidth = 76
	}
	if canvasHeight < 10 {
		canvasHeight = 15
	}

	// Create canvas
	canvas := graph.NewASCIICanvas(canvasWidth, canvasHeight)

	// Find bounds for scaling
	minX, minY := 1000000, 1000000
	maxX, maxY := -1000000, -1000000
	for _, node := range m.graphView.nodes {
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

	// Add padding
	minX -= 10
	minY -= 3
	maxX += 10
	maxY += 3

	// Scale function
	scaleX := func(x int) int {
		if maxX == minX {
			return canvasWidth / 2
		}
		return 2 + (x-minX)*(canvasWidth-4)/(maxX-minX)
	}
	scaleY := func(y int) int {
		if maxY == minY {
			return canvasHeight / 2
		}
		return 1 + (y-minY)*(canvasHeight-2)/(maxY-minY)
	}

	// Draw edges first (so they appear behind nodes)
	for _, edge := range m.graphView.edges {
		fromNode := m.graphView.findNode(edge.From)
		toNode := m.graphView.findNode(edge.To)
		if fromNode == nil || toNode == nil {
			continue
		}

		fromX := scaleX(fromNode.X)
		fromY := scaleY(fromNode.Y)
		toX := scaleX(toNode.X)
		toY := scaleY(toNode.Y)

		// Edge color based on whether connected nodes are changed
		edgeColor := ""
		if fromNode.Changed || toNode.Changed {
			edgeColor = "\033[32m" // Green for changed connections
		}

		canvas.DrawEdge(fromX, fromY, toX, toY, edge.Weight, edgeColor)
	}

	// Draw nodes
	for i, node := range m.graphView.nodes {
		x := scaleX(node.X)
		y := scaleY(node.Y)

		// Skip if out of bounds
		if x < 0 || x >= canvasWidth || y < 0 || y >= canvasHeight {
			continue
		}

		selected := i == m.graphView.selected

		// Determine color
		color := graph.GetDomainColor(node.Domain)
		if node.Changed {
			color = "\033[32m" // Green for changed
		}
		if selected {
			color = "\033[7m" // Reverse video for selection
		}

		canvas.DrawNode(x, y, node.Label, selected, node.Changed, color)
	}

	return canvas.Render()
}

// findNode finds a node by ID
func (gvs *GraphViewState) findNode(id string) *GraphNode {
	for _, node := range gvs.nodes {
		if node.ID == id {
			return node
		}
	}
	return nil
}

// moveGraphCursor moves the cursor in the graph view
func (m *Model) moveGraphCursor(direction string) Model {
	if !m.graphView.initialized || len(m.graphView.nodes) == 0 {
		return *m
	}

	currentNode := m.graphView.nodes[m.graphView.selected]
	var bestIndex int = -1
	var bestDist float64 = 1000000

	for i, node := range m.graphView.nodes {
		if i == m.graphView.selected {
			continue
		}

		dx := float64(node.X - currentNode.X)
		dy := float64(node.Y - currentNode.Y)
		dist := dx*dx + dy*dy

		switch direction {
		case "up":
			if dy < 0 && abs(node.X-currentNode.X) < abs(node.Y-currentNode.Y)*2 {
				if dist < bestDist {
					bestDist = dist
					bestIndex = i
				}
			}
		case "down":
			if dy > 0 && abs(node.X-currentNode.X) < abs(node.Y-currentNode.Y)*2 {
				if dist < bestDist {
					bestDist = dist
					bestIndex = i
				}
			}
		case "left":
			if dx < 0 && abs(node.Y-currentNode.Y) < abs(node.X-currentNode.X)*2 {
				if dist < bestDist {
					bestDist = dist
					bestIndex = i
				}
			}
		case "right":
			if dx > 0 && abs(node.Y-currentNode.Y) < abs(node.X-currentNode.X)*2 {
				if dist < bestDist {
					bestDist = dist
					bestIndex = i
				}
			}
		}
	}

	if bestIndex >= 0 {
		m.graphView.selected = bestIndex
	}

	return *m
}

// zoomGraph zooms in or out
func (m *Model) zoomGraph(in bool) Model {
	if in {
		if m.graphView.zoomLevel < 3 {
			m.graphView.zoomLevel++
		}
	} else {
		if m.graphView.zoomLevel > -2 {
			m.graphView.zoomLevel--
		}
	}
	m.computeGraphLayout()
	return *m
}


