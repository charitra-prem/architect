package ai

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/graph"
	"github.com/chati/architect/internal/model"
)

// DiffAnalyzer performs multi-layer diff analysis using AI
type DiffAnalyzer struct {
	client *Client
	store  *graph.Store
}

// NewDiffAnalyzer creates a new analyzer
func NewDiffAnalyzer(store *graph.Store) *DiffAnalyzer {
	return &DiffAnalyzer{
		client: NewClient(),
		store:  store,
	}
}

// MultiLayerAnalysis holds results from all analysis layers
type MultiLayerAnalysis struct {
	Summary      string           `json:"summary"`
	Structural   *StructuralDiff  `json:"structural"`
	Architecture []ArchViolation  `json:"architecture"`
	Flows        []FlowImpact     `json:"flows"`
	Risk         *RiskAssessment  `json:"risk"`
}

// StructuralDiff shows what entities changed
type StructuralDiff struct {
	Added    []string `json:"added"`
	Modified []string `json:"modified"`
	Removed  []string `json:"removed"`
}

// Analyze performs full multi-layer analysis on a diff
func (a *DiffAnalyzer) Analyze(ctx context.Context, diff *git.DiffResult, system *model.System) (*MultiLayerAnalysis, error) {
	if diff == nil || len(diff.Changes) == 0 {
		return &MultiLayerAnalysis{Summary: "No changes to analyze."}, nil
	}

	result := &MultiLayerAnalysis{}

	// 1. Build structural diff (deterministic)
	result.Structural = a.buildStructuralDiff(diff)

	// 2. Generate summary using AI
	summaryPrompt := buildSummaryPrompt(system, diff)
	summary, err := a.client.Complete(ctx, TaskFast, summaryPrompt)
	if err != nil {
		result.Summary = fmt.Sprintf("Summary generation failed: %v", err)
	} else {
		result.Summary = summary
	}

	// 3. Check for architectural violations
	layerRules := buildLayerRules(system)
	changesDesc := buildChangesDescription(diff)
	violations, err := a.client.AnalyzeArchitecture(ctx, changesDesc, layerRules)
	if err == nil {
		result.Architecture = violations
	}

	// 4. Analyze flow impact
	flowsDesc := buildFlowsDescription(system)
	if flowsDesc != "" {
		impacts, err := a.client.AnalyzeFlowImpact(ctx, flowsDesc, changesDesc)
		if err == nil {
			result.Flows = impacts
		}
	}

	// 5. Risk assessment
	risk, err := a.client.AssessRisk(ctx, result.Summary)
	if err == nil {
		result.Risk = risk
	}

	return result, nil
}

// AnalyzeSummaryOnly generates just the summary (faster)
func (a *DiffAnalyzer) AnalyzeSummaryOnly(ctx context.Context, diff *git.DiffResult, system *model.System) (string, error) {
	if diff == nil || len(diff.Changes) == 0 {
		return "No changes to analyze.", nil
	}
	prompt := buildSummaryPrompt(system, diff)
	return a.client.Complete(ctx, TaskFast, prompt)
}

func (a *DiffAnalyzer) buildStructuralDiff(diff *git.DiffResult) *StructuralDiff {
	sd := &StructuralDiff{}
	for _, c := range diff.Changes {
		entry := fmt.Sprintf("%s/%s:%s", c.Domain, c.Component, c.Path)
		switch c.Status {
		case "A":
			sd.Added = append(sd.Added, entry)
		case "D":
			sd.Removed = append(sd.Removed, entry)
		default:
			sd.Modified = append(sd.Modified, entry)
		}
	}
	return sd
}

func buildSummaryPrompt(system *model.System, diff *git.DiffResult) string {
	var sb strings.Builder
	sb.WriteString("Analyze these code changes and provide a concise summary:\n\n")

	if system != nil {
		sb.WriteString(fmt.Sprintf("Project: %s\n", system.Project.Name))
		sb.WriteString(fmt.Sprintf("Layers: %s\n\n", strings.Join(system.Layers, ", ")))
	}

	sb.WriteString("Changes:\n")
	byDomain := groupByDomain(diff.Changes)
	for domain, changes := range byDomain {
		add, del := sumStats(changes)
		sb.WriteString(fmt.Sprintf("- %s: %d files (+%d -%d)\n", domain, len(changes), add, del))
	}

	sb.WriteString("\nProvide: 1) Intent of changes 2) Key modifications 3) Risk level (low/medium/high)")
	return sb.String()
}

func buildLayerRules(system *model.System) string {
	if system == nil || len(system.Layers) == 0 {
		return "No layer rules defined."
	}

	var sb strings.Builder
	sb.WriteString("Layer hierarchy (top to bottom):\n")
	for i, layer := range system.Layers {
		sb.WriteString(fmt.Sprintf("%d. %s\n", i+1, layer))
	}
	sb.WriteString("\nRule: Higher layers can depend on lower layers, not vice versa.")
	return sb.String()
}

func buildChangesDescription(diff *git.DiffResult) string {
	var sb strings.Builder
	for _, c := range diff.Changes {
		sb.WriteString(fmt.Sprintf("- %s [%s] %s/%s (+%d -%d)\n",
			c.Status, c.Path, c.Domain, c.Component, c.Additions, c.Deletions))
	}
	return sb.String()
}

func buildFlowsDescription(system *model.System) string {
	if system == nil || len(system.Flows) == 0 {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("Defined flows:\n")
	for name, flow := range system.Flows {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", name, flow.Description))
		for i, step := range flow.Steps {
			sb.WriteString(fmt.Sprintf("  %d. %s\n", i+1, step))
		}
	}
	return sb.String()
}

func groupByDomain(changes []git.FileDiff) map[string][]git.FileDiff {
	result := make(map[string][]git.FileDiff)
	for _, c := range changes {
		domain := c.Domain
		if domain == "" {
			domain = "uncategorized"
		}
		result[domain] = append(result[domain], c)
	}
	return result
}

func sumStats(changes []git.FileDiff) (add, del int) {
	for _, c := range changes {
		add += c.Additions
		del += c.Deletions
	}
	return
}

// FormatAnalysis formats the analysis for display
func FormatAnalysis(a *MultiLayerAnalysis) string {
	var sb strings.Builder

	sb.WriteString("═══ DIFF ANALYSIS ═══\n\n")
	sb.WriteString(a.Summary)
	sb.WriteString("\n\n")

	if a.Structural != nil {
		sb.WriteString("─── Structural Changes ───\n")
		if len(a.Structural.Added) > 0 {
			sb.WriteString(fmt.Sprintf("Added: %d\n", len(a.Structural.Added)))
		}
		if len(a.Structural.Modified) > 0 {
			sb.WriteString(fmt.Sprintf("Modified: %d\n", len(a.Structural.Modified)))
		}
		if len(a.Structural.Removed) > 0 {
			sb.WriteString(fmt.Sprintf("Removed: %d\n", len(a.Structural.Removed)))
		}
		sb.WriteString("\n")
	}

	if len(a.Architecture) > 0 {
		sb.WriteString("─── Architecture Violations ───\n")
		for _, v := range a.Architecture {
			sb.WriteString(fmt.Sprintf("⚠ %s → %s: %s\n", v.Source, v.Target, v.Violation))
		}
		sb.WriteString("\n")
	}

	if len(a.Flows) > 0 {
		sb.WriteString("─── Flow Impact ───\n")
		for _, f := range a.Flows {
			sb.WriteString(fmt.Sprintf("• %s [%s]: %s\n", f.FlowName, f.RiskLevel, f.Impact))
		}
		sb.WriteString("\n")
	}

	if a.Risk != nil {
		sb.WriteString("─── Risk Assessment ───\n")
		sb.WriteString(fmt.Sprintf("Score: %d/10 (%s)\n", a.Risk.Score, a.Risk.Level))
		if len(a.Risk.Signals) > 0 {
			sb.WriteString("Signals:\n")
			for _, s := range a.Risk.Signals {
				sb.WriteString(fmt.Sprintf("  • %s\n", s))
			}
		}
	}

	return sb.String()
}

// Helper to sort domains for consistent output
func sortedDomains(m map[string][]git.FileDiff) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
