package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/ai"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

// AIAnalysis holds the multi-layer analysis result for TUI display
type AIAnalysis struct {
	Summary      string
	Structural   *ai.StructuralDiff
	Architecture []ai.ArchViolation
	Flows        []ai.FlowImpact
	Risk         *ai.RiskAssessment
	GeneratedAt  time.Time
	Loading      bool
	Error        error
}

// Styles for AI analysis view
var (
	aiTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("39")).
			MarginBottom(1)

	aiSectionStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("212"))

	aiTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	aiMutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("243"))

	aiSuccessStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("42"))

	aiWarningStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))

	aiErrorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	aiBoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(0, 1)
)

// RenderAIAnalysisView renders the AI-powered analysis view
func RenderAIAnalysisView(m Model, analysis *AIAnalysis) string {
	var b strings.Builder
	width := m.width
	if width < 40 {
		width = 80
	}

	// Title
	projectName := "Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}
	b.WriteString(aiTitleStyle.Render(fmt.Sprintf("🔍 %s - AI Analysis", projectName)))
	b.WriteString("\n\n")

	// Loading state
	if analysis == nil || analysis.Loading {
		b.WriteString(aiMutedStyle.Render("⏳ Analyzing changes with AI..."))
		b.WriteString("\n\n")
		if m.diff != nil {
			b.WriteString(aiMutedStyle.Render(fmt.Sprintf("   %d files to analyze", len(m.diff.Changes))))
		}
		b.WriteString("\n\n")
		b.WriteString(renderAIFooter(true))
		return b.String()
	}

	// Error state
	if analysis.Error != nil {
		b.WriteString(aiErrorStyle.Render(fmt.Sprintf("❌ Analysis failed: %v", analysis.Error)))
		b.WriteString("\n\n")
		b.WriteString(renderAIFooter(false))
		return b.String()
	}

	// No changes
	if m.diff == nil || len(m.diff.Changes) == 0 {
		b.WriteString(aiMutedStyle.Render("No changes to analyze."))
		b.WriteString("\n\n")
		b.WriteString(renderAIFooter(false))
		return b.String()
	}

	// Risk badge
	b.WriteString(renderRiskBadge(analysis.Risk))
	b.WriteString("\n\n")

	// Summary section
	b.WriteString(aiSectionStyle.Render("📋 Summary"))
	b.WriteString("\n")
	summaryLines := wrapTextToWidth(analysis.Summary, width-4)
	for _, line := range summaryLines {
		b.WriteString(aiTextStyle.Render("  " + line))
		b.WriteString("\n")
	}
	b.WriteString("\n")

	// Structural changes
	if analysis.Structural != nil {
		b.WriteString(aiSectionStyle.Render("📊 Structural Changes"))
		b.WriteString("\n")
		if len(analysis.Structural.Added) > 0 {
			b.WriteString(aiSuccessStyle.Render(fmt.Sprintf("  + %d added", len(analysis.Structural.Added))))
			b.WriteString("\n")
		}
		if len(analysis.Structural.Modified) > 0 {
			b.WriteString(aiWarningStyle.Render(fmt.Sprintf("  ~ %d modified", len(analysis.Structural.Modified))))
			b.WriteString("\n")
		}
		if len(analysis.Structural.Removed) > 0 {
			b.WriteString(aiErrorStyle.Render(fmt.Sprintf("  - %d removed", len(analysis.Structural.Removed))))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Architecture violations
	if len(analysis.Architecture) > 0 {
		b.WriteString(aiSectionStyle.Render(fmt.Sprintf("⚠️  Architecture Issues (%d)", len(analysis.Architecture))))
		b.WriteString("\n")
		for _, v := range analysis.Architecture {
			icon := "⚠️"
			style := aiWarningStyle
			if v.Severity == "error" {
				icon = "❌"
				style = aiErrorStyle
			}
			b.WriteString(style.Render(fmt.Sprintf("  %s %s → %s", icon, v.Source, v.Target)))
			b.WriteString("\n")
			b.WriteString(aiMutedStyle.Render(fmt.Sprintf("     %s", v.Violation)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Flow impacts
	if len(analysis.Flows) > 0 {
		b.WriteString(aiSectionStyle.Render(fmt.Sprintf("🔄 Flow Impact (%d flows affected)", len(analysis.Flows))))
		b.WriteString("\n")
		for _, f := range analysis.Flows {
			icon := "🟢"
			style := aiSuccessStyle
			if f.RiskLevel == "medium" {
				icon = "🟡"
				style = aiWarningStyle
			} else if f.RiskLevel == "high" {
				icon = "🔴"
				style = aiErrorStyle
			}
			b.WriteString(style.Render(fmt.Sprintf("  %s %s", icon, f.FlowName)))
			b.WriteString("\n")
			b.WriteString(aiMutedStyle.Render(fmt.Sprintf("     %s", truncate(f.Impact, width-8))))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Risk signals
	if analysis.Risk != nil && len(analysis.Risk.Signals) > 0 {
		b.WriteString(aiSectionStyle.Render("🎯 Risk Signals"))
		b.WriteString("\n")
		for _, s := range analysis.Risk.Signals {
			b.WriteString(aiMutedStyle.Render(fmt.Sprintf("  • %s", s)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Suggestions
	if analysis.Risk != nil && len(analysis.Risk.Suggestions) > 0 {
		b.WriteString(aiSectionStyle.Render("💡 Suggestions"))
		b.WriteString("\n")
		for _, s := range analysis.Risk.Suggestions {
			b.WriteString(aiTextStyle.Render(fmt.Sprintf("  → %s", s)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// Footer
	b.WriteString(renderAIFooter(false))

	return b.String()
}

func renderRiskBadge(risk *ai.RiskAssessment) string {
	if risk == nil {
		return aiMutedStyle.Render("Risk: Unknown")
	}

	var style lipgloss.Style
	var icon string

	switch risk.Level {
	case "low":
		style = aiSuccessStyle
		icon = "🟢"
	case "medium":
		style = aiWarningStyle
		icon = "🟡"
	case "high", "critical":
		style = aiErrorStyle
		icon = "🔴"
	default:
		style = aiMutedStyle
		icon = "⚪"
	}

	return style.Render(fmt.Sprintf("%s Risk: %d/10 (%s)", icon, risk.Score, risk.Level))
}

func renderAIFooter(loading bool) string {
	if loading {
		return aiMutedStyle.Render("a cancel  •  s raw diff  •  d/l/f grouping  •  q quit")
	}
	return aiMutedStyle.Render("a re-analyze  •  s raw diff  •  d/l/f grouping  •  q quit")
}

func wrapTextToWidth(text string, width int) []string {
	if width <= 0 {
		width = 76
	}
	var lines []string
	for _, para := range strings.Split(text, "\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		words := strings.Fields(para)
		if len(words) == 0 {
			continue
		}
		current := words[0]
		for _, w := range words[1:] {
			if len(current)+1+len(w) <= width {
				current += " " + w
			} else {
				lines = append(lines, current)
				current = w
			}
		}
		if current != "" {
			lines = append(lines, current)
		}
	}
	return lines
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

// RunAIAnalysis runs the AI analysis and returns the result
func RunAIAnalysis(diff *git.DiffResult, system *model.System) *AIAnalysis {
	result := &AIAnalysis{
		Loading:     false,
		GeneratedAt: time.Now(),
	}

	if diff == nil || len(diff.Changes) == 0 {
		result.Summary = "No changes to analyze."
		return result
	}

	analyzer := ai.NewDiffAnalyzer(nil) // No graph store needed for basic analysis

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	analysis, err := analyzer.Analyze(ctx, diff, system)
	if err != nil {
		result.Error = err
		return result
	}

	result.Summary = analysis.Summary
	result.Structural = analysis.Structural
	result.Architecture = analysis.Architecture
	result.Flows = analysis.Flows
	result.Risk = analysis.Risk

	return result
}
