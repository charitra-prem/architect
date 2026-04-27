package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/analysis"
	"github.com/chati/architect/internal/tui/radial"
)

// BlastRadiusViewMode represents the different visualizations for blast radius
type BlastRadiusViewMode int

const (
	BlastViewRipple BlastRadiusViewMode = iota
	BlastViewTree
	BlastViewCompact
)

// BlastRadiusModel holds the state for the blast radius view
type BlastRadiusModel struct {
	Result        *analysis.ImpactResult
	Analyzer      *analysis.ImpactAnalyzer
	ViewMode      BlastRadiusViewMode
	MaxDepth      int
	SelectedIdx   int
	ScrollOffset  int
}

// NewBlastRadiusModel creates a new blast radius model
func NewBlastRadiusModel(analyzer *analysis.ImpactAnalyzer) *BlastRadiusModel {
	return &BlastRadiusModel{
		Analyzer: analyzer,
		ViewMode: BlastViewRipple,
		MaxDepth: 3,
	}
}

// SetResult sets the impact result to display
func (b *BlastRadiusModel) SetResult(result *analysis.ImpactResult) {
	b.Result = result
	b.SelectedIdx = 0
	b.ScrollOffset = 0
}

// SetSourceComponent analyzes and sets the source component
func (b *BlastRadiusModel) SetSourceComponent(component string) error {
	if b.Analyzer == nil {
		return fmt.Errorf("analyzer not initialized")
	}

	result, err := b.Analyzer.AnalyzeComponentImpact(component, b.MaxDepth)
	if err != nil {
		return err
	}

	b.SetResult(result)
	return nil
}

// AnalyzeDiff analyzes a git diff and sets the result
func (b *BlastRadiusModel) AnalyzeDiff(diffResult interface{}) error {
	if b.Analyzer == nil {
		return fmt.Errorf("analyzer not initialized")
	}

	// This would need to be integrated with the actual git.DiffResult type
	// For now, it's a placeholder
	return nil
}

// CycleViewMode cycles through the available view modes
func (b *BlastRadiusModel) CycleViewMode() {
	switch b.ViewMode {
	case BlastViewRipple:
		b.ViewMode = BlastViewTree
	case BlastViewTree:
		b.ViewMode = BlastViewCompact
	case BlastViewCompact:
		b.ViewMode = BlastViewRipple
	}
}

// SetDepth sets the maximum depth for impact analysis
func (b *BlastRadiusModel) SetDepth(depth int) {
	if depth < 1 {
		depth = 1
	}
	if depth > 5 {
		depth = 5
	}
	b.MaxDepth = depth
	
	// Re-analyze with new depth if we have a source
	if b.Result != nil && b.Result.SourceComponent != "" {
		b.SetSourceComponent(b.Result.SourceComponent)
	}
}

// MoveCursor moves the selection cursor
func (b *BlastRadiusModel) MoveCursor(direction int) {
	if b.Result == nil || len(b.Result.AffectedComponents) == 0 {
		return
	}

	newIdx := b.SelectedIdx + direction
	if newIdx < 0 {
		newIdx = 0
	}
	if newIdx >= len(b.Result.AffectedComponents) {
		newIdx = len(b.Result.AffectedComponents) - 1
	}
	b.SelectedIdx = newIdx
}

// GetSelectedComponent returns the currently selected component
func (b *BlastRadiusModel) GetSelectedComponent() *analysis.AffectedComponent {
	if b.Result == nil || b.SelectedIdx >= len(b.Result.AffectedComponents) {
		return nil
	}
	return &b.Result.AffectedComponents[b.SelectedIdx]
}

// Styles for blast radius view
var (
	blastTitleStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("105")).
		MarginBottom(1)

	blastHeaderStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("99"))

	blastSectionStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("117"))

	blastRiskCriticalStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("196")).
		Padding(0, 1)

	blastRiskHighStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("208")).
		Padding(0, 1)

	blastRiskMediumStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("0")).
		Background(lipgloss.Color("220")).
		Padding(0, 1)

	blastRiskLowStyle = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("255")).
		Background(lipgloss.Color("120")).
		Padding(0, 1)

	blastComponentStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	blastSelectedStyle = lipgloss.NewStyle().
		Background(lipgloss.Color("240")).
		Foreground(lipgloss.Color("255"))

	blastDescStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("245")).
		Italic(true)

	blastFooterStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Italic(true).
		MarginTop(1)
)

// Render returns the rendered blast radius view
func (b *BlastRadiusModel) Render(width, height int) string {
	if b.Result == nil {
		return b.renderEmpty(width, height)
	}

	var sb strings.Builder

	// Title
	sourceName := b.Result.SourceComponent
	if sourceName == "" {
		sourceName = "Unknown"
	}
	sb.WriteString(blastTitleStyle.Render(fmt.Sprintf("Blast Radius: %s", sourceName)))
	sb.WriteString("\n\n")

	// Risk score section
	sb.WriteString(b.renderRiskScore(width))
	sb.WriteString("\n")

	// Risk factors
	if len(b.Result.RiskFactors) > 0 {
		sb.WriteString(b.renderRiskFactors(width))
		sb.WriteString("\n")
	}

	// Visualization based on mode
	switch b.ViewMode {
	case BlastViewRipple:
		opts := radial.RenderOptions{
			Width:        width - 4,
			Height:       min(15, height-15),
			ShowDistance: true,
			Compact:      true,
		}
		sb.WriteString(radial.RenderRipple(b.Result, opts))
	case BlastViewTree:
		opts := radial.RenderOptions{
			Width:        width - 4,
			Height:       min(20, height-15),
			ShowDistance: true,
			Compact:      false,
		}
		sb.WriteString(radial.RenderTree(b.Result, opts))
	case BlastViewCompact:
		sb.WriteString(radial.RenderCompact(b.Result, width-4))
	}

	sb.WriteString("\n")

	// Component list
	sb.WriteString(b.renderComponentList(width, height-20))

	// Legend
	sb.WriteString("\n")
	sb.WriteString(radial.RenderLegend())

	// Footer
	sb.WriteString("\n")
	viewModeStr := "ripple"
	switch b.ViewMode {
	case BlastViewTree:
		viewModeStr = "tree"
	case BlastViewCompact:
		viewModeStr = "compact"
	}
	footer := fmt.Sprintf("[v] %s view  [1-5] depth:%d  [↑↓] navigate  [r] refresh  [c] claude  [q] quit",
		viewModeStr, b.MaxDepth)
	sb.WriteString(blastFooterStyle.Render(footer))

	return sb.String()
}

func (b *BlastRadiusModel) renderEmpty(width, height int) string {
	var sb strings.Builder

	sb.WriteString(blastTitleStyle.Render("Blast Radius Analysis"))
	sb.WriteString("\n\n")
	sb.WriteString("No component selected.\n\n")
	sb.WriteString(blastDescStyle.Render("Select a component from the diff or domain view\n"))
	sb.WriteString(blastDescStyle.Render("and press 'b' to analyze its blast radius.\n"))

	return sb.String()
}

func (b *BlastRadiusModel) renderRiskScore(width int) string {
	var sb strings.Builder

	// Score bar
	barWidth := 40
	if width < 60 {
		barWidth = width - 20
	}
	filled := (b.Result.RiskScore * barWidth) / 100
	
	var bar strings.Builder
	bar.WriteString("[")
	for i := 0; i < barWidth; i++ {
		if i < filled {
			bar.WriteString("█")
		} else {
			bar.WriteString("░")
		}
	}
	bar.WriteString("]")

	// Risk level styling
	level := analysis.GetImpactLevelForScore(b.Result.RiskScore)
	var riskBadge string
	switch level {
	case analysis.ImpactCritical:
		riskBadge = blastRiskCriticalStyle.Render(fmt.Sprintf(" %s ", level.String()))
	case analysis.ImpactHigh:
		riskBadge = blastRiskHighStyle.Render(fmt.Sprintf(" %s ", level.String()))
	case analysis.ImpactMedium:
		riskBadge = blastRiskMediumStyle.Render(fmt.Sprintf(" %s ", level.String()))
	default:
		riskBadge = blastRiskLowStyle.Render(fmt.Sprintf(" %s ", level.String()))
	}

	sb.WriteString(blastHeaderStyle.Render("Risk Score: "))
	sb.WriteString(fmt.Sprintf("%d/100 ", b.Result.RiskScore))
	sb.WriteString(bar.String())
	sb.WriteString(" ")
	sb.WriteString(riskBadge)

	return sb.String()
}

func (b *BlastRadiusModel) renderRiskFactors(width int) string {
	var sb strings.Builder

	sb.WriteString(blastHeaderStyle.Render("Risk Factors:"))
	sb.WriteString("\n")

	warningStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("220"))

	for _, factor := range b.Result.RiskFactors {
		sb.WriteString("  ")
		sb.WriteString(warningStyle.Render("⚠ "))
		sb.WriteString(factor)
		sb.WriteString("\n")
	}

	return sb.String()
}

func (b *BlastRadiusModel) renderComponentList(width, maxHeight int) string {
	if b.Result == nil || len(b.Result.AffectedComponents) == 0 {
		return blastDescStyle.Render("No dependencies affected.\n")
	}

	var sb strings.Builder

	// Summary
	summary := fmt.Sprintf("Affected Components (%d direct, %d transitive):",
		b.Result.DirectCount, b.Result.TransitiveCount)
	sb.WriteString(blastSectionStyle.Render(summary))
	sb.WriteString("\n")

	// Group by distance
	byDistance := b.Result.GroupByDistance()

	lineCount := 0
	for dist := 1; dist <= b.Result.MaxDepth; dist++ {
		components, ok := byDistance[dist]
		if !ok || len(components) == 0 {
			continue
		}

		// Section header for distance
		distLabel := "Direct"
		if dist == 2 {
			distLabel = "Transitive"
		} else if dist > 2 {
			distLabel = fmt.Sprintf("Distance %d", dist)
		}

		sb.WriteString(fmt.Sprintf("\n%s\n", strings.Repeat("─", min(50, width-4))))
		sb.WriteString(blastSectionStyle.Render(fmt.Sprintf("%s (Distance %d)", distLabel, dist)))
		sb.WriteString("\n")
		lineCount += 3

		// Components
		for i, comp := range components {
			if lineCount >= maxHeight && maxHeight > 0 {
				remaining := len(components) - i
				for d := dist; d <= b.Result.MaxDepth; d++ {
					if nextComps, ok := byDistance[d]; ok {
						remaining += len(nextComps)
					}
				}
				sb.WriteString(blastDescStyle.Render(fmt.Sprintf("  ... and %d more\n", remaining-1)))
				return sb.String()
			}

			line := b.renderComponentLine(comp, width, i == b.SelectedIdx)
			sb.WriteString(line)
			sb.WriteString("\n")
			lineCount++
		}
	}

	return sb.String()
}

func (b *BlastRadiusModel) renderComponentLine(comp analysis.AffectedComponent, width int, selected bool) string {
	var sb strings.Builder

	// Indent
	sb.WriteString(strings.Repeat("  ", comp.Distance))

	// Selection indicator
	if selected {
		sb.WriteString("> ")
	} else {
		sb.WriteString("  ")
	}

	// Impact symbol and color
	color := comp.Level.Color()
	symbolStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	symbol := "●"
	if comp.Distance > 1 {
		symbol = "○"
	}
	sb.WriteString(symbolStyle.Render(symbol + " "))

	// Component name
	nameStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	if selected {
		nameStyle = blastSelectedStyle
	}
	name := comp.ID
	if len(name) > 25 {
		name = name[:22] + "..."
	}
	sb.WriteString(nameStyle.Render(name))

	// Padding for alignment
	nameWidth := lipgloss.Width(name)
	if nameWidth < 28 {
		sb.WriteString(strings.Repeat(" ", 28-nameWidth))
	}

	// Impact level
	levelStr := fmt.Sprintf("[%s]", comp.Level.String())
	levelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color(color))
	sb.WriteString(levelStyle.Render(levelStr))

	// Reason (if space allows)
	if len(comp.Reasons) > 0 && width > 70 {
		reason := comp.Reasons[0]
		if len(reason) > 25 {
			reason = reason[:22] + "..."
		}
		sb.WriteString(blastDescStyle.Render(fmt.Sprintf(" - %s", reason)))
	}

	return sb.String()
}

// HandleKey handles key events for the blast radius view
func (b *BlastRadiusModel) HandleKey(key string) (done bool, refresh bool) {
	switch key {
	case "q", "esc":
		return true, false
	case "v":
		b.CycleViewMode()
		return false, false
	case "r":
		return false, true
	case "1":
		b.SetDepth(1)
		return false, true
	case "2":
		b.SetDepth(2)
		return false, true
	case "3":
		b.SetDepth(3)
		return false, true
	case "4":
		b.SetDepth(4)
		return false, true
	case "5":
		b.SetDepth(5)
		return false, true
	case "up", "k":
		b.MoveCursor(-1)
		return false, false
	case "down", "j":
		b.MoveCursor(1)
		return false, false
	}
	return false, false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
