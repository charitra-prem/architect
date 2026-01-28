package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("105")).
			MarginBottom(1)

	headerStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99"))

	statsStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("120"))

	domainStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("141"))

	componentStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("117"))

	fileStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("245")).
			Italic(true)

	additionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("120"))

	deletionStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("203"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true).
			MarginTop(1)

	cursorStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("240")).
			Foreground(lipgloss.Color("255"))
)

func renderDiffView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Diff View"))
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(fmt.Sprintf("Error: %v\n", m.err))
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("r refresh  •  1 domain  •  4 diff  •  q quit"))
		return b.String()
	}

	if m.system == nil {
		b.WriteString("Connecting to daemon...\n")
		b.WriteString("\n")
		b.WriteString("If this hangs, make sure daemon is running:\n")
		b.WriteString("  architect daemon start\n")
		return b.String()
	}

	if m.diff == nil {
		b.WriteString("Loading diff...\n")
		return b.String()
	}

	// Diff header
	b.WriteString(headerStyle.Render(fmt.Sprintf("Compare: %s → %s", m.diff.Base, m.diff.Head)))
	b.WriteString("\n\n")

	if len(m.diff.Changes) == 0 {
		b.WriteString("No changes detected\n\n")
		b.WriteString(footerStyle.Render("r refresh  •  1 domain  •  4 diff  •  q quit"))
		return b.String()
	}

	// Calculate impact summary
	totalFiles := len(m.diff.Changes)
	totalAdditions := 0
	totalDeletions := 0
	affectedDomains := make(map[string]bool)
	affectedComponents := make(map[string]bool)

	for _, change := range m.diff.Changes {
		totalAdditions += change.Additions
		totalDeletions += change.Deletions

		if change.Domain != "" {
			affectedDomains[change.Domain] = true
			if change.Component != "" {
				fullName := change.Domain + "/" + change.Component
				affectedComponents[fullName] = true
			}
		}
	}

	// Impact summary
	b.WriteString(headerStyle.Render("Impact Summary:"))
	b.WriteString("\n")
	b.WriteString(statsStyle.Render(fmt.Sprintf("  %d files changed  •  ", totalFiles)))
	b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", totalAdditions)))
	b.WriteString(" ")
	b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", totalDeletions)))
	b.WriteString("\n")
	b.WriteString(statsStyle.Render(fmt.Sprintf("  %d domains affected  •  %d components affected", len(affectedDomains), len(affectedComponents))))
	b.WriteString("\n\n")

	// Group changes by domain
	changesByDomain := make(map[string][]git.FileDiff)
	for _, change := range m.diff.Changes {
		domain := change.Domain
		if domain == "" {
			domain = "uncategorized"
		}
		changesByDomain[domain] = append(changesByDomain[domain], change)
	}

	// Sort domains alphabetically
	domainNames := make([]string, 0, len(changesByDomain))
	for name := range changesByDomain {
		domainNames = append(domainNames, name)
	}
	sortStrings(domainNames)

	// Render changes by domain
	b.WriteString(headerStyle.Render("Changes by Domain:"))
	b.WriteString("\n\n")

	// Line number tracking (must match rebuildLineMap logic)
	// Header takes 10 lines
	lineNum := 10

	for _, domainName := range domainNames {
		changes := changesByDomain[domainName]
		isExpanded := m.expandedDomains[domainName]
		marker := "▶"
		if isExpanded {
			marker = "▼"
		}

		domainAdditions := 0
		domainDeletions := 0
		for _, change := range changes {
			domainAdditions += change.Additions
			domainDeletions += change.Deletions
		}

		// Render domain line with cursor
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		domainLine := fmt.Sprintf("%s%s %s  (%d files, ", cursorPrefix, marker, domainName, len(changes))

		if lineNum == m.cursor {
			b.WriteString(cursorStyle.Render(domainLine))
			b.WriteString(cursorStyle.Render(additionStyle.Render(fmt.Sprintf("+%d", domainAdditions))))
			b.WriteString(cursorStyle.Render(" "))
			b.WriteString(cursorStyle.Render(deletionStyle.Render(fmt.Sprintf("-%d", domainDeletions))))
			b.WriteString(cursorStyle.Render(domainStyle.Render(")")))
		} else {
			b.WriteString(domainStyle.Render(domainLine))
			b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", domainAdditions)))
			b.WriteString(" ")
			b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", domainDeletions)))
			b.WriteString(domainStyle.Render(")"))
		}
		b.WriteString("\n")
		lineNum++

		if isExpanded {
			// Group by component within domain
			changesByComponent := make(map[string][]git.FileDiff)
			for _, change := range changes {
				component := change.Component
				if component == "" {
					component = "uncategorized"
				}
				changesByComponent[component] = append(changesByComponent[component], change)
			}

			// Sort components alphabetically
			componentNames := make([]string, 0, len(changesByComponent))
			for name := range changesByComponent {
				componentNames = append(componentNames, name)
			}
			sortStrings(componentNames)

			for _, componentName := range componentNames {
				compChanges := changesByComponent[componentName]
				fullName := domainName + "/" + componentName
				isCompExpanded := m.expandedComponents[fullName]
				compMarker := "▶"
				if isCompExpanded {
					compMarker = "▼"
				}

				compAdditions := 0
				compDeletions := 0
				for _, change := range compChanges {
					compAdditions += change.Additions
					compDeletions += change.Deletions
				}

				// Render component line with cursor
				compCursorPrefix := "  "
				if lineNum == m.cursor {
					compCursorPrefix = "> "
				}

				compLine := fmt.Sprintf("%s  %s %s  (%d files, ", compCursorPrefix, compMarker, componentName, len(compChanges))

				if lineNum == m.cursor {
					b.WriteString(cursorStyle.Render(compLine))
					b.WriteString(cursorStyle.Render(additionStyle.Render(fmt.Sprintf("+%d", compAdditions))))
					b.WriteString(cursorStyle.Render(" "))
					b.WriteString(cursorStyle.Render(deletionStyle.Render(fmt.Sprintf("-%d", compDeletions))))
					b.WriteString(cursorStyle.Render(componentStyle.Render(")")))
				} else {
					b.WriteString(componentStyle.Render(compLine))
					b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", compAdditions)))
					b.WriteString(" ")
					b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", compDeletions)))
					b.WriteString(componentStyle.Render(")"))
				}
				b.WriteString("\n")
				lineNum++

				if isCompExpanded {
					for _, change := range compChanges {
						statusIcon := getStatusIcon(change.Status)
						filename := getFilename(change.Path)

						// Render file line with cursor
						fileCursorPrefix := "  "
						if lineNum == m.cursor {
							fileCursorPrefix = "> "
						}

						fileLine := fmt.Sprintf("%s    %s %s  (", fileCursorPrefix, statusIcon, filename)

						if lineNum == m.cursor {
							b.WriteString(cursorStyle.Render(fileLine))
							b.WriteString(cursorStyle.Render(additionStyle.Render(fmt.Sprintf("+%d", change.Additions))))
							b.WriteString(cursorStyle.Render(" "))
							b.WriteString(cursorStyle.Render(deletionStyle.Render(fmt.Sprintf("-%d", change.Deletions))))
							b.WriteString(cursorStyle.Render(fileStyle.Render(")")))
						} else {
							b.WriteString(fileStyle.Render(fileLine))
							b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", change.Additions)))
							b.WriteString(" ")
							b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", change.Deletions)))
							b.WriteString(fileStyle.Render(")"))
						}
						b.WriteString("\n")
						lineNum++
					}
				}
			}
			b.WriteString("\n")
			lineNum++ // Empty line after expanded domain
		}
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  r refresh  •  1 domain  •  4 diff  •  q quit"))

	return b.String()
}

func renderDomainView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Domain View"))
	b.WriteString("\n\n")

	if m.system == nil {
		b.WriteString("No system data\n")
		return b.String()
	}

	// Stats
	if m.index != nil {
		stats := fmt.Sprintf("%d domains  •  %d/%d files mapped (%.1f%%)",
			len(m.system.Domains),
			m.index.Stats.CoveredFiles,
			m.index.Stats.TotalFiles,
			m.index.Stats.CoveragePercent,
		)
		b.WriteString(statsStyle.Render(stats))
		b.WriteString("\n\n")
	}

	// Sort domains alphabetically
	domainNames := make([]string, 0, len(m.system.Domains))
	for name := range m.system.Domains {
		domainNames = append(domainNames, name)
	}
	sortStrings(domainNames)

	// Line number tracking (must match rebuildLineMapForDomain logic)
	// Title + "\n\n" + Stats + "\n\n" = 4 lines total
	lineNum := 4

	// Domains
	for _, domainName := range domainNames {
		domain := m.system.Domains[domainName]
		isExpanded := m.expandedDomains[domainName]
		marker := "▶"
		if isExpanded {
			marker = "▼"
		}

		componentCount := len(domain.Components)
		fileCount := 0
		if m.index != nil && m.index.Domains != nil {
			if domainInfo, ok := m.index.Domains[domainName]; ok {
				fileCount = domainInfo.FileCount
			}
		}

		// Render domain line with cursor
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		domainLine := fmt.Sprintf("%s%s %s  (%d components, %d files)", cursorPrefix, marker, domainName, componentCount, fileCount)

		if lineNum == m.cursor {
			b.WriteString(cursorStyle.Render(domainLine))
		} else {
			b.WriteString(domainStyle.Render(domainLine))
		}
		b.WriteString("\n")
		lineNum++

		if isExpanded {
			if domain.Description != "" {
				b.WriteString(descStyle.Render("  " + domain.Description))
				b.WriteString("\n")
				lineNum++ // Increment for description line
			}

			// Sort components alphabetically
			compNames := make([]string, 0, len(domain.Components))
			for name := range domain.Components {
				compNames = append(compNames, name)
			}
			sortStrings(compNames)

			for _, compName := range compNames {
				comp := domain.Components[compName]
				fullName := domainName + "/" + compName
				isCompExpanded := m.expandedComponents[fullName]

				// Component marker
				compMarker := "▶"
				if isCompExpanded {
					compMarker = "▼"
				}

				// Render component line with cursor
				compCursorPrefix := "  "
				if lineNum == m.cursor {
					compCursorPrefix = "> "
				}

				compLine := fmt.Sprintf("%s  %s %s [%s]", compCursorPrefix, compMarker, compName, comp.Layer)

				if lineNum == m.cursor {
					b.WriteString(cursorStyle.Render(compLine))
				} else {
					b.WriteString(componentStyle.Render(compLine))
				}
				b.WriteString("\n")
				lineNum++

				if comp.Description != "" {
					b.WriteString(descStyle.Render("    " + comp.Description))
					b.WriteString("\n")
					lineNum++ // Increment for description line
				}

				// If component is expanded, show files
				if isCompExpanded {
					// Get actual files from index, not glob patterns
					var actualFiles []string
					if m.index != nil && m.index.Components != nil {
						componentKey := fullName
						if compInfo, ok := m.index.Components[componentKey]; ok {
							actualFiles = compInfo.Files
						}
					}

					// Fallback to patterns if index doesn't have files
					if len(actualFiles) == 0 {
						actualFiles = comp.Files
					}

					for _, filePath := range actualFiles {
						// Render file line with cursor
						fileCursorPrefix := "  "
						if lineNum == m.cursor {
							fileCursorPrefix = "> "
						}

						// Show full path for now (for debugging)
						fileLine := fmt.Sprintf("%s    📄 %s", fileCursorPrefix, filePath)

						if lineNum == m.cursor {
							b.WriteString(cursorStyle.Render(fileLine))
						} else {
							b.WriteString(fileStyle.Render(fileLine))
						}
						b.WriteString("\n")
						lineNum++
					}
				}
			}
			b.WriteString("\n")
			lineNum++ // Empty line after expanded domain
		}
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  r refresh  •  4 diff  •  q quit"))

	return b.String()
}

func getStatusIcon(status string) string {
	switch status {
	case "A":
		return "+"
	case "M":
		return "~"
	case "D":
		return "-"
	case "R":
		return "→"
	default:
		return "?"
	}
}

func getFilename(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return path
}

func sortStrings(s []string) {
	sort.Strings(s)
}

func renderLayerView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Layer View"))
	b.WriteString("\n\n")

	if m.system == nil {
		b.WriteString("No system data\n")
		return b.String()
	}

	// Group components by layer
	componentsByLayer := make(map[string][]struct {
		Domain    string
		Component string
		Info      model.Component
	})

	for domainName, domain := range m.system.Domains {
		for compName, comp := range domain.Components {
			layer := comp.Layer
			if layer == "" {
				layer = "uncategorized"
			}
			componentsByLayer[layer] = append(componentsByLayer[layer], struct {
				Domain    string
				Component string
				Info      model.Component
			}{domainName, compName, comp})
		}
	}

	// Get layers in order from system definition
	layerOrder := m.system.Layers
	if len(layerOrder) == 0 {
		// Fallback to collecting all layers
		for layer := range componentsByLayer {
			layerOrder = append(layerOrder, layer)
		}
		sortStrings(layerOrder)
	}

	// Line number tracking
	lineNum := 3 // Title + empty + empty

	// Render layers
	for _, layerName := range layerOrder {
		components, hasComponents := componentsByLayer[layerName]
		if !hasComponents {
			continue
		}

		isExpanded := m.expandedDomains[layerName] // Reuse expandedDomains for layers
		marker := "▶"
		if isExpanded {
			marker = "▼"
		}

		// Render layer line with cursor
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		layerLine := fmt.Sprintf("%s%s %s  (%d components)", cursorPrefix, marker, layerName, len(components))

		if lineNum == m.cursor {
			b.WriteString(cursorStyle.Render(layerLine))
		} else {
			b.WriteString(domainStyle.Render(layerLine))
		}
		b.WriteString("\n")
		lineNum++

		if isExpanded {
			// Sort components by domain/name
			sort.Slice(components, func(i, j int) bool {
				if components[i].Domain == components[j].Domain {
					return components[i].Component < components[j].Component
				}
				return components[i].Domain < components[j].Domain
			})

			for _, comp := range components {
				fullName := comp.Domain + "/" + comp.Component
				isCompExpanded := m.expandedComponents[fullName]

				// Component marker
				compMarker := "▶"
				if isCompExpanded {
					compMarker = "▼"
				}

				// Render component line with cursor
				compCursorPrefix := "  "
				if lineNum == m.cursor {
					compCursorPrefix = "> "
				}

				compLine := fmt.Sprintf("%s  %s %s/%s", compCursorPrefix, compMarker, comp.Domain, comp.Component)

				if lineNum == m.cursor {
					b.WriteString(cursorStyle.Render(compLine))
				} else {
					b.WriteString(componentStyle.Render(compLine))
				}
				b.WriteString("\n")
				lineNum++

				if comp.Info.Description != "" {
					b.WriteString(descStyle.Render("    " + comp.Info.Description))
					b.WriteString("\n")
					lineNum++
				}

				// If component is expanded, show files
				if isCompExpanded {
					var actualFiles []string
					if m.index != nil && m.index.Components != nil {
						if compInfo, ok := m.index.Components[fullName]; ok {
							actualFiles = compInfo.Files
						}
					}
					if len(actualFiles) == 0 {
						actualFiles = comp.Info.Files
					}

					for _, filePath := range actualFiles {
						fileCursorPrefix := "  "
						if lineNum == m.cursor {
							fileCursorPrefix = "> "
						}

						fileLine := fmt.Sprintf("%s    📄 %s", fileCursorPrefix, filePath)

						if lineNum == m.cursor {
							b.WriteString(cursorStyle.Render(fileLine))
						} else {
							b.WriteString(fileStyle.Render(fileLine))
						}
						b.WriteString("\n")
						lineNum++
					}
				}
			}

			b.WriteString("\n")
			lineNum++
		}
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  r refresh  •  2 layer  •  q quit"))

	return b.String()
}

func renderFlowView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Flow View"))
	b.WriteString("\n\n")

	if m.system == nil {
		b.WriteString("No system data\n")
		return b.String()
	}

	if len(m.system.Flows) == 0 {
		b.WriteString("No flows defined\n\n")
		b.WriteString(footerStyle.Render("r refresh  •  3 flow  •  q quit"))
		return b.String()
	}

	// Sort flow names
	flowNames := make([]string, 0, len(m.system.Flows))
	for name := range m.system.Flows {
		flowNames = append(flowNames, name)
	}
	sortStrings(flowNames)

	// Line number tracking
	lineNum := 3 // Title + empty + empty

	// Render flows
	for _, flowName := range flowNames {
		flow := m.system.Flows[flowName]
		isExpanded := m.expandedDomains[flowName] // Reuse expandedDomains for flows
		marker := "▶"
		if isExpanded {
			marker = "▼"
		}

		// Render flow line with cursor
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		flowLine := fmt.Sprintf("%s%s %s  (%d steps)", cursorPrefix, marker, flow.Name, len(flow.Steps))

		if lineNum == m.cursor {
			b.WriteString(cursorStyle.Render(flowLine))
		} else {
			b.WriteString(domainStyle.Render(flowLine))
		}
		b.WriteString("\n")
		lineNum++

		if isExpanded {
			if flow.Description != "" {
				b.WriteString(descStyle.Render("  " + flow.Description))
				b.WriteString("\n")
				lineNum++
			}

			// Render steps
			for i, step := range flow.Steps {
				// Parse step (format: "domain/component")
				parts := strings.Split(step, "/")
				if len(parts) != 2 {
					continue
				}
				domain := parts[0]
				component := parts[1]

				// Check if component exists
				var compExists bool
				var compDesc string
				if d, ok := m.system.Domains[domain]; ok {
					if c, ok := d.Components[component]; ok {
						compExists = true
						compDesc = c.Description
					}
				}

				// Render step line with cursor
				stepCursorPrefix := "  "
				if lineNum == m.cursor {
					stepCursorPrefix = "> "
				}

				arrow := "→"
				if i == len(flow.Steps)-1 {
					arrow = "✓"
				}

				var stepLine string
				if compExists {
					stepLine = fmt.Sprintf("%s  %d. %s %s", stepCursorPrefix, i+1, arrow, step)
				} else {
					stepLine = fmt.Sprintf("%s  %d. %s %s (not found)", stepCursorPrefix, i+1, arrow, step)
				}

				if lineNum == m.cursor {
					b.WriteString(cursorStyle.Render(stepLine))
				} else {
					if compExists {
						b.WriteString(componentStyle.Render(stepLine))
					} else {
						b.WriteString(deletionStyle.Render(stepLine))
					}
				}
				b.WriteString("\n")
				lineNum++

				// Show component description if available
				if compExists && compDesc != "" {
					b.WriteString(descStyle.Render("     " + compDesc))
					b.WriteString("\n")
					lineNum++
				}
			}

			b.WriteString("\n")
			lineNum++
		}
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  r refresh  •  3 flow  •  q quit"))

	return b.String()
}

func renderDiffByLayer(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Diff View (by layer)"))
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(fmt.Sprintf("Error: %v\n", m.err))
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("d domain  •  l layer  •  f flow  •  q quit"))
		return b.String()
	}

	if m.system == nil {
		b.WriteString("Connecting to daemon...\n")
		return b.String()
	}

	if m.diff == nil {
		b.WriteString("Loading diff...\n")
		return b.String()
	}

	// Diff header
	b.WriteString(headerStyle.Render(fmt.Sprintf("Compare: %s → %s", m.diff.Base, m.diff.Head)))
	b.WriteString("\n\n")

	if len(m.diff.Changes) == 0 {
		b.WriteString("No changes detected\n\n")
		b.WriteString(footerStyle.Render("d domain  •  l layer  •  f flow  •  q quit"))
		return b.String()
	}

	// Calculate impact summary
	totalFiles := len(m.diff.Changes)
	totalAdditions := 0
	totalDeletions := 0
	affectedLayers := make(map[string]bool)

	for _, change := range m.diff.Changes {
		totalAdditions += change.Additions
		totalDeletions += change.Deletions
		if change.Layer != "" {
			affectedLayers[change.Layer] = true
		}
	}

	// Impact summary
	b.WriteString(headerStyle.Render("Impact Summary:"))
	b.WriteString("\n")
	b.WriteString(statsStyle.Render(fmt.Sprintf("  %d files changed  •  ", totalFiles)))
	b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", totalAdditions)))
	b.WriteString(" ")
	b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", totalDeletions)))
	b.WriteString("\n")
	b.WriteString(statsStyle.Render(fmt.Sprintf("  %d layers affected", len(affectedLayers))))
	b.WriteString("\n\n")

	// Group changes by layer
	changesByLayer := make(map[string][]git.FileDiff)
	for _, change := range m.diff.Changes {
		layer := change.Layer
		if layer == "" {
			layer = "uncategorized"
		}
		changesByLayer[layer] = append(changesByLayer[layer], change)
	}

	// Get layers in order
	layerOrder := m.system.Layers
	if len(layerOrder) == 0 {
		for layer := range changesByLayer {
			layerOrder = append(layerOrder, layer)
		}
		sortStrings(layerOrder)
	}

	// Add uncategorized if exists and not in order
	if _, hasUncategorized := changesByLayer["uncategorized"]; hasUncategorized {
		found := false
		for _, l := range layerOrder {
			if l == "uncategorized" {
				found = true
				break
			}
		}
		if !found {
			layerOrder = append(layerOrder, "uncategorized")
		}
	}

	// Render changes by layer
	b.WriteString(headerStyle.Render("Changes by Layer:"))
	b.WriteString("\n\n")

	lineNum := 10

	for _, layerName := range layerOrder {
		changes, hasChanges := changesByLayer[layerName]
		if !hasChanges {
			continue
		}

		isExpanded := m.expandedDomains[layerName]
		marker := "▶"
		if isExpanded {
			marker = "▼"
		}

		layerAdditions := 0
		layerDeletions := 0
		for _, change := range changes {
			layerAdditions += change.Additions
			layerDeletions += change.Deletions
		}

		// Render layer line with cursor
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		layerLine := fmt.Sprintf("%s%s %s  (%d files, ", cursorPrefix, marker, layerName, len(changes))

		if lineNum == m.cursor {
			b.WriteString(cursorStyle.Render(layerLine))
			b.WriteString(cursorStyle.Render(additionStyle.Render(fmt.Sprintf("+%d", layerAdditions))))
			b.WriteString(cursorStyle.Render(" "))
			b.WriteString(cursorStyle.Render(deletionStyle.Render(fmt.Sprintf("-%d", layerDeletions))))
			b.WriteString(cursorStyle.Render(domainStyle.Render(")")))
		} else {
			b.WriteString(domainStyle.Render(layerLine))
			b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", layerAdditions)))
			b.WriteString(" ")
			b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", layerDeletions)))
			b.WriteString(domainStyle.Render(")"))
		}
		b.WriteString("\n")
		lineNum++

		if isExpanded {
			// Group by component within layer
			changesByComponent := make(map[string][]git.FileDiff)
			for _, change := range changes {
				key := change.Domain + "/" + change.Component
				if change.Component == "" {
					key = change.Domain + "/uncategorized"
				}
				changesByComponent[key] = append(changesByComponent[key], change)
			}

			// Sort components
			componentNames := make([]string, 0, len(changesByComponent))
			for name := range changesByComponent {
				componentNames = append(componentNames, name)
			}
			sortStrings(componentNames)

			for _, componentName := range componentNames {
				compChanges := changesByComponent[componentName]
				isCompExpanded := m.expandedComponents[componentName]
				compMarker := "▶"
				if isCompExpanded {
					compMarker = "▼"
				}

				compAdditions := 0
				compDeletions := 0
				for _, change := range compChanges {
					compAdditions += change.Additions
					compDeletions += change.Deletions
				}

				// Render component line with cursor
				compCursorPrefix := "  "
				if lineNum == m.cursor {
					compCursorPrefix = "> "
				}

				compLine := fmt.Sprintf("%s  %s %s  (%d files, ", compCursorPrefix, compMarker, componentName, len(compChanges))

				if lineNum == m.cursor {
					b.WriteString(cursorStyle.Render(compLine))
					b.WriteString(cursorStyle.Render(additionStyle.Render(fmt.Sprintf("+%d", compAdditions))))
					b.WriteString(cursorStyle.Render(" "))
					b.WriteString(cursorStyle.Render(deletionStyle.Render(fmt.Sprintf("-%d", compDeletions))))
					b.WriteString(cursorStyle.Render(componentStyle.Render(")")))
				} else {
					b.WriteString(componentStyle.Render(compLine))
					b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", compAdditions)))
					b.WriteString(" ")
					b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", compDeletions)))
					b.WriteString(componentStyle.Render(")"))
				}
				b.WriteString("\n")
				lineNum++

				if isCompExpanded {
					for _, change := range compChanges {
						statusIcon := getStatusIcon(change.Status)

						fileCursorPrefix := "  "
						if lineNum == m.cursor {
							fileCursorPrefix = "> "
						}

						fileLine := fmt.Sprintf("%s    %s %s  (", fileCursorPrefix, statusIcon, change.Path)

						if lineNum == m.cursor {
							b.WriteString(cursorStyle.Render(fileLine))
							b.WriteString(cursorStyle.Render(additionStyle.Render(fmt.Sprintf("+%d", change.Additions))))
							b.WriteString(cursorStyle.Render(" "))
							b.WriteString(cursorStyle.Render(deletionStyle.Render(fmt.Sprintf("-%d", change.Deletions))))
							b.WriteString(cursorStyle.Render(fileStyle.Render(")")))
						} else {
							b.WriteString(fileStyle.Render(fileLine))
							b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", change.Additions)))
							b.WriteString(" ")
							b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", change.Deletions)))
							b.WriteString(fileStyle.Render(")"))
						}
						b.WriteString("\n")
						lineNum++
					}
				}
			}
			b.WriteString("\n")
			lineNum++
		}
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  d domain  •  l layer  •  f flow  •  q quit"))

	return b.String()
}

func renderDiffByFlow(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Diff View (by flow)"))
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(fmt.Sprintf("Error: %v\n", m.err))
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("d domain  •  l layer  •  f flow  •  q quit"))
		return b.String()
	}

	if m.system == nil {
		b.WriteString("Connecting to daemon...\n")
		return b.String()
	}

	if m.diff == nil {
		b.WriteString("Loading diff...\n")
		return b.String()
	}

	// Diff header
	b.WriteString(headerStyle.Render(fmt.Sprintf("Compare: %s → %s", m.diff.Base, m.diff.Head)))
	b.WriteString("\n\n")

	if len(m.diff.Changes) == 0 {
		b.WriteString("No changes detected\n\n")
		b.WriteString(footerStyle.Render("d domain  •  l layer  •  f flow  •  q quit"))
		return b.String()
	}

	if len(m.system.Flows) == 0 {
		b.WriteString("No flows defined in system.yaml\n\n")
		b.WriteString(footerStyle.Render("d domain  •  l layer  •  f flow  •  q quit"))
		return b.String()
	}

	// Calculate impact summary
	totalFiles := len(m.diff.Changes)
	totalAdditions := 0
	totalDeletions := 0

	for _, change := range m.diff.Changes {
		totalAdditions += change.Additions
		totalDeletions += change.Deletions
	}

	// Impact summary
	b.WriteString(headerStyle.Render("Impact Summary:"))
	b.WriteString("\n")
	b.WriteString(statsStyle.Render(fmt.Sprintf("  %d files changed  •  ", totalFiles)))
	b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", totalAdditions)))
	b.WriteString(" ")
	b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", totalDeletions)))
	b.WriteString("\n\n")

	// Create a set of changed components
	changedComponents := make(map[string]bool)
	for _, change := range m.diff.Changes {
		if change.Domain != "" && change.Component != "" {
			changedComponents[change.Domain+"/"+change.Component] = true
		}
	}

	// Analyze which flows are affected
	affectedFlows := make(map[string][]string) // flow -> affected steps
	for flowName, flow := range m.system.Flows {
		for _, step := range flow.Steps {
			if changedComponents[step] {
				affectedFlows[flowName] = append(affectedFlows[flowName], step)
			}
		}
	}

	// Sort flow names
	flowNames := make([]string, 0, len(m.system.Flows))
	for name := range m.system.Flows {
		flowNames = append(flowNames, name)
	}
	sortStrings(flowNames)

	// Render changes by flow
	b.WriteString(headerStyle.Render(fmt.Sprintf("Flows Affected: %d/%d", len(affectedFlows), len(m.system.Flows))))
	b.WriteString("\n\n")

	lineNum := 10

	for _, flowName := range flowNames {
		flow := m.system.Flows[flowName]
		affectedSteps := affectedFlows[flowName]
		
		if len(affectedSteps) == 0 {
			// Show unaffected flows collapsed by default
			continue
		}

		isExpanded := m.expandedDomains[flowName]
		marker := "▶"
		if isExpanded {
			marker = "▼"
		}

		// Render flow line with cursor
		cursorPrefix := "  "
		if lineNum == m.cursor {
			cursorPrefix = "> "
		}

		flowLine := fmt.Sprintf("%s%s %s  (%d/%d steps affected)", cursorPrefix, marker, flow.Name, len(affectedSteps), len(flow.Steps))

		if lineNum == m.cursor {
			b.WriteString(cursorStyle.Render(flowLine))
		} else {
			b.WriteString(domainStyle.Render(flowLine))
		}
		b.WriteString("\n")
		lineNum++

		if isExpanded {
			if flow.Description != "" {
				b.WriteString(descStyle.Render("  " + flow.Description))
				b.WriteString("\n")
				lineNum++
			}

			// Render steps with changes highlighted
			for i, step := range flow.Steps {
				isChanged := false
				for _, affStep := range affectedSteps {
					if affStep == step {
						isChanged = true
						break
					}
				}

				stepCursorPrefix := "  "
				if lineNum == m.cursor {
					stepCursorPrefix = "> "
				}

				arrow := "→"
				if i == len(flow.Steps)-1 {
					arrow = "✓"
				}

				var stepLine string
				if isChanged {
					stepLine = fmt.Sprintf("%s  %d. %s %s ⚠️  (modified)", stepCursorPrefix, i+1, arrow, step)
				} else {
					stepLine = fmt.Sprintf("%s  %d. %s %s", stepCursorPrefix, i+1, arrow, step)
				}

				if lineNum == m.cursor {
					b.WriteString(cursorStyle.Render(stepLine))
				} else {
					if isChanged {
						b.WriteString(additionStyle.Render(stepLine))
					} else {
						b.WriteString(componentStyle.Render(stepLine))
					}
				}
				b.WriteString("\n")
				lineNum++
			}

			b.WriteString("\n")
			lineNum++
		}
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  d domain  •  l layer  •  f flow  •  q quit"))

	return b.String()
}
