package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

// parseMarkdownSection extracts a specific section from markdown
func parseMarkdownSection(content, sectionHeader string) string {
	lines := strings.Split(content, "\n")
	var result []string
	inSection := false

	for _, line := range lines {
		if strings.HasPrefix(line, "## ") {
			if strings.Contains(line, sectionHeader) {
				inSection = true
				continue
			} else if inSection {
				break
			}
		}
		if inSection && line != "" {
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}

// stripMarkdownBold removes **text** markers
func stripMarkdownBold(text string) string {
	result := text
	for strings.Contains(result, "**") {
		start := strings.Index(result, "**")
		end := strings.Index(result[start+2:], "**")
		if end == -1 {
			break
		}
		result = result[:start] + result[start+2:start+2+end] + result[start+2+end+2:]
	}
	return result
}

// wrapText wraps text to a given width
func wrapText(text string, width int) []string {
	if width <= 0 {
		width = 80
	}

	var lines []string
	words := strings.Fields(text)
	if len(words) == 0 {
		return lines
	}

	currentLine := words[0]
	for _, word := range words[1:] {
		if len(currentLine)+1+len(word) <= width {
			currentLine += " " + word
		} else {
			lines = append(lines, currentLine)
			currentLine = word
		}
	}
	if currentLine != "" {
		lines = append(lines, currentLine)
	}

	return lines
}

// renderAnalysisView renders the semantic analysis view
func renderAnalysisView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Diff Analysis"))
	b.WriteString("\n\n")

	if m.err != nil {
		b.WriteString(fmt.Sprintf("Error: %v\n", m.err))
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("s raw diff  •  a analyze  •  q quit"))
		return b.String()
	}

	if m.system == nil {
		b.WriteString("Loading...\n")
		return b.String()
	}

	if m.diff == nil || len(m.diff.Changes) == 0 {
		b.WriteString("No changes to analyze.\n\n")
		b.WriteString(footerStyle.Render("s raw diff  •  q quit"))
		return b.String()
	}

	// Show loading state
	if m.analysisLoading {
		b.WriteString(headerStyle.Render("Analyzing changes..."))
		b.WriteString("\n\n")
		b.WriteString("Claude is generating semantic analysis of your changes.\n")
		b.WriteString("This may take a minute for large diffs.\n\n")
		b.WriteString(statsStyle.Render(fmt.Sprintf("Files changed: %d", len(m.diff.Changes))))
		b.WriteString("\n\n")
		b.WriteString(footerStyle.Render("s raw diff  •  q quit"))
		return b.String()
	}

	// Show stale indicator
	if m.analysisStale && m.analysis != nil {
		b.WriteString(deletionStyle.Render("⚠ Analysis may be stale - press 'a' to refresh"))
		b.WriteString("\n\n")
	}

	// No analysis yet
	if m.analysis == nil {
		b.WriteString(headerStyle.Render("No analysis available"))
		b.WriteString("\n\n")
		b.WriteString("Press 'a' to generate semantic analysis of your changes.\n\n")
		b.WriteString(statsStyle.Render(fmt.Sprintf("Files changed: %d", len(m.diff.Changes))))
		b.WriteString("\n\n")
		b.WriteString(footerStyle.Render("a analyze  •  s raw diff  •  q quit"))
		return b.String()
	}

	// Calculate available width (leave some margin)
	textWidth := 78
	if m.width > 20 {
		textWidth = m.width - 4
	}

	// Parse the summary to extract structured sections
	summaryText := parseMarkdownSection(m.analysis.Summary, "Summary")
	keyChanges := parseMarkdownSection(m.analysis.Summary, "Key Changes")
	impact := parseMarkdownSection(m.analysis.Summary, "Architectural Impact")
	recommendations := parseMarkdownSection(m.analysis.Summary, "Recommendations")

	// Track line number for cursor
	lineNum := 3 // Title + 2 newlines

	// Render Summary section
	b.WriteString(headerStyle.Render("Summary"))
	b.WriteString("\n")
	lineNum++

	// Wrap and render summary text
	summaryClean := stripMarkdownBold(summaryText)
	for _, line := range wrapText(summaryClean, textWidth) {
		b.WriteString(descStyle.Render("  " + line))
		b.WriteString("\n")
		lineNum++
	}
	b.WriteString("\n")
	lineNum++

	// Render Key Changes section
	if keyChanges != "" {
		b.WriteString(headerStyle.Render("Key Changes"))
		b.WriteString("\n")
		lineNum++

		changeLines := strings.Split(keyChanges, "\n")
		for _, line := range changeLines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			// Handle bullet points
			if strings.HasPrefix(line, "- ") {
				line = line[2:]
			}
			// Extract bold part as title if present
			if strings.Contains(line, "**") {
				parts := strings.SplitN(line, "**", 3)
				if len(parts) >= 3 {
					title := parts[1]
					rest := strings.TrimPrefix(parts[2], ":")
					rest = strings.TrimSpace(rest)
					b.WriteString(additionStyle.Render("  • " + title + ": "))
					// Truncate rest if too long
					if len(rest) > textWidth-len(title)-10 {
						rest = rest[:textWidth-len(title)-13] + "..."
					}
					b.WriteString(fileStyle.Render(rest))
					b.WriteString("\n")
					lineNum++
					continue
				}
			}
			// Plain bullet
			if len(line) > textWidth-4 {
				line = line[:textWidth-7] + "..."
			}
			b.WriteString(fileStyle.Render("  • " + stripMarkdownBold(line)))
			b.WriteString("\n")
			lineNum++
		}
		b.WriteString("\n")
		lineNum++
	}

	// Render Impact section (compact)
	if impact != "" {
		b.WriteString(headerStyle.Render("Impact"))
		b.WriteString("\n")
		lineNum++

		impactLines := strings.Split(impact, "\n")
		for _, line := range impactLines {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			// Handle bullet points with bold
			if strings.HasPrefix(line, "- ") {
				line = line[2:]
			}
			line = stripMarkdownBold(line)
			// Truncate if too long
			if len(line) > textWidth-4 {
				line = line[:textWidth-7] + "..."
			}
			b.WriteString(statsStyle.Render("  " + line))
			b.WriteString("\n")
			lineNum++
		}
		b.WriteString("\n")
		lineNum++
	}

	// Render per-domain analyses (collapsible)
	if len(m.analysis.DomainAnalyses) > 0 {
		b.WriteString(headerStyle.Render(fmt.Sprintf("Domain Details (%d domains)", len(m.analysis.DomainAnalyses))))
		b.WriteString("\n\n")
		lineNum += 2

		// Sort domains for consistent display
		var domains []string
		for domain := range m.analysis.DomainAnalyses {
			domains = append(domains, domain)
		}
		sort.Strings(domains)

		for _, domain := range domains {
			domainAnalysis := m.analysis.DomainAnalyses[domain]
			isExpanded := m.expandedDomains["analysis:"+domain]
			marker := "▶"
			if isExpanded {
				marker = "▼"
			}

			// Count lines in domain analysis for stats
			contentLines := strings.Split(domainAnalysis.Content, "\n")
			lineCount := 0
			for _, l := range contentLines {
				if strings.TrimSpace(l) != "" {
					lineCount++
				}
			}

			// Render domain line with cursor
			cursorPrefix := "  "
			if lineNum == m.cursor {
				cursorPrefix = "> "
			}

			domainLine := fmt.Sprintf("%s%s %s  (%d items)", cursorPrefix, marker, domain, lineCount)

			if lineNum == m.cursor {
				b.WriteString(cursorStyle.Render(domainLine))
			} else {
				b.WriteString(domainStyle.Render(domainLine))
			}
			b.WriteString("\n")
			lineNum++

			if isExpanded {
				// Parse and render domain content with proper styling
				for _, line := range contentLines {
					line = strings.TrimSpace(line)
					if line == "" {
						continue
					}

					// Skip the "# Domain:" title line
					if strings.HasPrefix(line, "# Domain:") {
						continue
					}

					// Handle section headers (## Summary, ## Changes by Component, etc.)
					if strings.HasPrefix(line, "## ") {
						sectionTitle := strings.TrimPrefix(line, "## ")
						b.WriteString(componentStyle.Render("  " + sectionTitle))
						b.WriteString("\n")
						lineNum++
						continue
					}

					// Handle subsection headers (### component-name)
					if strings.HasPrefix(line, "### ") {
						subTitle := strings.TrimPrefix(line, "### ")
						b.WriteString(additionStyle.Render("    " + subTitle))
						b.WriteString("\n")
						lineNum++
						continue
					}

					// Handle bold text at start of line (feature names)
					line = stripMarkdownBold(line)

					// Truncate long lines
					displayLine := line
					if len(displayLine) > textWidth-6 {
						displayLine = displayLine[:textWidth-9] + "..."
					}

					b.WriteString(fileStyle.Render("    " + displayLine))
					b.WriteString("\n")
					lineNum++
				}
				b.WriteString("\n")
				lineNum++
			}
		}
	}

	// Render Recommendations (if present and not empty)
	if recommendations != "" && len(recommendations) > 10 {
		b.WriteString(headerStyle.Render("Recommendations"))
		b.WriteString("\n")
		lineNum++

		recClean := stripMarkdownBold(recommendations)
		for _, line := range wrapText(recClean, textWidth) {
			b.WriteString(descStyle.Render("  " + line))
			b.WriteString("\n")
			lineNum++
		}
	}

	// Footer
	b.WriteString("\n")
	b.WriteString(footerStyle.Render("enter expand/collapse  •  a re-analyze  •  s raw diff  •  q quit"))

	return b.String()
}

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
		b.WriteString("Loading...\n")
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

	// Title (always visible)
	b.WriteString(titleStyle.Render(projectName + " - Flow View"))
	b.WriteString("\n\n")

	if m.system == nil {
		b.WriteString("No system data\n")
		return b.String()
	}

	if len(m.system.Flows) == 0 {
		b.WriteString("No flows defined\n\n")
		b.WriteString(descStyle.Render("Run 'architect infer' to auto-generate flows using AI\n"))
		b.WriteString("\n")
		b.WriteString(footerStyle.Render("r refresh  •  3 flow  •  q quit"))
		return b.String()
	}

	// Calculate viewport
	headerLines := 3
	footerLines := 2
	viewportHeight := m.height - headerLines - footerLines
	if viewportHeight < 10 {
		viewportHeight = 40 // Default if no terminal size
	}

	// Get visible range from lineMap
	startLine := m.viewportOffset
	endLine := startLine + viewportHeight
	if startLine < headerLines {
		startLine = headerLines
	}
	if endLine > len(m.lineMap) {
		endLine = len(m.lineMap)
	}

	// Render only visible lines based on lineMap
	for lineIdx := startLine; lineIdx < endLine; lineIdx++ {
		if lineIdx >= len(m.lineMap) {
			break
		}
		item := m.lineMap[lineIdx]

		cursorPrefix := "  "
		if lineIdx == m.cursor {
			cursorPrefix = "> "
		}

		var line string
		switch item.Type {
		case "domain":
			// Flow header
			flow, ok := m.system.Flows[item.Domain]
			if !ok {
				continue
			}
			isExpanded := m.expandedDomains[item.Domain]
			marker := "▶"
			if isExpanded {
				marker = "▼"
			}
			line = fmt.Sprintf("%s%s %s  (%d steps)", cursorPrefix, marker, flow.Name, len(flow.Steps))
			if lineIdx == m.cursor {
				b.WriteString(cursorStyle.Render(line))
			} else {
				b.WriteString(domainStyle.Render(line))
			}

		case "description":
			// Flow description
			flow, ok := m.system.Flows[item.Domain]
			if ok && flow.Description != "" {
				b.WriteString(descStyle.Render("    " + flow.Description))
			}

		case "truncated":
			// Truncation notice for files
			b.WriteString(descStyle.Render("        ... more files (limited to 20)"))

		case "component":
			// Step in flow - not expandable (use Domain View for files)
			step := item.Component
			flowName := item.Domain
			flow, ok := m.system.Flows[flowName]
			if !ok {
				continue
			}

			// Find step index
			stepIdx := 0
			for i, s := range flow.Steps {
				if s == step {
					stepIdx = i
					break
				}
			}
			arrow := "→"
			if stepIdx == len(flow.Steps)-1 {
				arrow = "✓"
			}

			// Get layer and file count
			parts := strings.Split(step, "/")
			fileCount := 0
			var layer string
			if len(parts) == 2 {
				if d, ok := m.system.Domains[parts[0]]; ok {
					if c, ok := d.Components[parts[1]]; ok {
						layer = c.Layer
						if m.index != nil {
							for _, info := range m.index.Files {
								if info.Domain == parts[0] && info.Component == parts[1] {
									fileCount++
								}
							}
						}
					}
				}
			}

			layerInfo := ""
			if layer != "" {
				layerInfo = fmt.Sprintf(" [%s]", layer)
			}

			stepCursor := "    "
			if lineIdx == m.cursor {
				stepCursor = "  > "
			}
			// No expand marker - steps don't expand to files in Flow View
			line = fmt.Sprintf("%s%d. %s %s%s (%d files)", stepCursor, stepIdx+1, arrow, step, layerInfo, fileCount)
			if lineIdx == m.cursor {
				b.WriteString(cursorStyle.Render(line))
			} else {
				b.WriteString(componentStyle.Render(line))
			}

		case "file":
			// Files only shown in Diff by Flow view for changed files
			fileCursor := "        "
			if lineIdx == m.cursor {
				fileCursor = "      > "
			}
			line = fmt.Sprintf("%s📄 %s", fileCursor, item.File)
			if lineIdx == m.cursor {
				b.WriteString(cursorStyle.Render(line))
			} else {
				b.WriteString(fileStyle.Render(line))
			}

		case "empty":
			// Empty line
		}
		b.WriteString("\n")
	}

	// Scroll indicator
	totalLines := len(m.lineMap)
	if totalLines > viewportHeight+headerLines {
		scrollPct := 0
		if totalLines > headerLines {
			scrollPct = (m.viewportOffset * 100) / (totalLines - headerLines)
		}
		scrollInfo := fmt.Sprintf("  [scroll: %d%% | %d lines]", scrollPct, totalLines-headerLines)
		b.WriteString(descStyle.Render(scrollInfo))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  j/k scroll  •  r refresh  •  q quit"))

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
		b.WriteString("Loading...\n")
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
		b.WriteString("Loading...\n")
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
		b.WriteString(descStyle.Render("Run 'architect infer' to auto-generate flows using AI\n"))
		b.WriteString("\n")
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

	// Create maps for changed components
	changedComponents := make(map[string]bool)
	changedFilesByComponent := make(map[string][]git.FileDiff)
	for _, change := range m.diff.Changes {
		if change.Domain != "" && change.Component != "" {
			key := change.Domain + "/" + change.Component
			changedComponents[key] = true
			changedFilesByComponent[key] = append(changedFilesByComponent[key], change)
		}
	}

	// Analyze which flows are affected
	affectedFlows := make(map[string][]string)
	for flowName, flow := range m.system.Flows {
		for _, step := range flow.Steps {
			if changedComponents[step] {
				affectedFlows[flowName] = append(affectedFlows[flowName], step)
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
	b.WriteString("\n\n")

	b.WriteString(headerStyle.Render(fmt.Sprintf("Flows Affected: %d/%d", len(affectedFlows), len(m.system.Flows))))
	b.WriteString("\n\n")

	// Render using lineMap for proper cursor tracking
	start, end := m.getVisibleLineRange()
	for i := start; i < end && i < len(m.lineMap); i++ {
		item := m.lineMap[i]

		switch item.Type {
		case "header", "footer", "empty":
			// Already rendered above or skip
			continue

		case "domain": // Flow line
			flow, ok := m.system.Flows[item.Domain]
			if !ok {
				continue
			}
			isExpanded := m.expandedDomains[item.Domain]
			marker := "▶"
			if isExpanded {
				marker = "▼"
			}

			cursorPrefix := "  "
			if i == m.cursor {
				cursorPrefix = "> "
			}

			affectedSteps := affectedFlows[item.Domain]
			flowLine := fmt.Sprintf("%s%s %s  (%d/%d steps affected)", cursorPrefix, marker, flow.Name, len(affectedSteps), len(flow.Steps))

			if i == m.cursor {
				b.WriteString(cursorStyle.Render(flowLine))
			} else {
				b.WriteString(domainStyle.Render(flowLine))
			}
			b.WriteString("\n")

		case "description":
			flow, ok := m.system.Flows[item.Domain]
			if ok && flow.Description != "" {
				b.WriteString(descStyle.Render("    " + flow.Description))
				b.WriteString("\n")
			}

		case "component": // Step line
			flow, ok := m.system.Flows[item.Domain]
			if !ok {
				continue
			}
			stepKey := item.Domain + "/" + item.Component
			isStepExpanded := m.expandedComponents[stepKey]
			isChanged := changedComponents[item.Component]

			// Find step index
			stepIdx := 0
			for idx, s := range flow.Steps {
				if s == item.Component {
					stepIdx = idx
					break
				}
			}

			stepMarker := "▶"
			if isStepExpanded {
				stepMarker = "▼"
			}

			arrow := "→"
			if stepIdx == len(flow.Steps)-1 {
				arrow = "✓"
			}

			stepCursorPrefix := "    "
			if i == m.cursor {
				stepCursorPrefix = "  > "
			}

			// Count changed files for this step
			changedFiles := changedFilesByComponent[item.Component]
			fileInfo := ""
			if len(changedFiles) > 0 {
				adds := 0
				dels := 0
				for _, f := range changedFiles {
					adds += f.Additions
					dels += f.Deletions
				}
				fileInfo = fmt.Sprintf(" (%d files, +%d -%d)", len(changedFiles), adds, dels)
			}

			var stepLine string
			if isChanged {
				stepLine = fmt.Sprintf("%s%d. %s %s %s ⚠️%s", stepCursorPrefix, stepIdx+1, arrow, stepMarker, item.Component, fileInfo)
			} else {
				stepLine = fmt.Sprintf("%s%d. %s   %s", stepCursorPrefix, stepIdx+1, arrow, item.Component)
			}

			if i == m.cursor {
				b.WriteString(cursorStyle.Render(stepLine))
			} else if isChanged {
				b.WriteString(additionStyle.Render(stepLine))
			} else {
				b.WriteString(componentStyle.Render(stepLine))
			}
			b.WriteString("\n")

		case "file":
			fileCursorPrefix := "        "
			if i == m.cursor {
				fileCursorPrefix = "      > "
			}

			// Show relevance indicator based on score
			relevanceIndicator := ""
			if item.Score > 0 {
				relevanceIndicator = renderRelevanceIndicator(item.Score) + " "
			}

			// Find file in diff for +/- counts
			var fileAdditions, fileDeletions int
			for _, change := range m.diff.Changes {
				if change.Path == item.File {
					fileAdditions = change.Additions
					fileDeletions = change.Deletions
					break
				}
			}

			fileLine := fmt.Sprintf("%s%s📄 %s ", fileCursorPrefix, relevanceIndicator, item.File)
			changeInfo := fmt.Sprintf("+%d -%d", fileAdditions, fileDeletions)

			if i == m.cursor {
				b.WriteString(cursorStyle.Render(fileLine))
				b.WriteString(cursorStyle.Render(changeInfo))
			} else {
				b.WriteString(fileStyle.Render(fileLine))
				b.WriteString(additionStyle.Render(fmt.Sprintf("+%d", fileAdditions)))
				b.WriteString(" ")
				b.WriteString(deletionStyle.Render(fmt.Sprintf("-%d", fileDeletions)))
			}
			b.WriteString("\n")

		case "hidden":
			hiddenCursorPrefix := "        "
			if i == m.cursor {
				hiddenCursorPrefix = "      > "
			}

			hiddenKey := item.Domain + "/" + item.Component + ":hidden"
			isExpanded := m.hiddenExpanded[hiddenKey]
			marker := "▶"
			if isExpanded {
				marker = "▼"
			}

			hiddenLine := fmt.Sprintf("%s%s %s", hiddenCursorPrefix, marker, item.File)
			if i == m.cursor {
				b.WriteString(cursorStyle.Render(hiddenLine))
			} else {
				b.WriteString(descStyle.Render(hiddenLine))
			}
			b.WriteString("\n")

		case "truncated":
			b.WriteString(descStyle.Render("        ... and more files"))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// Footer
	b.WriteString(footerStyle.Render("enter expand/collapse  •  d domain  •  l layer  •  f flow  •  q quit"))

	return b.String()
}

// renderRelevanceIndicator shows a visual indicator of file relevance
func renderRelevanceIndicator(score float64) string {
	// Use filled/empty circles to show relevance (5 circles max)
	filled := int(score * 5)
	if filled < 0 {
		filled = 0
	}
	if filled > 5 {
		filled = 5
	}
	empty := 5 - filled

	result := ""
	for i := 0; i < filled; i++ {
		result += "●"
	}
	for i := 0; i < empty; i++ {
		result += "○"
	}
	return result
}
