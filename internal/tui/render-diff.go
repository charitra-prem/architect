package tui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chati/architect/internal/ai"
	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

// handleExpandCollapse handles expand/collapse for the current cursor line
func (m Model) handleExpandCollapse() Model {
	if m.cursor < 0 || m.cursor >= len(m.lineMap) {
		return m
	}

	item := m.lineMap[m.cursor]

	switch item.Type {
	case "domain":
		// Domain key might be "analysis:domain" for analysis view
		m.expandedDomains[item.Domain] = !m.expandedDomains[item.Domain]
		m = m.rebuildLineMapForCurrentView(false)
	case "component":
		key := item.Domain + "/" + item.Component
		m.expandedComponents[key] = !m.expandedComponents[key]
		m = m.rebuildLineMapForCurrentView(false)
	case "hidden":
		// Toggle hidden files section expansion
		hiddenKey := item.Domain + "/" + item.Component + ":hidden"
		m.hiddenExpanded[hiddenKey] = !m.hiddenExpanded[hiddenKey]
		m = m.rebuildLineMapForCurrentView(false)
	}

	return m
}

// rebuildLineMapForCurrentView rebuilds the lineMap for the current view
func (m Model) rebuildLineMapForCurrentView(resetCursor bool) Model {
	switch m.currentView {
	case DomainView:
		return m.rebuildLineMapForDomain(resetCursor)
	case DiffView:
		// Check if showing analysis view
		if m.showAnalysis {
			return m.rebuildLineMapForAnalysis(resetCursor)
		}
		// Dispatch based on diff grouping mode
		switch m.diffGrouping {
		case DiffByDomain:
			return m.rebuildLineMap(resetCursor)
		case DiffByLayer:
			return m.rebuildLineMapForDiffByLayer(resetCursor)
		case DiffByFlow:
			return m.rebuildLineMapForDiffByFlow(resetCursor)
		case DiffByTimeline:
			return m.rebuildLineMapForTimeline(resetCursor)
		default:
			return m.rebuildLineMap(resetCursor)
		}
	case LayerView:
		return m.rebuildLineMapForLayer(resetCursor)
	case FlowView:
		return m.rebuildLineMapForFlow(resetCursor)
	case MatrixView:
		return m.rebuildLineMapForMatrix(resetCursor)
	case SessionView:
		return m.rebuildLineMapForSessions(resetCursor)
	case FilesView:
		return m.rebuildLineMapForFiles(resetCursor)
	default:
		return m
	}
}

// rebuildLineMap rebuilds the line map based on current state
// If resetCursor is true, cursor is reset to first selectable line
func (m Model) rebuildLineMap(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	if m.diff == nil || m.system == nil {
		return m
	}

	// Group changes by domain
	changesByDomain := make(map[string][]git.FileDiff)
	for _, change := range m.diff.Changes {
		domain := change.Domain
		if domain == "" {
			domain = "uncategorized"
		}
		changesByDomain[domain] = append(changesByDomain[domain], change)
	}

	// Sort domains
	domainNames := make([]string, 0, len(changesByDomain))
	for name := range changesByDomain {
		domainNames = append(domainNames, name)
	}
	sortStrings(domainNames)

	// Add placeholder lines for header (title + summary)
	for i := 0; i < 10; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	// Build line map for domains/components
	for _, domainName := range domainNames {
		// Domain header line
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: domainName,
		})

		if m.expandedDomains[domainName] {
			changes := changesByDomain[domainName]

			// Group by component
			changesByComponent := make(map[string][]git.FileDiff)
			for _, change := range changes {
				component := change.Component
				if component == "" {
					component = "uncategorized"
				}
				changesByComponent[component] = append(changesByComponent[component], change)
			}

			// Sort components
			componentNames := make([]string, 0, len(changesByComponent))
			for name := range changesByComponent {
				componentNames = append(componentNames, name)
			}
			sortStrings(componentNames)

			for _, componentName := range componentNames {
				compChanges := changesByComponent[componentName]

				// Component header line
				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    domainName,
					Component: componentName,
				})

				if m.expandedComponents[domainName+"/"+componentName] {
					// File lines
					for _, change := range compChanges {
						m.lineMap = append(m.lineMap, LineItem{
							Type:      "file",
							Domain:    domainName,
							Component: componentName,
							File:      change.Path,
						})
					}
				}
			}

			// Empty line after domain
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			// Reset cursor to first selectable line (when switching views)
			m.cursor = firstSelectable
		} else {
			// Preserve cursor position if valid, otherwise reset
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			// Ensure cursor is on a selectable line
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

// rebuildLineMapForDomain rebuilds the line map for domain view
// If resetCursor is true, cursor is reset to first selectable line
func (m Model) rebuildLineMapForDomain(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	if m.system == nil {
		return m
	}

	// Add placeholder lines for header (title + stats)
	// Title + "\n\n" + Stats + "\n\n" = 4 lines total
	for i := 0; i < 4; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	// Sort domains
	domainNames := make([]string, 0, len(m.system.Domains))
	for name := range m.system.Domains {
		domainNames = append(domainNames, name)
	}
	sortStrings(domainNames)

	// Build line map for domains/components
	for _, domainName := range domainNames {
		domain := m.system.Domains[domainName]

		// Domain header line
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: domainName,
		})

		if m.expandedDomains[domainName] {
			// Description line (if present)
			if domain.Description != "" {
				m.lineMap = append(m.lineMap, LineItem{Type: "description"})
			}

			// Sort components
			compNames := make([]string, 0, len(domain.Components))
			for name := range domain.Components {
				compNames = append(compNames, name)
			}
			sortStrings(compNames)

			// Component lines
			for _, compName := range compNames {
				comp := domain.Components[compName]

				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    domainName,
					Component: compName,
				})

				// Component description line (if present)
				if comp.Description != "" {
					m.lineMap = append(m.lineMap, LineItem{Type: "description"})
				}

				// If component is expanded, show files
				key := domainName + "/" + compName
				if m.expandedComponents[key] {
					// Get actual files from index, not glob patterns
					var actualFiles []string
					if m.index != nil && m.index.Components != nil {
						if compInfo, ok := m.index.Components[key]; ok {
							actualFiles = compInfo.Files
						}
					}

					// Fallback to patterns if index doesn't have files
					if len(actualFiles) == 0 {
						actualFiles = comp.Files
					}

					for _, filePath := range actualFiles {
						m.lineMap = append(m.lineMap, LineItem{
							Type:      "file",
							Domain:    domainName,
							Component: compName,
							File:      filePath,
						})
					}
				}
			}

			// Empty line after domain
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			// Reset cursor to first selectable line (when switching views)
			m.cursor = firstSelectable
		} else {
			// Preserve cursor position if valid, otherwise reset
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			// Ensure cursor is on a selectable line
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

// Stub implementations for other views (to be implemented later)

func (m Model) rebuildLineMapForLayer(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	if m.system == nil {
		return m
	}

	// Add placeholder lines for header
	for i := 0; i < 3; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	// Group components by layer
	componentsByLayer := make(map[string][]struct {
		Domain    string
		Component string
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
			}{domainName, compName})
		}
	}

	// Get layers in order
	layerOrder := m.system.Layers
	if len(layerOrder) == 0 {
		for layer := range componentsByLayer {
			layerOrder = append(layerOrder, layer)
		}
		sortStrings(layerOrder)
	}

	// Build line map for layers/components
	for _, layerName := range layerOrder {
		components, hasComponents := componentsByLayer[layerName]
		if !hasComponents {
			continue
		}

		// Layer line (reuse domain type)
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: layerName,
		})

		if m.expandedDomains[layerName] {
			// Sort components
			sort.Slice(components, func(i, j int) bool {
				if components[i].Domain == components[j].Domain {
					return components[i].Component < components[j].Component
				}
				return components[i].Domain < components[j].Domain
			})

			for _, comp := range components {
				domain := m.system.Domains[comp.Domain]
				compInfo := domain.Components[comp.Component]
				fullName := comp.Domain + "/" + comp.Component

				// Component line
				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    comp.Domain,
					Component: comp.Component,
				})

				// Description line
				if compInfo.Description != "" {
					m.lineMap = append(m.lineMap, LineItem{Type: "description"})
				}

				// Files if expanded
				if m.expandedComponents[fullName] {
					var actualFiles []string
					if m.index != nil && m.index.Components != nil {
						if indexComp, ok := m.index.Components[fullName]; ok {
							actualFiles = indexComp.Files
						}
					}
					if len(actualFiles) == 0 {
						actualFiles = compInfo.Files
					}

					for _, filePath := range actualFiles {
						m.lineMap = append(m.lineMap, LineItem{
							Type:      "file",
							Domain:    comp.Domain,
							Component: comp.Component,
							File:      filePath,
						})
					}
				}
			}

			// Empty line after layer
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			m.cursor = firstSelectable
		} else {
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

func (m Model) rebuildLineMapForFlow(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	if m.system == nil {
		return m
	}

	// Add placeholder lines for header
	for i := 0; i < 3; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	if len(m.system.Flows) == 0 {
		m.lineMap = append(m.lineMap, LineItem{Type: "footer"})
		return m
	}

	// Sort flow names
	flowNames := make([]string, 0, len(m.system.Flows))
	for name := range m.system.Flows {
		flowNames = append(flowNames, name)
	}
	sortStrings(flowNames)

	// Build line map for flows with 3-level hierarchy
	for _, flowName := range flowNames {
		flow := m.system.Flows[flowName]

		// Flow line (type "domain")
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: flowName,
		})

		if m.expandedDomains[flowName] {
			// Description line (not selectable)
			if flow.Description != "" {
				m.lineMap = append(m.lineMap, LineItem{Type: "description", Domain: flowName})
			}

			// Step lines (type "component") - NOT expandable in Flow View (use Domain View for files)
			for _, step := range flow.Steps {
				parts := strings.Split(step, "/")
				if len(parts) != 2 {
					continue
				}

				// Step line - no file expansion in Flow View
				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    flowName, // Use flow name as "domain" for expand key
					Component: step,     // Full step path as component
				})
			}

			// Empty line after flow
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			m.cursor = firstSelectable
		} else {
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

func (m Model) rebuildLineMapForMatrix(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)
	// TODO: Implement matrix view lineMap
	m.cursor = 0
	return m
}

func (m Model) rebuildLineMapForFiles(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)
	// TODO: Implement files view lineMap
	m.cursor = 0
	return m
}

func (m Model) rebuildLineMapForDiffByLayer(resetCursor bool) Model {
	// Similar to rebuildLineMap but groups by layer
	m.lineMap = make([]LineItem, 0)

	if m.diff == nil || m.system == nil {
		return m
	}

	// Add placeholder lines for header
	for i := 0; i < 10; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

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

	// Add uncategorized if exists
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

	// Build line map
	for _, layerName := range layerOrder {
		changes, hasChanges := changesByLayer[layerName]
		if !hasChanges {
			continue
		}

		// Layer line (use domain type)
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: layerName,
		})

		if m.expandedDomains[layerName] {
			// Group by component
			changesByComponent := make(map[string][]git.FileDiff)
			for _, change := range changes {
				key := change.Domain + "/" + change.Component
				if change.Component == "" {
					key = change.Domain + "/uncategorized"
				}
				changesByComponent[key] = append(changesByComponent[key], change)
			}

			componentNames := make([]string, 0, len(changesByComponent))
			for name := range changesByComponent {
				componentNames = append(componentNames, name)
			}
			sortStrings(componentNames)

			for _, componentName := range componentNames {
				compChanges := changesByComponent[componentName]

				// Component line
				parts := strings.Split(componentName, "/")
				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    parts[0],
					Component: parts[1],
				})

				if m.expandedComponents[componentName] {
					// File lines
					for _, change := range compChanges {
						m.lineMap = append(m.lineMap, LineItem{
							Type:      "file",
							Domain:    parts[0],
							Component: parts[1],
							File:      change.Path,
						})
					}
				}
			}

			// Empty line after layer
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line and reset cursor
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" || item.Type == "component" || item.Type == "file" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			m.cursor = firstSelectable
		} else {
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

func (m Model) rebuildLineMapForAnalysis(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	if m.analysis == nil {
		// No analysis yet, no navigation needed
		return m
	}

	// Count header lines (varies based on content, approximate)
	// We'll add placeholder header lines for the summary section
	// This is a rough estimate - actual rendering may differ
	headerLines := 15 // Approximate for summary + key changes + impact sections
	for i := 0; i < headerLines; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	// Sort domains for consistent display
	var domains []string
	for domain := range m.analysis.DomainAnalyses {
		domains = append(domains, domain)
	}
	sort.Strings(domains)

	// Build line map for domains
	for _, domain := range domains {
		// Domain line - use "analysis:domain" as key for expand state
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: "analysis:" + domain, // Prefix to distinguish from other views
		})

		if m.expandedDomains["analysis:"+domain] {
			// Add lines for the domain content
			domainAnalysis := m.analysis.DomainAnalyses[domain]
			contentLines := strings.Split(domainAnalysis.Content, "\n")
			for _, line := range contentLines {
				line = strings.TrimSpace(line)
				if line == "" || strings.HasPrefix(line, "# Domain:") {
					continue
				}
				// Each content line is not selectable
				m.lineMap = append(m.lineMap, LineItem{Type: "description"})
			}

			// Empty line after expanded domain
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			m.cursor = firstSelectable
		} else {
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

func (m Model) rebuildLineMapForDiffByFlow(resetCursor bool) Model {
	m.lineMap = make([]LineItem, 0)

	if m.diff == nil || m.system == nil {
		return m
	}

	// Add placeholder lines for header
	for i := 0; i < 10; i++ {
		m.lineMap = append(m.lineMap, LineItem{Type: "header"})
	}

	if len(m.system.Flows) == 0 {
		m.lineMap = append(m.lineMap, LineItem{Type: "footer"})
		return m
	}

	// Create maps for changed components and files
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

	// Sort flow names
	flowNames := make([]string, 0, len(m.system.Flows))
	for name := range m.system.Flows {
		flowNames = append(flowNames, name)
	}
	sortStrings(flowNames)

	// Build line map for flows with 3-level hierarchy
	for _, flowName := range flowNames {
		flow := m.system.Flows[flowName]
		affectedSteps := affectedFlows[flowName]

		if len(affectedSteps) == 0 {
			continue
		}

		// Flow line (use domain type)
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: flowName,
		})

		if m.expandedDomains[flowName] {
			// Description line
			if flow.Description != "" {
				m.lineMap = append(m.lineMap, LineItem{Type: "description", Domain: flowName})
			}

			// Step lines - each step is expandable
			for _, step := range flow.Steps {
				// Step line (use flowName as domain for expand key)
				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    flowName,
					Component: step,
				})

				// If step is expanded and has changed files, show them with relevance filtering
				stepKey := flowName + "/" + step
				if m.expandedComponents[stepKey] {
					changedFiles := changedFilesByComponent[step]
					parts := strings.Split(step, "/")
					domain := ""
					comp := ""
					if len(parts) == 2 {
						domain = parts[0]
						comp = parts[1]
					}

					// Get relevance-scored files (or use heuristic if no scorer)
					relevantFiles, hiddenFiles := m.getRelevantFilesForStep(flow, flowName, step, changedFiles)

					// Show relevant files with scores
					for _, rf := range relevantFiles {
						m.lineMap = append(m.lineMap, LineItem{
							Type:      "file",
							Domain:    domain,
							Component: comp,
							File:      rf.Path,
							Score:     rf.Score,
							Reasoning: rf.Reasoning,
						})
					}

					// Show hidden files section if there are any
					if len(hiddenFiles) > 0 {
						hiddenKey := stepKey + ":hidden"
						m.lineMap = append(m.lineMap, LineItem{
							Type:      "hidden",
							Domain:    flowName,
							Component: step,
							File:      fmt.Sprintf("%d files hidden (low relevance)", len(hiddenFiles)),
						})

						// If hidden section is expanded, show those files too
						if m.hiddenExpanded[hiddenKey] {
							for _, hf := range hiddenFiles {
								m.lineMap = append(m.lineMap, LineItem{
									Type:      "file",
									Domain:    domain,
									Component: comp,
									File:      hf.Path,
									Score:     hf.Score,
									Reasoning: hf.Reasoning,
								})
							}
						}
					}
				}
			}

			// Empty line after flow
			m.lineMap = append(m.lineMap, LineItem{Type: "empty"})
		}
	}

	// Footer line
	m.lineMap = append(m.lineMap, LineItem{Type: "footer"})

	// Find first selectable line
	firstSelectable := -1
	for i, item := range m.lineMap {
		if item.Type == "domain" || item.Type == "component" || item.Type == "file" || item.Type == "hidden" {
			firstSelectable = i
			break
		}
	}

	if firstSelectable != -1 {
		if resetCursor {
			m.cursor = firstSelectable
		} else {
			if m.cursor >= len(m.lineMap) || m.cursor < firstSelectable {
				m.cursor = firstSelectable
			}
			if m.cursor < len(m.lineMap) {
				item := m.lineMap[m.cursor]
				if item.Type == "header" || item.Type == "footer" || item.Type == "empty" || item.Type == "description" {
					m.cursor = firstSelectable
				}
			}
		}
	}

	return m
}

// getRelevantFilesForStep returns files split into relevant and hidden based on flow relevance
func (m Model) getRelevantFilesForStep(flow model.Flow, flowName, step string, files []git.FileDiff) (relevant, hidden []ai.FileRelevance) {
	if len(files) == 0 {
		return nil, nil
	}

	cacheKey := flowName + ":" + step

	// Check if we have cached relevance scores
	if cached, ok := m.relevanceCache[cacheKey]; ok {
		return filterByThreshold(cached, 0.3)
	}

	// For now, always use heuristic scoring for speed
	// LLM scoring can be enabled later with async loading
	scores := heuristicScoreFiles(flow, files)
	m.relevanceCache[cacheKey] = scores
	return filterByThreshold(scores, 0.3)
}

// filterByThreshold splits files into relevant and hidden based on score threshold
func filterByThreshold(scores []ai.FileRelevance, threshold float64) (relevant, hidden []ai.FileRelevance) {
	for _, s := range scores {
		if s.Score >= threshold {
			relevant = append(relevant, s)
		} else {
			hidden = append(hidden, s)
		}
	}
	return relevant, hidden
}

// heuristicScoreFiles provides simple path-based scoring without LLM
func heuristicScoreFiles(flow model.Flow, files []git.FileDiff) []ai.FileRelevance {
	keywords := extractFlowKeywords(flow.Name + " " + flow.Description)

	scores := make([]ai.FileRelevance, len(files))
	for i, file := range files {
		pathLower := strings.ToLower(file.Path)

		// Count keyword matches
		matches := 0
		for _, kw := range keywords {
			if strings.Contains(pathLower, kw) {
				matches++
			}
		}

		// Calculate base score from matches
		score := 0.0
		if len(keywords) > 0 {
			score = float64(matches) / float64(len(keywords))
		}

		// Boost score for certain patterns
		if strings.Contains(pathLower, "index.") || strings.Contains(pathLower, "main.") {
			score = score + 0.2
		}

		// Give a minimum score to all files since they're part of a changed component
		// that's in the flow - they're at least tangentially relevant
		if score < 0.15 {
			score = 0.15
		}

		if score > 1.0 {
			score = 1.0
		}

		reasoning := "Part of flow component"
		if matches > 0 {
			reasoning = fmt.Sprintf("Matched %d keywords", matches)
		}

		scores[i] = ai.FileRelevance{
			Path:      file.Path,
			Score:     score,
			Reasoning: reasoning,
		}
	}

	return scores
}

// extractFlowKeywords extracts relevant keywords from text
func extractFlowKeywords(text string) []string {
	text = strings.ToLower(text)

	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "and": true, "or": true,
		"to": true, "for": true, "of": true, "in": true, "on": true,
		"with": true, "flow": true, "user": true, "data": true,
	}

	// Important short keywords to always include
	shortKeywords := map[string]bool{
		"ai": true, "ui": true, "db": true, "api": true,
	}

	words := strings.FieldsFunc(text, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	})

	var keywords []string
	seen := make(map[string]bool)
	for _, w := range words {
		// Include if it's at least 3 chars, or if it's an important short keyword
		if (len(w) >= 3 || shortKeywords[w]) && !stopWords[w] && !seen[w] {
			seen[w] = true
			keywords = append(keywords, w)
		}
	}

	// Add synonyms for common patterns
	synonyms := map[string][]string{
		"ai":        {"chat", "assistant", "llm", "gpt", "claude"},
		"assistant": {"chat", "ai", "bot"},
		"audio":     {"sound", "voice", "speech", "transcribe"},
		"calendar":  {"schedule", "meeting", "event"},
		"export":    {"download", "save"},
		"sync":      {"synchron", "storage"},
		"note":      {"notes", "document", "meeting"},
	}

	// Add synonyms for matched keywords
	for _, kw := range keywords {
		if syns, ok := synonyms[kw]; ok {
			for _, syn := range syns {
				if !seen[syn] {
					seen[syn] = true
					keywords = append(keywords, syn)
				}
			}
		}
	}

	return keywords
}
