package views

import (
	"fmt"
	"strings"

	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
	"github.com/charmbracelet/lipgloss"
)

// Define styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("205")).
			MarginBottom(1)

	domainStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99"))

	componentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("86"))

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)

	layerBadgeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("219")).
			Bold(true)

	statStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("75"))
)

// DomainView renders the domain-centric view of the system
type DomainView struct {
	system *model.System
	index  *index.Index
}

// NewDomainView creates a new domain view renderer
func NewDomainView(sys *model.System, idx *index.Index) *DomainView {
	return &DomainView{
		system: sys,
		index:  idx,
	}
}

// Render generates the domain view output
func (dv *DomainView) Render() string {
	var b strings.Builder

	// Title
	title := fmt.Sprintf("┌─ %s ─────────────────────────────────────── Domain View ─┐",
		dv.system.Project.Name)
	b.WriteString(titleStyle.Render(title))
	b.WriteString("\n\n")

	// Description
	if dv.system.Project.Description != "" {
		b.WriteString(descStyle.Render(dv.system.Project.Description))
		b.WriteString("\n\n")
	}

	// Domain distribution overview
	dv.renderDistribution(&b)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", 70))
	b.WriteString("\n\n")

	// Render each domain
	for domainName, domain := range dv.system.Domains {
		dv.renderDomain(&b, domainName, domain)
		b.WriteString("\n")
	}

	// Summary stats
	b.WriteString(strings.Repeat("─", 70))
	b.WriteString("\n\n")
	dv.renderStats(&b)

	return b.String()
}

func (dv *DomainView) renderDomain(b *strings.Builder, domainName string, domain model.Domain) {
	// Domain header
	domainInfo := dv.index.Domains[domainName]
	header := fmt.Sprintf("%s ━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━ %d files",
		domainName, domainInfo.FileCount)
	b.WriteString(domainStyle.Render(header))
	b.WriteString("\n")

	// Domain description
	b.WriteString("│ ")
	b.WriteString(descStyle.Render(fmt.Sprintf("\"%s\"", domain.Description)))
	b.WriteString("\n│\n")

	// Render components
	for compName, comp := range domain.Components {
		dv.renderComponent(b, domainName, compName, comp)
	}
}

func (dv *DomainView) renderComponent(b *strings.Builder, domainName, compName string, comp model.Component) {
	fullName := domainName + "/" + compName

	// Get component info from index
	compInfo := dv.index.Components[fullName]
	fileCount := len(compInfo.Files)

	// Component name with file count
	b.WriteString("├─")
	if fileCount > 0 {
		b.WriteString("● ")
	} else {
		b.WriteString("○ ")
	}
	b.WriteString(componentStyle.Render(compName))

	// Layer badge
	b.WriteString(" ")
	badge := fmt.Sprintf("[%s]", comp.Layer)
	b.WriteString(layerBadgeStyle.Render(badge))

	// File count
	if fileCount > 0 {
		b.WriteString(fmt.Sprintf(" (%d files)", fileCount))
	}

	b.WriteString("\n")

	// Component description
	b.WriteString("│   ")
	b.WriteString(descStyle.Render(comp.Description))
	b.WriteString("\n")

	// Show some file paths (first 3)
	if fileCount > 0 {
		b.WriteString("│   ")
		b.WriteString(descStyle.Render("Files: "))

		displayCount := min(3, fileCount)
		for i := 0; i < displayCount; i++ {
			if i > 0 {
				b.WriteString(", ")
			}
			// Show just the filename, not full path
			parts := strings.Split(compInfo.Files[i], "/")
			b.WriteString(parts[len(parts)-1])
		}

		if fileCount > 3 {
			b.WriteString(fmt.Sprintf(", ... (+%d more)", fileCount-3))
		}
		b.WriteString("\n")
	}

	// Dependencies
	if len(comp.DependsOn) > 0 {
		b.WriteString("│   ")
		b.WriteString(descStyle.Render(fmt.Sprintf("Depends on: %s", strings.Join(comp.DependsOn, ", "))))
		b.WriteString("\n")
	}

	b.WriteString("│\n")
}

func (dv *DomainView) renderDistribution(b *strings.Builder) {
	b.WriteString(statStyle.Render("Domain Distribution:"))
	b.WriteString("\n\n")

	// Calculate column widths
	maxDomainLen := 15
	for domainName := range dv.system.Domains {
		if len(domainName) > maxDomainLen {
			maxDomainLen = len(domainName)
		}
	}

	// Header
	headerFmt := fmt.Sprintf("  %%-%ds  %%8s  %%10s  %%s\n", maxDomainLen)
	b.WriteString(fmt.Sprintf(headerFmt, "Domain", "Files", "Components", "Layers"))
	b.WriteString(fmt.Sprintf("  %s\n", strings.Repeat("─", maxDomainLen+35)))

	// Sort domains by file count (descending)
	type domainStat struct {
		name       string
		files      int
		components int
		layers     map[string]bool
	}
	var stats []domainStat

	for domainName, domain := range dv.system.Domains {
		domainInfo := dv.index.Domains[domainName]
		layers := make(map[string]bool)
		for _, comp := range domain.Components {
			layers[comp.Layer] = true
		}
		stats = append(stats, domainStat{
			name:       domainName,
			files:      domainInfo.FileCount,
			components: len(domain.Components),
			layers:     layers,
		})
	}

	// Sort by file count
	for i := 0; i < len(stats); i++ {
		for j := i + 1; j < len(stats); j++ {
			if stats[j].files > stats[i].files {
				stats[i], stats[j] = stats[j], stats[i]
			}
		}
	}

	// Display each domain
	rowFmt := fmt.Sprintf("  %%-%ds  %%8d  %%10d  %%s\n", maxDomainLen)
	for _, stat := range stats {
		layerList := make([]string, 0, len(stat.layers))
		for layer := range stat.layers {
			layerList = append(layerList, layer)
		}
		layersStr := strings.Join(layerList, ", ")
		b.WriteString(fmt.Sprintf(rowFmt, stat.name, stat.files, stat.components, layersStr))
	}
}

func (dv *DomainView) renderStats(b *strings.Builder) {
	b.WriteString(statStyle.Render("Coverage Statistics:"))
	b.WriteString("\n")

	b.WriteString(fmt.Sprintf("  Total files:     %d\n", dv.index.Stats.TotalFiles))
	b.WriteString(fmt.Sprintf("  Mapped files:    %d\n", dv.index.Stats.CoveredFiles))
	b.WriteString(fmt.Sprintf("  Uncovered:       %d\n", len(dv.index.Uncovered)))
	b.WriteString(fmt.Sprintf("  Coverage:        %.1f%%\n", dv.index.Stats.CoveragePercent))

	b.WriteString("\n")
	b.WriteString(statStyle.Render("System Overview:"))
	b.WriteString("\n")

	b.WriteString(fmt.Sprintf("  Domains:         %d\n", len(dv.system.Domains)))

	totalComponents := 0
	for _, domain := range dv.system.Domains {
		totalComponents += len(domain.Components)
	}
	b.WriteString(fmt.Sprintf("  Components:      %d\n", totalComponents))
	b.WriteString(fmt.Sprintf("  Layers:          %d (%s)\n", len(dv.system.Layers), strings.Join(dv.system.Layers, ", ")))

	if len(dv.system.Flows) > 0 {
		b.WriteString(fmt.Sprintf("  Flows:           %d\n", len(dv.system.Flows)))
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
