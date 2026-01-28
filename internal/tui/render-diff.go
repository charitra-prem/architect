package tui

import (
	"sort"
	"strings"

	"github.com/chati/architect/internal/git"
)

// handleExpandCollapse handles expand/collapse for the current cursor line
func (m Model) handleExpandCollapse() Model {
	if m.cursor < 0 || m.cursor >= len(m.lineMap) {
		return m
	}

	item := m.lineMap[m.cursor]

	switch item.Type {
	case "domain":
		m.expandedDomains[item.Domain] = !m.expandedDomains[item.Domain]
		m = m.rebuildLineMapForCurrentView(false)
	case "component":
		key := item.Domain + "/" + item.Component
		m.expandedComponents[key] = !m.expandedComponents[key]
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
		// Dispatch based on diff grouping mode
		switch m.diffGrouping {
		case DiffByDomain:
			return m.rebuildLineMap(resetCursor)
		case DiffByLayer:
			return m.rebuildLineMapForDiffByLayer(resetCursor)
		case DiffByFlow:
			return m.rebuildLineMapForDiffByFlow(resetCursor)
		default:
			return m.rebuildLineMap(resetCursor)
		}
	case LayerView:
		return m.rebuildLineMapForLayer(resetCursor)
	case FlowView:
		return m.rebuildLineMapForFlow(resetCursor)
	case MatrixView:
		return m.rebuildLineMapForMatrix(resetCursor)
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

	// Build line map for flows
	for _, flowName := range flowNames {
		flow := m.system.Flows[flowName]

		// Flow line (reuse domain type)
		m.lineMap = append(m.lineMap, LineItem{
			Type:   "domain",
			Domain: flowName,
		})

		if m.expandedDomains[flowName] {
			// Description line
			if flow.Description != "" {
				m.lineMap = append(m.lineMap, LineItem{Type: "description"})
			}

			// Step lines (use component type)
			for _, step := range flow.Steps {
				parts := strings.Split(step, "/")
				if len(parts) != 2 {
					continue
				}

				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    parts[0],
					Component: parts[1],
				})

				// Check if component has description
				if d, ok := m.system.Domains[parts[0]]; ok {
					if c, ok := d.Components[parts[1]]; ok {
						if c.Description != "" {
							m.lineMap = append(m.lineMap, LineItem{Type: "description"})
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
		if item.Type == "domain" || item.Type == "component" {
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

	// Create a set of changed components
	changedComponents := make(map[string]bool)
	for _, change := range m.diff.Changes {
		if change.Domain != "" && change.Component != "" {
			changedComponents[change.Domain+"/"+change.Component] = true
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

	// Build line map for flows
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
				m.lineMap = append(m.lineMap, LineItem{Type: "description"})
			}

			// Step lines (use component type)
			for _, step := range flow.Steps {
				parts := strings.Split(step, "/")
				if len(parts) != 2 {
					continue
				}

				m.lineMap = append(m.lineMap, LineItem{
					Type:      "component",
					Domain:    parts[0],
					Component: parts[1],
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
		if item.Type == "domain" || item.Type == "component" {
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
