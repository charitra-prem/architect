package claude

import (
	"fmt"
	"sort"
	"strings"

	"github.com/chati/architect/internal/git"
	"github.com/chati/architect/internal/model"
)

// SummaryPrompt generates the prompt for overall diff analysis
const SummaryPromptTemplate = `You are analyzing staged git changes for a software project to provide architectural insight.

## Project: %s
%s

## Architecture Overview
Domains: %s
Layers: %s

## Staged Changes Summary
Total files: %d
Domains affected: %s

## Changes by Domain
%s

Analyze these changes and produce a concise summary in this EXACT format (use markdown):

# Diff Analysis

## Summary
[One paragraph: What is the intent/purpose of these changes? Be specific about what's being added, removed, or modified.]

## Key Changes
[3-5 bullet points describing semantic changes. Focus on WHAT is changing functionally, not file names.]

## Architectural Impact
- **Domains affected**: [list with brief note on each]
- **Layers affected**: [list]
- **Risk level**: [low/medium/high with one-sentence justification]

## Recommendations
[1-2 sentences: What should a reviewer focus on? Any concerns?]

Be concise. Focus on architectural significance, not individual files.`

// DomainPromptTemplate generates the prompt for per-domain analysis
const DomainPromptTemplate = `You are analyzing changes to the "%s" domain in a software project.

## Domain: %s
Description: %s
Components: %s

## Changes in This Domain
%s

Analyze these changes and produce a summary in this EXACT format (use markdown):

# Domain: %s

## Summary
[One paragraph: What is changing in this domain and why?]

## Changes by Component
%s

## Impact
[How might these changes affect other parts of the system?]

Be concise and focus on semantic meaning, not file lists.`

// ComponentChangesTemplate is used within domain prompts
const ComponentChangesTemplate = `### %s
[Describe what's changing in this component semantically]
`

// BuildSummaryPrompt constructs the full summary prompt with context
func BuildSummaryPrompt(system *model.System, diff *git.DiffResult) string {
	projectName := "Unknown"
	projectDesc := ""
	if system != nil && system.Project.Name != "" {
		projectName = system.Project.Name
		projectDesc = system.Project.Description
	}

	// Collect domain and layer info
	var domains []string
	for name := range system.Domains {
		domains = append(domains, name)
	}
	sort.Strings(domains)

	layers := system.Layers
	if len(layers) == 0 {
		layers = []string{"(not defined)"}
	}

	// Group changes by domain
	changesByDomain := groupChangesByDomain(diff.Changes)

	// Build affected domains list
	var affectedDomains []string
	for domain := range changesByDomain {
		affectedDomains = append(affectedDomains, domain)
	}
	sort.Strings(affectedDomains)

	// Build changes summary
	var changesSummary strings.Builder
	for _, domain := range affectedDomains {
		changes := changesByDomain[domain]
		additions, deletions := sumChanges(changes)
		changesSummary.WriteString(fmt.Sprintf("### %s (%d files, +%d -%d)\n", domain, len(changes), additions, deletions))

		// Group by component within domain
		byComponent := groupChangesByComponent(changes)
		var compNames []string
		for name := range byComponent {
			compNames = append(compNames, name)
		}
		sort.Strings(compNames)

		for _, comp := range compNames {
			compChanges := byComponent[comp]
			compAdd, compDel := sumChanges(compChanges)
			changesSummary.WriteString(fmt.Sprintf("- **%s**: %d files (+%d -%d)\n", comp, len(compChanges), compAdd, compDel))

			// List files with status
			for _, c := range compChanges {
				status := statusToWord(c.Status)
				changesSummary.WriteString(fmt.Sprintf("  - %s: %s\n", status, c.Path))
			}
		}
		changesSummary.WriteString("\n")
	}

	// Use filtered change count
	filteredChanges := filterChanges(diff.Changes)

	return fmt.Sprintf(SummaryPromptTemplate,
		projectName,
		projectDesc,
		strings.Join(domains, ", "),
		strings.Join(layers, ", "),
		len(filteredChanges),
		strings.Join(affectedDomains, ", "),
		changesSummary.String(),
	)
}

// BuildDomainPrompt constructs the prompt for analyzing a specific domain
func BuildDomainPrompt(system *model.System, diff *git.DiffResult, domainName string) string {
	domain, ok := system.Domains[domainName]
	if !ok {
		return ""
	}

	// Get domain description
	desc := domain.Description
	if desc == "" {
		desc = "(no description)"
	}

	// List components
	var components []string
	for name := range domain.Components {
		components = append(components, name)
	}
	sort.Strings(components)

	// Filter changes for this domain (excluding .architect folder)
	var domainChanges []git.FileDiff
	for _, change := range filterChanges(diff.Changes) {
		if change.Domain == domainName {
			domainChanges = append(domainChanges, change)
		}
	}

	// Build changes list
	var changesStr strings.Builder
	byComponent := groupChangesByComponent(domainChanges)

	var compNames []string
	for name := range byComponent {
		compNames = append(compNames, name)
	}
	sort.Strings(compNames)

	for _, comp := range compNames {
		compChanges := byComponent[comp]
		add, del := sumChanges(compChanges)
		changesStr.WriteString(fmt.Sprintf("### %s (+%d -%d)\n", comp, add, del))

		for _, c := range compChanges {
			status := statusToWord(c.Status)
			changesStr.WriteString(fmt.Sprintf("- %s: %s (+%d -%d)\n", status, c.Path, c.Additions, c.Deletions))
		}
		changesStr.WriteString("\n")
	}

	// Build component placeholder for output format
	var compPlaceholder strings.Builder
	for _, comp := range compNames {
		compPlaceholder.WriteString(fmt.Sprintf("### %s\n[Describe changes]\n\n", comp))
	}

	return fmt.Sprintf(DomainPromptTemplate,
		domainName,
		domainName,
		desc,
		strings.Join(components, ", "),
		changesStr.String(),
		domainName,
		compPlaceholder.String(),
	)
}

// GetAffectedDomains returns the list of domains with changes
func GetAffectedDomains(diff *git.DiffResult) []string {
	domains := make(map[string]bool)
	for _, change := range diff.Changes {
		if change.Domain != "" {
			domains[change.Domain] = true
		}
	}

	var result []string
	for domain := range domains {
		result = append(result, domain)
	}
	sort.Strings(result)
	return result
}

// Helper functions

// shouldExcludeFromAnalysis returns true if the file should be excluded from analysis
func shouldExcludeFromAnalysis(path string) bool {
	// Exclude .architect folder and its contents
	if strings.HasPrefix(path, ".architect/") || strings.HasPrefix(path, ".architect\\") {
		return true
	}
	// Also exclude if path contains .architect anywhere
	if strings.Contains(path, "/.architect/") || strings.Contains(path, "\\.architect\\") {
		return true
	}
	return false
}

// filterChanges removes files that should be excluded from analysis
func filterChanges(changes []git.FileDiff) []git.FileDiff {
	var filtered []git.FileDiff
	for _, change := range changes {
		if !shouldExcludeFromAnalysis(change.Path) {
			filtered = append(filtered, change)
		}
	}
	return filtered
}

func groupChangesByDomain(changes []git.FileDiff) map[string][]git.FileDiff {
	result := make(map[string][]git.FileDiff)
	for _, change := range filterChanges(changes) {
		domain := change.Domain
		if domain == "" {
			domain = "uncategorized"
		}
		result[domain] = append(result[domain], change)
	}
	return result
}

func groupChangesByComponent(changes []git.FileDiff) map[string][]git.FileDiff {
	result := make(map[string][]git.FileDiff)
	for _, change := range changes {
		component := change.Component
		if component == "" {
			component = "uncategorized"
		}
		result[component] = append(result[component], change)
	}
	return result
}

func sumChanges(changes []git.FileDiff) (additions, deletions int) {
	for _, c := range changes {
		additions += c.Additions
		deletions += c.Deletions
	}
	return
}

func statusToWord(status string) string {
	switch status {
	case "A":
		return "Added"
	case "M":
		return "Modified"
	case "D":
		return "Deleted"
	case "R":
		return "Renamed"
	case "C":
		return "Copied"
	default:
		return status
	}
}
