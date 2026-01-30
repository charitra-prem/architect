package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// MatrixCell represents a single cell in the domain × layer matrix
type MatrixCell struct {
	Domain         string
	Layer          string
	ComponentCount int
	Components     []string // List of component names
	Changed        bool     // Has changes in current diff
	Additions      int
	Deletions      int
}

// matrixCellStyle for different states
var (
	matrixHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("99")).
				Width(10).
				Align(lipgloss.Center)

	matrixCellNormalStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252")).
				Width(10).
				Align(lipgloss.Center)

	matrixCellChangedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("120")).
				Bold(true).
				Width(10).
				Align(lipgloss.Center)

	matrixCellEmptyStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240")).
				Width(10).
				Align(lipgloss.Center)

	matrixRowHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("141")).
				Width(14).
				Align(lipgloss.Left)

	matrixSelectedStyle = lipgloss.NewStyle().
				Background(lipgloss.Color("240")).
				Foreground(lipgloss.Color("255")).
				Width(10).
				Align(lipgloss.Center)

	matrixLegendStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("245")).
				Italic(true)

	matrixDrillHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("117")).
				Bold(true)

	matrixDrillItemStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))
)

// buildMatrixData builds the matrix data structure from system and diff
func (m Model) buildMatrixData() ([][]MatrixCell, []string, []string) {
	if m.system == nil {
		return nil, nil, nil
	}

	// Collect all domains and layers
	domainSet := make(map[string]bool)
	layerSet := make(map[string]bool)

	for domainName, domain := range m.system.Domains {
		domainSet[domainName] = true
		for _, comp := range domain.Components {
			if comp.Layer != "" {
				layerSet[comp.Layer] = true
			}
		}
	}

	// Sort domains and layers
	domains := make([]string, 0, len(domainSet))
	for d := range domainSet {
		domains = append(domains, d)
	}
	sort.Strings(domains)

	// Use system-defined layer order, or fallback to sorted
	layers := m.system.Layers
	if len(layers) == 0 {
		layers = make([]string, 0, len(layerSet))
		for l := range layerSet {
			layers = append(layers, l)
		}
		sort.Strings(layers)
	}

	// Build changed components set from diff
	changedComponents := make(map[string]struct {
		Additions int
		Deletions int
	})
	if m.diff != nil {
		for _, change := range m.diff.Changes {
			if change.Domain != "" && change.Component != "" {
				key := change.Domain + "/" + change.Component
				existing := changedComponents[key]
				existing.Additions += change.Additions
				existing.Deletions += change.Deletions
				changedComponents[key] = existing
			}
		}
	}

	// Build the matrix
	matrix := make([][]MatrixCell, len(domains))
	for i, domain := range domains {
		matrix[i] = make([]MatrixCell, len(layers))
		for j, layer := range layers {
			cell := MatrixCell{
				Domain:     domain,
				Layer:      layer,
				Components: []string{},
			}

			// Find components in this domain with this layer
			if d, ok := m.system.Domains[domain]; ok {
				for compName, comp := range d.Components {
					if comp.Layer == layer {
						cell.Components = append(cell.Components, compName)
						cell.ComponentCount++

						// Check if changed
						fullName := domain + "/" + compName
						if stats, ok := changedComponents[fullName]; ok {
							cell.Changed = true
							cell.Additions += stats.Additions
							cell.Deletions += stats.Deletions
						}
					}
				}
				sort.Strings(cell.Components)
			}

			matrix[i][j] = cell
		}
	}

	return matrix, domains, layers
}

// renderMatrixView renders the domain × layer matrix view
func renderMatrixView(m Model) string {
	var b strings.Builder

	projectName := "Unknown Project"
	if m.system != nil && m.system.Project.Name != "" {
		projectName = m.system.Project.Name
	}

	// Title
	b.WriteString(titleStyle.Render(projectName + " - Matrix View"))
	b.WriteString("\n\n")

	if m.system == nil {
		b.WriteString("No system data\n")
		return b.String()
	}

	if len(m.system.Domains) == 0 {
		b.WriteString("No domains defined\n\n")
		b.WriteString(footerStyle.Render("1-4 views  •  q quit"))
		return b.String()
	}

	// Build matrix data
	matrix, domains, layers := m.buildMatrixData()
	if matrix == nil {
		b.WriteString("Could not build matrix\n")
		return b.String()
	}

	// Calculate totals
	totalComponents := 0
	changedDomains := make(map[string]bool)
	changedLayers := make(map[string]bool)

	for i := range matrix {
		for j := range matrix[i] {
			totalComponents += matrix[i][j].ComponentCount
			if matrix[i][j].Changed {
				changedDomains[domains[i]] = true
				changedLayers[layers[j]] = true
			}
		}
	}

	// Stats line
	b.WriteString(headerStyle.Render("Domain × Layer Coverage Matrix"))
	b.WriteString("\n")
	if m.diff != nil && len(m.diff.Changes) > 0 {
		b.WriteString(statsStyle.Render(fmt.Sprintf(
			"%d domains  •  %d layers  •  %d components  •  %d domains changed",
			len(domains), len(layers), totalComponents, len(changedDomains),
		)))
	} else {
		b.WriteString(statsStyle.Render(fmt.Sprintf(
			"%d domains  •  %d layers  •  %d components",
			len(domains), len(layers), totalComponents,
		)))
	}
	b.WriteString("\n\n")

	// Render matrix header row
	b.WriteString(matrixRowHeaderStyle.Render(""))
	b.WriteString("│")
	for _, layer := range layers {
		// Truncate layer name if needed
		displayLayer := layer
		if len(displayLayer) > 8 {
			displayLayer = displayLayer[:7] + "…"
		}
		if changedLayers[layer] {
			b.WriteString(matrixCellChangedStyle.Render(displayLayer))
		} else {
			b.WriteString(matrixHeaderStyle.Render(displayLayer))
		}
		b.WriteString("│")
	}
	b.WriteString(matrixHeaderStyle.Render("Σ"))
	b.WriteString("\n")

	// Separator line
	b.WriteString(strings.Repeat("─", 14))
	b.WriteString("┼")
	for range layers {
		b.WriteString(strings.Repeat("─", 10))
		b.WriteString("┼")
	}
	b.WriteString(strings.Repeat("─", 10))
	b.WriteString("\n")

	// Render rows
	for i, domain := range domains {
		// Row header (domain name)
		displayDomain := domain
		if len(displayDomain) > 12 {
			displayDomain = displayDomain[:11] + "…"
		}
		if changedDomains[domain] {
			b.WriteString(lipgloss.NewStyle().
				Foreground(lipgloss.Color("120")).
				Bold(true).
				Width(14).
				Align(lipgloss.Left).
				Render(displayDomain))
		} else {
			b.WriteString(matrixRowHeaderStyle.Render(displayDomain))
		}
		b.WriteString("│")

		// Row total
		rowTotal := 0
		rowChanged := false

		// Cells
		for j := range layers {
			cell := matrix[i][j]
			rowTotal += cell.ComponentCount
			if cell.Changed {
				rowChanged = true
			}

			// Determine if this cell is selected
			isSelected := m.matrixRow == i && m.matrixCol == j

			// Render cell content
			var cellContent string
			if cell.ComponentCount == 0 {
				cellContent = "─"
			} else if cell.Changed {
				cellContent = fmt.Sprintf("●%d", cell.ComponentCount)
			} else {
				cellContent = fmt.Sprintf("%d", cell.ComponentCount)
			}

			// Apply style
			if isSelected {
				b.WriteString(matrixSelectedStyle.Render(cellContent))
			} else if cell.ComponentCount == 0 {
				b.WriteString(matrixCellEmptyStyle.Render(cellContent))
			} else if cell.Changed {
				b.WriteString(matrixCellChangedStyle.Render(cellContent))
			} else {
				b.WriteString(matrixCellNormalStyle.Render(cellContent))
			}
			b.WriteString("│")
		}

		// Row total
		rowTotalStr := fmt.Sprintf("%d", rowTotal)
		if rowChanged {
			rowTotalStr += " ▲"
		}
		b.WriteString(matrixCellNormalStyle.Render(rowTotalStr))
		b.WriteString("\n")
	}

	// Separator line
	b.WriteString(strings.Repeat("─", 14))
	b.WriteString("┼")
	for range layers {
		b.WriteString(strings.Repeat("─", 10))
		b.WriteString("┼")
	}
	b.WriteString(strings.Repeat("─", 10))
	b.WriteString("\n")

	// Column totals row
	b.WriteString(matrixRowHeaderStyle.Render("Σ"))
	b.WriteString("│")
	grandTotal := 0
	for j := range layers {
		colTotal := 0
		for i := range domains {
			colTotal += matrix[i][j].ComponentCount
		}
		grandTotal += colTotal
		b.WriteString(matrixCellNormalStyle.Render(fmt.Sprintf("%d", colTotal)))
		b.WriteString("│")
	}
	b.WriteString(matrixCellNormalStyle.Render(fmt.Sprintf("%d", grandTotal)))
	b.WriteString("\n\n")

	// Legend
	b.WriteString(matrixLegendStyle.Render("● changed  │  ▲ has changes  │  ─ empty"))
	b.WriteString("\n\n")

	// Drill-down section if cell is selected
	if m.matrixRow >= 0 && m.matrixRow < len(domains) &&
		m.matrixCol >= 0 && m.matrixCol < len(layers) {
		cell := matrix[m.matrixRow][m.matrixCol]
		if cell.ComponentCount > 0 {
			b.WriteString(matrixDrillHeaderStyle.Render(
				fmt.Sprintf("▼ %s × %s (%d components):",
					cell.Domain, cell.Layer, cell.ComponentCount)))
			b.WriteString("\n")

			for _, compName := range cell.Components {
				fullName := cell.Domain + "/" + compName

				// Get file count from index
				fileCount := 0
				if m.index != nil && m.index.Components != nil {
					if compInfo, ok := m.index.Components[fullName]; ok {
						fileCount = len(compInfo.Files)
					}
				}

				// Check if changed
				isChanged := false
				additions := 0
				deletions := 0
				if m.diff != nil {
					for _, change := range m.diff.Changes {
						if change.Domain == cell.Domain && change.Component == compName {
							isChanged = true
							additions += change.Additions
							deletions += change.Deletions
						}
					}
				}

				if isChanged {
					b.WriteString(additionStyle.Render(fmt.Sprintf(
						"  ● %s  [%d files]  +%d -%d",
						compName, fileCount, additions, deletions)))
				} else {
					b.WriteString(matrixDrillItemStyle.Render(fmt.Sprintf(
						"  ○ %s  [%d files]",
						compName, fileCount)))
				}
				b.WriteString("\n")
			}
		} else {
			b.WriteString(matrixLegendStyle.Render(
				fmt.Sprintf("No components in %s × %s",
					domains[m.matrixRow], layers[m.matrixCol])))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// Hotspots section (most changed)
	if m.diff != nil && len(m.diff.Changes) > 0 {
		// Count changes per component
		type componentChanges struct {
			Name      string
			Additions int
			Deletions int
		}
		changes := make(map[string]*componentChanges)
		for _, change := range m.diff.Changes {
			if change.Domain != "" && change.Component != "" {
				key := change.Domain + "/" + change.Component
				if _, ok := changes[key]; !ok {
					changes[key] = &componentChanges{Name: key}
				}
				changes[key].Additions += change.Additions
				changes[key].Deletions += change.Deletions
			}
		}

		// Sort by total changes
		sorted := make([]*componentChanges, 0, len(changes))
		for _, c := range changes {
			sorted = append(sorted, c)
		}
		sort.Slice(sorted, func(i, j int) bool {
			return (sorted[i].Additions + sorted[i].Deletions) >
				(sorted[j].Additions + sorted[j].Deletions)
		})

		// Show top 3 hotspots
		b.WriteString(headerStyle.Render("Hotspots (most changed):"))
		b.WriteString("\n")
		count := 3
		if len(sorted) < count {
			count = len(sorted)
		}
		for i := 0; i < count; i++ {
			c := sorted[i]
			b.WriteString(additionStyle.Render(fmt.Sprintf(
				"  %d. %s  ", i+1, c.Name)))
			b.WriteString(statsStyle.Render(fmt.Sprintf(
				"+%d -%d", c.Additions, c.Deletions)))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")

	// Footer
	b.WriteString(footerStyle.Render("arrows navigate  •  enter drill  •  h heatmap  •  1-4 views  •  q quit"))

	return b.String()
}

// rebuildLineMapForMatrix builds the line map for matrix view
// Matrix view uses grid navigation instead of line-based
func (m Model) rebuildLineMapForMatrixInternal(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	// Matrix view doesn't use traditional line navigation
	// Instead we use matrixRow/matrixCol for grid navigation
	if resetCursor {
		m.matrixRow = 0
		m.matrixCol = 0
	}

	return m
}

// Helper to check if we're in matrix view for navigation
func (m Model) isMatrixNavigation() bool {
	return m.currentView == MatrixView
}

// moveMatrixCursor handles arrow key navigation in matrix view
func (m Model) moveMatrixCursor(direction string) Model {
	matrix, domains, layers := m.buildMatrixData()
	if matrix == nil {
		return m
	}

	switch direction {
	case "up":
		if m.matrixRow > 0 {
			m.matrixRow--
		}
	case "down":
		if m.matrixRow < len(domains)-1 {
			m.matrixRow++
		}
	case "left":
		if m.matrixCol > 0 {
			m.matrixCol--
		}
	case "right":
		if m.matrixCol < len(layers)-1 {
			m.matrixCol++
		}
	}

	return m
}

// getSelectedMatrixCell returns the currently selected cell data
func (m Model) getSelectedMatrixCell() *MatrixCell {
	matrix, _, _ := m.buildMatrixData()
	if matrix == nil {
		return nil
	}

	if m.matrixRow >= 0 && m.matrixRow < len(matrix) &&
		m.matrixCol >= 0 && m.matrixCol < len(matrix[m.matrixRow]) {
		return &matrix[m.matrixRow][m.matrixCol]
	}
	return nil
}

// expandMatrixCell handles entering a matrix cell to see details
func (m Model) expandMatrixCell() Model {
	cell := m.getSelectedMatrixCell()
	if cell == nil || cell.ComponentCount == 0 {
		return m
	}

	// Expand the domain and switch to domain view to show components
	m.expandedDomains[cell.Domain] = true
	// Stay in matrix view but could optionally switch to domain view
	// m.currentView = DomainView
	// m = m.rebuildLineMapForCurrentView(true)

	return m
}
