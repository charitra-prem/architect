package radial

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/analysis"
)

// RenderOptions controls the appearance of the radial render
type RenderOptions struct {
	Width        int
	Height       int
	ShowDistance bool
	Compact      bool
}

// DefaultOptions returns default render options
func DefaultOptions() RenderOptions {
	return RenderOptions{
		Width:        80,
		Height:       24,
		ShowDistance: true,
		Compact:      false,
	}
}

// Node represents a node in the radial tree
type Node struct {
	ID       string
	Label    string
	Distance int
	Level    analysis.ImpactLevel
	Domain   string
	Reason   string
}

// RadialLayout represents the layout of nodes in concentric circles
type RadialLayout struct {
	Center  Node
	Rings   map[int][]Node // Distance -> nodes
	MaxRing int
}

// BuildRadialLayout creates a radial layout from an impact result
func BuildRadialLayout(result *analysis.ImpactResult) *RadialLayout {
	layout := &RadialLayout{
		Rings: make(map[int][]Node),
	}

	// Set center node
	layout.Center = Node{
		ID:       result.SourceComponent,
		Label:    getShortName(result.SourceComponent),
		Distance: 0,
		Level:    analysis.ImpactCritical, // Source is always critical
		Domain:   result.SourceDomain,
		Reason:   "SOURCE",
	}

	// Group by distance
	for _, comp := range result.AffectedComponents {
		node := Node{
			ID:       comp.ID,
			Label:    getShortName(comp.ID),
			Distance: comp.Distance,
			Level:    comp.Level,
			Domain:   comp.Domain,
			Reason:   getPrimaryReason(comp.Reasons),
		}
		layout.Rings[comp.Distance] = append(layout.Rings[comp.Distance], node)
		if comp.Distance > layout.MaxRing {
			layout.MaxRing = comp.Distance
		}
	}

	return layout
}

// RenderConcentric renders the layout as concentric circles
func RenderConcentric(result *analysis.ImpactResult, opts RenderOptions) string {
	if result == nil || len(result.AffectedComponents) == 0 {
		return renderEmptyState(opts)
	}

	layout := BuildRadialLayout(result)
	var b strings.Builder

	// Title
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))
	b.WriteString(titleStyle.Render("Blast Radius Visualization"))
	b.WriteString("\n\n")

	// Render center
	centerStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("196")).
		Padding(0, 1).
		Align(lipgloss.Center)

	centerLine := fmt.Sprintf(" %s ", layout.Center.Label)
	if len(centerLine) < 20 {
		centerLine = fmt.Sprintf(" %s [SOURCE] ", layout.Center.Label)
	}

	// Build concentric view
	lines := renderRings(layout, opts)

	// Center the center node in the middle line
	centerIdx := len(lines) / 2
	if centerIdx >= 0 && centerIdx < len(lines) {
		centerStr := centerStyle.Render(centerLine)
		centerWidth := lipgloss.Width(centerStr)
		lineWidth := opts.Width
		padding := (lineWidth - centerWidth) / 2
		if padding < 0 {
			padding = 0
		}
		lines[centerIdx] = strings.Repeat(" ", padding) + centerStr
	}

	for _, line := range lines {
		b.WriteString(line)
		b.WriteString("\n")
	}

	return b.String()
}

// RenderTree renders the layout as a tree structure
func RenderTree(result *analysis.ImpactResult, opts RenderOptions) string {
	if result == nil || len(result.AffectedComponents) == 0 {
		return renderEmptyState(opts)
	}

	var b strings.Builder

	// Title
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))
	b.WriteString(titleStyle.Render("Impact Tree"))
	b.WriteString("\n\n")

	// Group by distance
	byDistance := result.GroupByDistance()

	// Render source
	sourceStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("196"))
	b.WriteString(sourceStyle.Render("● " + result.SourceComponent))
	b.WriteString(" [SOURCE]\n")

	// Render each ring
	for dist := 1; dist <= result.MaxDepth; dist++ {
		components, ok := byDistance[dist]
		if !ok {
			continue
		}

		b.WriteString(fmt.Sprintf("\n%s\n", strings.Repeat("─", 40)))
		b.WriteString(fmt.Sprintf("Distance %d:\n", dist))

		for _, comp := range components {
			levelColor := comp.Level.Color()
			compStyle := lipgloss.NewStyle().
				Foreground(lipgloss.Color(levelColor))

			prefix := strings.Repeat("  ", dist) + "└─ ● "
			b.WriteString(compStyle.Render(prefix + comp.ID))

			if opts.ShowDistance {
				levelStr := fmt.Sprintf(" [%s]", comp.Level.String())
				b.WriteString(levelStyle(comp.Level).Render(levelStr))
			}

			if comp.Reasons != nil && len(comp.Reasons) > 0 {
				b.WriteString(fmt.Sprintf(" - %s", getPrimaryReason(comp.Reasons)))
			}
			b.WriteString("\n")
		}
	}

	return b.String()
}

// RenderRipple renders a ripple/flow diagram showing impact spread
func RenderRipple(result *analysis.ImpactResult, opts RenderOptions) string {
	if result == nil || len(result.AffectedComponents) == 0 {
		return renderEmptyState(opts)
	}

	var b strings.Builder

	// Title
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("99"))
	b.WriteString(titleStyle.Render("Impact Ripple"))
	b.WriteString("\n\n")

	// Calculate layout
	byDistance := result.GroupByDistance()

	// Render source at top
	sourceStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("196")).
		Padding(0, 2).
		Align(lipgloss.Center)

	sourceBox := sourceStyle.Render(fmt.Sprintf(" %s ", getShortName(result.SourceComponent)))
	b.WriteString(centerString(sourceBox, opts.Width))
	b.WriteString("\n")

	// Down arrow
	arrowStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	b.WriteString(centerString(arrowStyle.Render("▼▼▼ IMPACT FLOW ▼▼▼"), opts.Width))
	b.WriteString("\n\n")

	// Render rings
	for dist := 1; dist <= result.MaxDepth; dist++ {
		components, ok := byDistance[dist]
		if !ok || len(components) == 0 {
			continue
		}

		// Ring header
		ringHeader := fmt.Sprintf("─ Distance %d ", dist)
		ringHeader += strings.Repeat("─", opts.Width-len(ringHeader))
		headerStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
		b.WriteString(headerStyle.Render(ringHeader))
		b.WriteString("\n")

		// Render components in this ring
		if opts.Compact && len(components) > 3 {
			// Show first 3 and summary
			for i := 0; i < 3 && i < len(components); i++ {
				b.WriteString(renderComponentLine(components[i], opts))
				b.WriteString("\n")
			}
			more := len(components) - 3
			if more > 0 {
				moreStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
				b.WriteString(moreStyle.Render(fmt.Sprintf("  ... and %d more components\n", more)))
			}
		} else {
			for _, comp := range components {
				b.WriteString(renderComponentLine(comp, opts))
				b.WriteString("\n")
			}
		}
		b.WriteString("\n")
	}

	return b.String()
}

// RenderCompact creates a compact summary view
func RenderCompact(result *analysis.ImpactResult, width int) string {
	if result == nil {
		return "No impact analysis"
	}

	var b strings.Builder

	// Source component
	sourceStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("196"))
	b.WriteString("Source: ")
	b.WriteString(sourceStyle.Render(result.SourceComponent))
	b.WriteString("\n")

	// Risk score bar
	riskLevel := analysis.GetImpactLevelForScore(result.RiskScore)
	riskColor := riskLevel.Color()

	barWidth := 30
	filled := (result.RiskScore * barWidth) / 100
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)

	b.WriteString("Risk:   ")
	riskStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(riskColor)).Bold(true)
	b.WriteString(riskStyle.Render(fmt.Sprintf("%d/100", result.RiskScore)))
	b.WriteString(" ")
	b.WriteString(bar)
	b.WriteString(" ")
	b.WriteString(riskStyle.Render(riskLevel.String()))
	b.WriteString("\n")

	// Component counts
	b.WriteString(fmt.Sprintf("Impact: %d direct, %d transitive dependencies\n",
		result.DirectCount, result.TransitiveCount))

	return b.String()
}

// Helper functions

func renderRings(layout *RadialLayout, opts RenderOptions) []string {
	lines := make([]string, opts.Height)
	for i := range lines {
		lines[i] = strings.Repeat(" ", opts.Width)
	}

	// This is a simplified rendering - a full implementation would
	// calculate positions on concentric circles
	centerY := opts.Height / 2

	// Render each ring
	for dist := 1; dist <= layout.MaxRing; dist++ {
		nodes, ok := layout.Rings[dist]
		if !ok {
			continue
		}

		// Simple horizontal layout per ring
		y := centerY - (layout.MaxRing-dist)*2
		if y < 2 {
			y = 2
		}

		// Distribute nodes horizontally
		if len(nodes) == 0 {
			continue
		}

		nodeSpacing := opts.Width / (len(nodes) + 1)
		if nodeSpacing < 15 {
			nodeSpacing = 15
		}

		for i, node := range nodes {
			x := (i + 1) * nodeSpacing
			if x > opts.Width-10 {
				x = opts.Width - 10
			}

			nodeStr := renderNode(node, opts.Compact)
			if y >= 0 && y < len(lines) {
				line := lines[y]
				if x < len(line) {
					lines[y] = line[:x] + nodeStr + line[min(x+len(nodeStr), len(line)):]
				}
			}
		}
	}

	return lines
}

func renderNode(node Node, compact bool) string {
	color := node.Level.Color()
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Bold(true)

	symbol := "●"
	if node.Distance > 1 {
		symbol = "○"
	}

	label := node.Label
	if len(label) > 12 {
		label = label[:10] + ".."
	}

	if compact {
		return style.Render(symbol + " " + label)
	}

	return style.Render(fmt.Sprintf("%s %s", symbol, label))
}

func renderComponentLine(comp analysis.AffectedComponent, opts RenderOptions) string {
	var b strings.Builder

	color := comp.Level.Color()
	style := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	nameStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(color))

	// Indent based on distance
	indent := strings.Repeat("  ", comp.Distance)
	b.WriteString(indent)

	// Symbol
	symbol := "●"
	if comp.Distance > 1 {
		symbol = "○"
	}
	b.WriteString(style.Render(symbol + " "))

	// Component name
	b.WriteString(nameStyle.Render(comp.ID))

	// Impact level
	if opts.ShowDistance {
		levelStr := fmt.Sprintf(" [%s]", comp.Level.String())
		b.WriteString(style.Render(levelStr))
	}

	// Reason
	if len(comp.Reasons) > 0 {
		reason := getPrimaryReason(comp.Reasons)
		if len(reason) > 20 {
			reason = reason[:17] + "..."
		}
		descStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
		b.WriteString(descStyle.Render(fmt.Sprintf(" - %s", reason)))
	}

	return b.String()
}

func renderEmptyState(opts RenderOptions) string {
	var b strings.Builder

	b.WriteString("No impact to visualize.\n")
	b.WriteString("Select a component with dependencies to see blast radius.\n")

	return b.String()
}

func getShortName(fullName string) string {
	parts := strings.Split(fullName, "/")
	if len(parts) > 1 {
		return parts[len(parts)-1]
	}
	return fullName
}

func getPrimaryReason(reasons []string) string {
	if len(reasons) == 0 {
		return ""
	}
	return reasons[0]
}

func centerString(s string, width int) string {
	sWidth := lipgloss.Width(s)
	if sWidth >= width {
		return s
	}
	padding := (width - sWidth) / 2
	return strings.Repeat(" ", padding) + s
}

func levelStyle(level analysis.ImpactLevel) lipgloss.Style {
	return lipgloss.NewStyle().Foreground(lipgloss.Color(level.Color()))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// RenderLegend renders a legend for impact levels
func RenderLegend() string {
	var b strings.Builder

	b.WriteString("Impact Levels: ")

	levels := []analysis.ImpactLevel{
		analysis.ImpactLow,
		analysis.ImpactMedium,
		analysis.ImpactHigh,
		analysis.ImpactCritical,
	}

	for i, level := range levels {
		if i > 0 {
			b.WriteString(" | ")
		}
		style := lipgloss.NewStyle().
			Foreground(lipgloss.Color(level.Color())).
			Bold(true)
		b.WriteString(style.Render("● " + level.String()))
	}

	return b.String()
}
