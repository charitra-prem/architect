package tui

import (
	"strings"

	"github.com/chati/architect/internal/model"
)

// Box drawing characters
const (
	boxTopLeft     = "┌"
	boxTopRight    = "┐"
	boxBottomLeft  = "└"
	boxBottomRight = "┘"
	boxHorizontal  = "─"
	boxVertical    = "│"
	arrowRight     = "───>"
	arrowDown      = "│"
	arrowTip       = "v"
	connectorDown  = "┘"
	connectorUp    = "┐"
)

// FlowDiagramConfig holds configuration for flow diagram rendering
type FlowDiagramConfig struct {
	MaxWidth       int  // Maximum terminal width
	BoxPadding     int  // Padding inside boxes
	ShowLayers     bool // Show layer badges
	MaxBoxesPerRow int  // Maximum boxes per row
}

// DefaultFlowDiagramConfig returns default configuration
func DefaultFlowDiagramConfig() FlowDiagramConfig {
	return FlowDiagramConfig{
		MaxWidth:       120,
		BoxPadding:     1,
		ShowLayers:     true,
		MaxBoxesPerRow: 4,
	}
}

// RenderFlowDiagram renders a flow as an ASCII box diagram
func RenderFlowDiagram(flow model.Flow, system *model.System, config FlowDiagramConfig) string {
	if len(flow.Steps) == 0 {
		return "  No steps defined\n"
	}

	var lines []string

	// Get component info for each step
	type stepInfo struct {
		name  string
		layer string
		desc  string
	}
	var steps []stepInfo

	for _, step := range flow.Steps {
		parts := strings.Split(step, "/")
		compName := step
		layer := "unknown"
		desc := ""

		if len(parts) == 2 {
			domain := parts[0]
			comp := parts[1]
			compName = comp

			// Look up component info
			if d, ok := system.Domains[domain]; ok {
				if c, ok := d.Components[comp]; ok {
					layer = c.Layer
					desc = c.Description
				}
			}
		}

		steps = append(steps, stepInfo{
			name:  compName,
			layer: layer,
			desc:  desc,
		})
	}

	// Calculate box widths
	maxNameLen := 0
	for _, s := range steps {
		if len(s.name) > maxNameLen {
			maxNameLen = len(s.name)
		}
	}

	// Box width = name + padding + layer badge
	boxWidth := maxNameLen + 4
	if config.ShowLayers {
		boxWidth += 12 // space for [connector]
	}
	if boxWidth < 16 {
		boxWidth = 16
	}

	// Determine boxes per row based on terminal width
	arrowLen := 4 // "───>"
	boxesPerRow := (config.MaxWidth - 4) / (boxWidth + arrowLen)
	if boxesPerRow > config.MaxBoxesPerRow {
		boxesPerRow = config.MaxBoxesPerRow
	}
	if boxesPerRow < 1 {
		boxesPerRow = 1
	}

	// Render boxes in rows
	for rowStart := 0; rowStart < len(steps); rowStart += boxesPerRow {
		rowEnd := rowStart + boxesPerRow
		if rowEnd > len(steps) {
			rowEnd = len(steps)
		}

		rowSteps := steps[rowStart:rowEnd]

		// Top line of boxes
		var topLine strings.Builder
		topLine.WriteString("  ")
		for i, _ := range rowSteps {
			topLine.WriteString(boxTopLeft)
			topLine.WriteString(strings.Repeat(boxHorizontal, boxWidth-2))
			topLine.WriteString(boxTopRight)
			if i < len(rowSteps)-1 {
				topLine.WriteString("    ") // space for arrow
			}
		}
		lines = append(lines, topLine.String())

		// Name line
		var nameLine strings.Builder
		nameLine.WriteString("  ")
		for i, s := range rowSteps {
			nameLine.WriteString(boxVertical)
			name := centerPad(s.name, boxWidth-2)
			nameLine.WriteString(name)
			nameLine.WriteString(boxVertical)
			if i < len(rowSteps)-1 {
				nameLine.WriteString(arrowRight)
			}
		}
		lines = append(lines, nameLine.String())

		// Layer line (if showing layers)
		if config.ShowLayers {
			var layerLine strings.Builder
			layerLine.WriteString("  ")
			for i, s := range rowSteps {
				layerLine.WriteString(boxVertical)
				layerBadge := "[" + s.layer + "]"
				padded := centerPad(layerBadge, boxWidth-2)
				layerLine.WriteString(padded)
				layerLine.WriteString(boxVertical)
				if i < len(rowSteps)-1 {
					layerLine.WriteString("    ")
				}
			}
			lines = append(lines, layerLine.String())
		}

		// Bottom line of boxes
		var bottomLine strings.Builder
		bottomLine.WriteString("  ")
		for i, _ := range rowSteps {
			bottomLine.WriteString(boxBottomLeft)
			bottomLine.WriteString(strings.Repeat(boxHorizontal, boxWidth-2))
			bottomLine.WriteString(boxBottomRight)
			if i < len(rowSteps)-1 {
				bottomLine.WriteString("    ")
			}
		}
		lines = append(lines, bottomLine.String())

		// Add row connector if there are more rows
		if rowEnd < len(steps) {
			// Calculate position for the down connector
			lastBoxEnd := 2 + (boxWidth+4)*(len(rowSteps)-1) + boxWidth
			midPoint := lastBoxEnd - boxWidth/2

			// Empty line with down arrow from last box
			var connectorLine1 strings.Builder
			connectorLine1.WriteString(strings.Repeat(" ", midPoint))
			connectorLine1.WriteString(arrowDown)
			lines = append(lines, connectorLine1.String())

			// Line with arrow tip
			var connectorLine2 strings.Builder
			connectorLine2.WriteString(strings.Repeat(" ", midPoint))
			connectorLine2.WriteString(arrowTip)
			lines = append(lines, connectorLine2.String())

			// Horizontal connector to start of next row
			var connectorLine3 strings.Builder
			indent := 2 + boxWidth/2
			connectorLine3.WriteString(strings.Repeat(" ", indent-1))
			connectorLine3.WriteString(boxTopLeft)
			connectorLine3.WriteString(strings.Repeat(boxHorizontal, midPoint-indent))
			connectorLine3.WriteString(connectorDown)
			lines = append(lines, connectorLine3.String())

			// Down arrow to next row
			var connectorLine4 strings.Builder
			connectorLine4.WriteString(strings.Repeat(" ", indent-1))
			connectorLine4.WriteString(arrowDown)
			lines = append(lines, connectorLine4.String())

			var connectorLine5 strings.Builder
			connectorLine5.WriteString(strings.Repeat(" ", indent-1))
			connectorLine5.WriteString(arrowTip)
			lines = append(lines, connectorLine5.String())
		}
	}

	return strings.Join(lines, "\n") + "\n"
}

// RenderCompactFlow renders a compact version of the flow
func RenderCompactFlow(flow model.Flow, system *model.System) string {
	if len(flow.Steps) == 0 {
		return "  No steps defined\n"
	}

	var lines []string

	for i, step := range flow.Steps {
		parts := strings.Split(step, "/")
		compName := step
		layer := ""

		if len(parts) == 2 {
			domain := parts[0]
			comp := parts[1]
			compName = comp

			// Look up layer
			if d, ok := system.Domains[domain]; ok {
				if c, ok := d.Components[comp]; ok {
					layer = c.Layer
				}
			}
		}

		// Build the line
		var line strings.Builder
		line.WriteString("  ")

		// Tree connector
		if i < len(flow.Steps)-1 {
			line.WriteString("├─ ")
		} else {
			line.WriteString("└─ ")
		}

		// Component name
		line.WriteString(compName)

		// Layer badge
		if layer != "" {
			line.WriteString(" [")
			line.WriteString(layer)
			line.WriteString("]")
		}

		lines = append(lines, line.String())

		// Vertical connector
		if i < len(flow.Steps)-1 {
			lines = append(lines, "  │")
		}
	}

	return strings.Join(lines, "\n") + "\n"
}

// RenderFlowSummary renders a one-line summary of the flow
func RenderFlowSummary(flow model.Flow) string {
	if len(flow.Steps) == 0 {
		return "(no steps)"
	}

	var parts []string
	for _, step := range flow.Steps {
		// Extract just the component name
		if idx := strings.LastIndex(step, "/"); idx != -1 {
			parts = append(parts, step[idx+1:])
		} else {
			parts = append(parts, step)
		}
	}

	return strings.Join(parts, " → ")
}

// centerPad centers text within a given width
func centerPad(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}
	padding := width - len(text)
	left := padding / 2
	right := padding - left
	return strings.Repeat(" ", left) + text + strings.Repeat(" ", right)
}

// leftPad left-aligns text within a given width
func leftPad(text string, width int) string {
	if len(text) >= width {
		return text[:width]
	}
	return text + strings.Repeat(" ", width-len(text))
}
