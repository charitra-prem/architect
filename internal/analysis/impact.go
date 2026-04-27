package analysis

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
)

// ImpactLevel represents severity of impact
type ImpactLevel int

const (
	ImpactNone ImpactLevel = iota
	ImpactLow
	ImpactMedium
	ImpactHigh
	ImpactCritical
)

// String returns the string representation of ImpactLevel
func (l ImpactLevel) String() string {
	switch l {
	case ImpactNone:
		return "None"
	case ImpactLow:
		return "Low"
	case ImpactMedium:
		return "Medium"
	case ImpactHigh:
		return "High"
	case ImpactCritical:
		return "Critical"
	default:
		return "Unknown"
	}
}

// Color returns the color code for the impact level
func (l ImpactLevel) Color() string {
	switch l {
	case ImpactNone:
		return "120" // Green
	case ImpactLow:
		return "156" // Light green
	case ImpactMedium:
		return "220" // Yellow
	case ImpactHigh:
		return "208" // Orange
	case ImpactCritical:
		return "196" // Red
	default:
		return "252" // Default
	}
}

// AffectedComponent represents a component affected by a change
type AffectedComponent struct {
	ID          string      // Full name: domain/component
	Domain      string
	Component   string
	Distance    int         // 1 = direct, 2 = transitive, etc.
	Level       ImpactLevel
	Reasons     []string    // Why it's affected
	Path        []string    // Path from source to this component
}

// ImpactResult shows what a change affects
type ImpactResult struct {
	SourceComponent    string
	SourceDomain       string
	SourceFiles        []string
	AffectedComponents []AffectedComponent
	RiskScore          int      // 0-100
	RiskFactors        []string
	DirectCount        int
	TransitiveCount    int
	MaxDepth           int
}

// ComponentGraph represents the dependency graph of the system
type ComponentGraph struct {
	// Forward dependencies: component -> what it depends on
	Dependencies map[string][]string
	// Reverse dependencies: component -> what depends on it
	Dependents map[string][]string
	// Component metadata
	Components map[string]model.Component
	Domains    map[string]model.Domain
}

// BuildComponentGraph builds the dependency graph from the system
func BuildComponentGraph(system *model.System) *ComponentGraph {
	graph := &ComponentGraph{
		Dependencies: make(map[string][]string),
		Dependents:   make(map[string][]string),
		Components:   make(map[string]model.Component),
		Domains:      system.Domains,
	}

	// Build component map and dependency lists
	for domainName, domain := range system.Domains {
		for compName, comp := range domain.Components {
			fullName := domainName + "/" + compName
			graph.Components[fullName] = comp
			graph.Dependencies[fullName] = comp.DependsOn

			// Build reverse dependencies
			for _, dep := range comp.DependsOn {
				graph.Dependents[dep] = append(graph.Dependents[dep], fullName)
			}
		}
	}

	return graph
}

// ImpactAnalyzer performs impact analysis
type ImpactAnalyzer struct {
	System *model.System
	Index  *index.Index
	Graph  *ComponentGraph
}

// NewImpactAnalyzer creates a new impact analyzer
func NewImpactAnalyzer(system *model.System, idx *index.Index) *ImpactAnalyzer {
	return &ImpactAnalyzer{
		System: system,
		Index:  idx,
		Graph:  BuildComponentGraph(system),
	}
}

// AnalyzeChange analyzes the impact of changes to specific files
func (a *ImpactAnalyzer) AnalyzeChange(changedFiles []string, maxDepth int) (*ImpactResult, error) {
	if a.System == nil {
		return nil, fmt.Errorf("system not loaded")
	}

	// Map changed files to components
	affectedSourceComponents := make(map[string]bool)
	sourceFilesByComponent := make(map[string][]string)

	for _, file := range changedFiles {
		comp := a.findComponentForFile(file)
		if comp != "" {
			affectedSourceComponents[comp] = true
			sourceFilesByComponent[comp] = append(sourceFilesByComponent[comp], file)
		}
	}

	// If no components found, return empty result
	if len(affectedSourceComponents) == 0 {
		return &ImpactResult{
			RiskScore: 0,
		}, nil
	}

	// Use the first component as the primary source for detailed analysis
	// In practice, you'd want to analyze all changed components
	var primarySource string
	for comp := range affectedSourceComponents {
		primarySource = comp
		break
	}

	return a.AnalyzeComponentImpact(primarySource, maxDepth)
}

// AnalyzeComponentImpact analyzes the impact of changes to a specific component
func (a *ImpactAnalyzer) AnalyzeComponentImpact(sourceComponent string, maxDepth int) (*ImpactResult, error) {
	if a.System == nil {
		return nil, fmt.Errorf("system not loaded")
	}

	// Parse domain and component name
	parts := strings.SplitN(sourceComponent, "/", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid component name: %s", sourceComponent)
	}
	sourceDomain := parts[0]

	// Get component info
	sourceComp, ok := a.System.Domains[sourceDomain].Components[parts[1]]
	if !ok {
		return nil, fmt.Errorf("component not found: %s", sourceComponent)
	}

	result := &ImpactResult{
		SourceComponent: sourceComponent,
		SourceDomain:    sourceDomain,
		MaxDepth:        maxDepth,
		RiskFactors:     []string{},
	}

	// Perform BFS to find all affected components
	a.bfsImpact(sourceComponent, maxDepth, result)

	// Calculate risk factors
	a.calculateRiskFactors(sourceComp, result)

	// Calculate final risk score
	result.RiskScore = calculateRiskScore(result)

	// Count direct and transitive
	for _, comp := range result.AffectedComponents {
		if comp.Distance == 1 {
			result.DirectCount++
		} else {
			result.TransitiveCount++
		}
	}

	return result, nil
}

// AnalyzeDiff analyzes the impact of a git diff
func (a *ImpactAnalyzer) AnalyzeDiff(diff *git.DiffResult, maxDepth int) (*ImpactResult, error) {
	if diff == nil {
		return nil, fmt.Errorf("no diff provided")
	}

	files := make([]string, 0, len(diff.Changes))
	for _, change := range diff.Changes {
		files = append(files, change.Path)
	}

	return a.AnalyzeChange(files, maxDepth)
}

// findComponentForFile finds which component a file belongs to
func (a *ImpactAnalyzer) findComponentForFile(file string) string {
	if a.Index != nil {
		if fileInfo, ok := a.Index.Files[file]; ok {
			return fileInfo.Domain + "/" + fileInfo.Component
		}
	}

	// Fallback: search through component file patterns
	for domainName, domain := range a.System.Domains {
		for compName, comp := range domain.Components {
			for _, pattern := range comp.Files {
				if matchesPattern(file, pattern) {
					return domainName + "/" + compName
				}
			}
		}
	}

	return ""
}

// bfsImpact performs breadth-first search to find all impacted components
func (a *ImpactAnalyzer) bfsImpact(source string, maxDepth int, result *ImpactResult) {
	visited := make(map[string]bool)
	queue := []struct {
		component string
		distance  int
		path      []string
	}{{source, 0, []string{source}}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current.component] {
			continue
		}
		visited[current.component] = true

		// Skip the source component in results
		if current.component != source && current.distance <= maxDepth {
			parts := strings.SplitN(current.component, "/", 2)
			domain := parts[0]
			compName := ""
			if len(parts) > 1 {
				compName = parts[1]
			}

			affected := AffectedComponent{
				ID:        current.component,
				Domain:    domain,
				Component: compName,
				Distance:  current.distance,
				Path:      append([]string{}, current.path...),
			}

			// Determine impact level based on distance and component properties
			affected.Level = a.determineImpactLevel(current.component, current.distance)
			affected.Reasons = a.determineImpactReasons(current.component, current.distance)

			result.AffectedComponents = append(result.AffectedComponents, affected)
		}

		// Add dependents to queue
		if current.distance < maxDepth {
			for _, dependent := range a.Graph.Dependents[current.component] {
				if !visited[dependent] {
					newPath := append(append([]string{}, current.path...), dependent)
					queue = append(queue, struct {
						component string
						distance  int
						path      []string
					}{dependent, current.distance + 1, newPath})
				}
			}
		}
	}

	// Sort by distance, then by domain/component name
	sort.Slice(result.AffectedComponents, func(i, j int) bool {
		if result.AffectedComponents[i].Distance != result.AffectedComponents[j].Distance {
			return result.AffectedComponents[i].Distance < result.AffectedComponents[j].Distance
		}
		return result.AffectedComponents[i].ID < result.AffectedComponents[j].ID
	})
}

// determineImpactLevel determines the impact level for an affected component
func (a *ImpactAnalyzer) determineImpactLevel(component string, distance int) ImpactLevel {
	comp, ok := a.Graph.Components[component]
	if !ok {
		return ImpactLow
	}

	// Check if component is security-sensitive
	if isSecuritySensitive(comp) {
		return ImpactHigh
	}

	// Check if component has many dependents (high fan-out)
	if len(a.Graph.Dependents[component]) > 5 {
		return ImpactHigh
	}

	// Distance-based scoring
	switch distance {
	case 1:
		// Direct dependency
		if isPublicAPI(comp) {
			return ImpactHigh
		}
		return ImpactMedium
	case 2:
		return ImpactLow
	default:
		return ImpactLow
	}
}

// determineImpactReasons determines why a component is affected
func (a *ImpactAnalyzer) determineImpactReasons(component string, distance int) []string {
	var reasons []string

	comp, ok := a.Graph.Components[component]
	if !ok {
		return []string{"dependency chain"}
	}

	if distance == 1 {
		reasons = append(reasons, "direct dependency")
	} else {
		reasons = append(reasons, fmt.Sprintf("transitive (depth %d)", distance))
	}

	if isPublicAPI(comp) {
		reasons = append(reasons, "public API")
	}

	if isSecuritySensitive(comp) {
		reasons = append(reasons, "security-sensitive")
	}

	if len(a.Graph.Dependents[component]) > 5 {
		reasons = append(reasons, "high fan-out")
	}

	if comp.Layer == "data" || comp.Layer == "database" {
		reasons = append(reasons, "data layer")
	}

	return reasons
}

// calculateRiskFactors calculates risk factors based on the change
func (a *ImpactAnalyzer) calculateRiskFactors(sourceComp model.Component, result *ImpactResult) {
	// Check for public API changes
	if isPublicAPI(sourceComp) {
		result.RiskFactors = append(result.RiskFactors, "Public API signature changed")
	}

	// Check for database schema changes
	if sourceComp.Layer == "data" || sourceComp.Layer == "database" {
		result.RiskFactors = append(result.RiskFactors, "Database schema changes")
	}

	// Check number of affected components
	if len(result.AffectedComponents) > 10 {
		result.RiskFactors = append(result.RiskFactors, fmt.Sprintf("%d downstream components affected", len(result.AffectedComponents)))
	} else if len(result.AffectedComponents) > 3 {
		result.RiskFactors = append(result.RiskFactors, fmt.Sprintf("%d downstream components affected", len(result.AffectedComponents)))
	}

	// Check for security-sensitive components
	hasSecuritySensitive := false
	for _, comp := range result.AffectedComponents {
		if isSecuritySensitiveComponent(comp.ID, a.Graph) {
			hasSecuritySensitive = true
			break
		}
	}
	if hasSecuritySensitive {
		result.RiskFactors = append(result.RiskFactors, "Security-sensitive components affected")
	}

	// Check for critical path components (those with many dependents)
	hasHighFanOut := false
	for _, comp := range result.AffectedComponents {
		if len(a.Graph.Dependents[comp.ID]) > 5 {
			hasHighFanOut = true
			break
		}
	}
	if hasHighFanOut {
		result.RiskFactors = append(result.RiskFactors, "High fan-out components affected")
	}
}

// calculateRiskScore determines overall risk score (0-100)
func calculateRiskScore(result *ImpactResult) int {
	score := 0

	// Base score from number of affected components
	switch {
	case len(result.AffectedComponents) > 20:
		score += 30
	case len(result.AffectedComponents) > 10:
		score += 20
	case len(result.AffectedComponents) > 5:
		score += 10
	case len(result.AffectedComponents) > 0:
		score += 5
	}

	// Score from risk factors
	for _, factor := range result.RiskFactors {
		switch {
		case strings.Contains(factor, "Database schema"):
			score += 25
		case strings.Contains(factor, "Public API"):
			score += 20
		case strings.Contains(factor, "Security-sensitive"):
			score += 20
		case strings.Contains(factor, "High fan-out"):
			score += 15
		case strings.Contains(factor, "components affected"):
			score += 10
		}
	}

	// Cap at 100
	if score > 100 {
		score = 100
	}

	return score
}

// isPublicAPI checks if a component exposes a public API
func isPublicAPI(comp model.Component) bool {
	// Check if component has exports defined
	if len(comp.Exports) > 0 {
		return true
	}

	// Check layer
	if comp.Layer == "api" || comp.Layer == "gateway" {
		return true
	}

	return false
}

// isSecuritySensitive checks if a component is security-sensitive
func isSecuritySensitive(comp model.Component) bool {
	// Check layer
	if comp.Layer == "auth" || comp.Layer == "security" {
		return true
	}

	// Check description for security keywords
	securityKeywords := []string{"auth", "login", "password", "token", "credential", "security", "permission"}
	desc := strings.ToLower(comp.Description)
	for _, keyword := range securityKeywords {
		if strings.Contains(desc, keyword) {
			return true
		}
	}

	return false
}

// isSecuritySensitiveComponent checks if a component is security-sensitive by ID
func isSecuritySensitiveComponent(componentID string, graph *ComponentGraph) bool {
	comp, ok := graph.Components[componentID]
	if !ok {
		return false
	}
	return isSecuritySensitive(comp)
}

// matchesPattern checks if a file matches a pattern
func matchesPattern(file, pattern string) bool {
	// Simple pattern matching - in production, use filepath.Match or similar
	if strings.HasSuffix(pattern, "**") {
		prefix := strings.TrimSuffix(pattern, "**")
		return strings.HasPrefix(file, prefix)
	}
	if strings.HasSuffix(pattern, "*") {
		prefix := strings.TrimSuffix(pattern, "*")
		return strings.HasPrefix(file, prefix)
	}
	return file == pattern
}

// GetImpactLevelForScore returns the impact level based on a risk score
func GetImpactLevelForScore(score int) ImpactLevel {
	switch {
	case score >= 80:
		return ImpactCritical
	case score >= 60:
		return ImpactHigh
	case score >= 40:
		return ImpactMedium
	case score >= 20:
		return ImpactLow
	default:
		return ImpactNone
	}
}

// GetImpactSummary returns a summary of the impact result
func (r *ImpactResult) GetImpactSummary() string {
	if r == nil {
		return "No impact analysis available"
	}

	level := GetImpactLevelForScore(r.RiskScore)
	return fmt.Sprintf("Risk: %d/100 (%s) - %d direct, %d transitive dependencies affected",
		r.RiskScore, level.String(), r.DirectCount, r.TransitiveCount)
}

// GroupByDistance groups affected components by their distance from source
func (r *ImpactResult) GroupByDistance() map[int][]AffectedComponent {
	groups := make(map[int][]AffectedComponent)
	for _, comp := range r.AffectedComponents {
		groups[comp.Distance] = append(groups[comp.Distance], comp)
	}
	return groups
}

// GroupByDomain groups affected components by their domain
func (r *ImpactResult) GroupByDomain() map[string][]AffectedComponent {
	groups := make(map[string][]AffectedComponent)
	for _, comp := range r.AffectedComponents {
		groups[comp.Domain] = append(groups[comp.Domain], comp)
	}
	return groups
}
