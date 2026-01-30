package discover

import (
	"fmt"
	"sort"
	"strings"
)

// DetectedFlow represents an automatically detected flow through the system
type DetectedFlow struct {
	ID          string   // Unique identifier (generated)
	Name        string   // Human-readable name
	Description string   // How the flow was detected
	EntryPoint  string   // The starting file/route
	Steps       []string // Component chain (domain/component format)
	Confidence  float64  // How confident we are in this flow (0-1)
}

// TraceFlows detects flows by tracing dependencies from entry points
func TraceFlows(graph *DependencyGraph, entryPoints []*EntryPoint, domains []*DiscoveredDomain) []*DetectedFlow {
	var flows []*DetectedFlow

	// Build component lookup
	compLookup := make(map[string]*DiscoveredComponent)
	for _, domain := range domains {
		for _, comp := range domain.Components {
			fullName := domain.Name + "/" + comp.Name
			compLookup[comp.Name] = comp
			compLookup[fullName] = comp
		}
	}

	// Trace from each entry point
	for _, ep := range entryPoints {
		if ep.Component == "" {
			continue // Skip entry points without a component
		}

		// BFS from entry point's component
		chain := traceComponentChain(graph, ep.Component, compLookup)
		if len(chain) < 2 {
			continue // Not interesting enough
		}

		// Calculate confidence based on chain length and type
		confidence := calculateConfidence(chain, ep.Type)

		flow := &DetectedFlow{
			ID:          generateFlowID(ep),
			Name:        generateFlowName(ep, chain),
			Description: fmt.Sprintf("Auto-detected from %s: %s", ep.Type, ep.Path),
			EntryPoint:  ep.Path,
			Steps:       chain,
			Confidence:  confidence,
		}

		flows = append(flows, flow)
	}

	// Deduplicate similar flows
	flows = deduplicateFlows(flows)

	// Sort by confidence (highest first)
	sort.Slice(flows, func(i, j int) bool {
		return flows[i].Confidence > flows[j].Confidence
	})

	// Limit to top flows
	maxFlows := 20
	if len(flows) > maxFlows {
		flows = flows[:maxFlows]
	}

	return flows
}

// traceComponentChain traces the dependency chain from a starting component
func traceComponentChain(graph *DependencyGraph, startComp string, compLookup map[string]*DiscoveredComponent) []string {
	var chain []string
	visited := make(map[string]bool)

	// BFS to trace dependencies
	queue := []string{startComp}
	visited[startComp] = true
	chain = append(chain, startComp)

	for len(queue) > 0 && len(chain) < 10 { // Limit chain length
		current := queue[0]
		queue = queue[1:]

		// Get component's dependencies
		compNode, ok := graph.Components[current]
		if !ok {
			continue
		}

		// Add unvisited dependencies to chain
		for _, dep := range compNode.Imports {
			if !visited[dep] {
				visited[dep] = true
				chain = append(chain, dep)
				queue = append(queue, dep)
			}
		}
	}

	return chain
}

// calculateConfidence calculates how confident we are in this flow
func calculateConfidence(chain []string, epType EntryPointType) float64 {
	// Base confidence
	confidence := 0.5

	// More steps = more confidence (up to a point)
	if len(chain) >= 3 {
		confidence += 0.1
	}
	if len(chain) >= 5 {
		confidence += 0.1
	}

	// Route entry points are more reliable
	if epType == EntryPointTypeRoute {
		confidence += 0.2
	}

	// CLI entry points are also reliable
	if epType == EntryPointTypeCLI {
		confidence += 0.15
	}

	// Cap at 0.95
	if confidence > 0.95 {
		confidence = 0.95
	}

	return confidence
}

// generateFlowID creates a unique ID for the flow
func generateFlowID(ep *EntryPoint) string {
	// Create a slug from the entry point path
	slug := strings.ReplaceAll(ep.Path, "/", "_")
	slug = strings.ReplaceAll(slug, ".", "_")
	slug = strings.ReplaceAll(slug, "-", "_")

	// Ensure it starts with a letter
	if len(slug) > 0 && (slug[0] >= '0' && slug[0] <= '9') {
		slug = "flow_" + slug
	}

	return slug
}

// generateFlowName creates a human-readable name for the flow
func generateFlowName(ep *EntryPoint, chain []string) string {
	// Use entry point name as base
	name := ep.Name

	// Add type prefix if not already there
	switch ep.Type {
	case EntryPointTypeRoute:
		if !strings.HasPrefix(name, "Route:") && !strings.HasPrefix(name, "API:") && !strings.HasPrefix(name, "/") {
			name = "Route: " + name
		}
	case EntryPointTypeCLI:
		if !strings.HasPrefix(name, "CLI:") {
			name = "CLI: " + name
		}
	case EntryPointTypeWorker:
		if !strings.HasPrefix(name, "Worker:") {
			name = "Worker: " + name
		}
	case EntryPointTypeEvent:
		if !strings.HasPrefix(name, "Event:") {
			name = "Event: " + name
		}
	}

	// Add destination hint if we have one
	if len(chain) > 1 {
		lastComp := chain[len(chain)-1]
		// Only add if it adds meaningful context
		if !strings.Contains(strings.ToLower(name), strings.ToLower(lastComp)) {
			name = name + " → " + lastComp
		}
	}

	return name
}

// deduplicateFlows removes similar flows, keeping the highest confidence one
func deduplicateFlows(flows []*DetectedFlow) []*DetectedFlow {
	// Group flows by their step chains
	groups := make(map[string][]*DetectedFlow)

	for _, flow := range flows {
		// Create a key from the steps
		key := strings.Join(flow.Steps, "->")
		groups[key] = append(groups[key], flow)
	}

	// Keep the highest confidence flow from each group
	var result []*DetectedFlow
	for _, group := range groups {
		// Find highest confidence
		var best *DetectedFlow
		for _, flow := range group {
			if best == nil || flow.Confidence > best.Confidence {
				best = flow
			}
		}
		if best != nil {
			result = append(result, best)
		}
	}

	return result
}

// FindSignificantFlows filters to only the most significant flows
func FindSignificantFlows(flows []*DetectedFlow, minConfidence float64) []*DetectedFlow {
	var significant []*DetectedFlow

	for _, flow := range flows {
		if flow.Confidence >= minConfidence && len(flow.Steps) >= 2 {
			significant = append(significant, flow)
		}
	}

	return significant
}

// ConvertToYAMLFlows converts detected flows to the YAML format expected by system.yaml
func ConvertToYAMLFlows(flows []*DetectedFlow, domains []*DiscoveredDomain) map[string]map[string]interface{} {
	// Build domain lookup for proper naming
	compToDomain := make(map[string]string)
	for _, domain := range domains {
		for _, comp := range domain.Components {
			compToDomain[comp.Name] = domain.Name
		}
	}

	result := make(map[string]map[string]interface{})

	for _, flow := range flows {
		// Convert steps to domain/component format
		var steps []string
		for _, step := range flow.Steps {
			// Check if already in domain/component format
			if strings.Contains(step, "/") {
				steps = append(steps, step)
			} else if domain, ok := compToDomain[step]; ok {
				steps = append(steps, domain+"/"+step)
			} else {
				steps = append(steps, step)
			}
		}

		flowData := map[string]interface{}{
			"name":        flow.Name,
			"description": flow.Description,
			"steps":       steps,
		}

		result[flow.ID] = flowData
	}

	return result
}

// MergeWithExistingFlows merges detected flows with manually defined ones
func MergeWithExistingFlows(detected []*DetectedFlow, existing map[string]interface{}) []*DetectedFlow {
	// Don't override manually defined flows
	existingIDs := make(map[string]bool)
	for id := range existing {
		existingIDs[id] = true
	}

	var merged []*DetectedFlow
	for _, flow := range detected {
		if !existingIDs[flow.ID] {
			merged = append(merged, flow)
		}
	}

	return merged
}
