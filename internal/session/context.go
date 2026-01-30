package session

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
)

// ContextBuilder builds context files for Claude sessions
type ContextBuilder struct {
	system   *model.System
	index    *index.Index
	rootPath string
}

// NewContextBuilder creates a new context builder
func NewContextBuilder(system *model.System, idx *index.Index, rootPath string) *ContextBuilder {
	return &ContextBuilder{
		system:   system,
		index:    idx,
		rootPath: rootPath,
	}
}

// BuildContext builds a context string for the given session
func (b *ContextBuilder) BuildContext(session *Session) string {
	var sb strings.Builder

	// Header
	sb.WriteString("# Claude Session Context\n\n")

	// Project overview
	sb.WriteString("## Project Overview\n\n")
	if b.system != nil {
		sb.WriteString(fmt.Sprintf("**Project:** %s\n", b.system.Project.Name))
		if b.system.Project.Description != "" {
			sb.WriteString(fmt.Sprintf("%s\n", b.system.Project.Description))
		}
	}
	sb.WriteString("\n")

	// Task
	if session.Task != "" {
		sb.WriteString("## Your Task\n\n")
		sb.WriteString(session.Task)
		sb.WriteString("\n\n")
	}

	// Components in scope
	if len(session.Context) > 0 {
		sb.WriteString("## Components in Scope\n\n")
		sb.WriteString("These are the components you should focus on:\n\n")

		for i, compPath := range session.Context {
			isPrimary := i == 0
			sb.WriteString(b.formatComponent(compPath, isPrimary))
			sb.WriteString("\n")
		}
	}

	// Related components (dependencies)
	related := b.findRelatedComponents(session.Context)
	if len(related) > 0 {
		sb.WriteString("## Related Components\n\n")
		sb.WriteString("These components are related but not your primary focus. Modify with caution:\n\n")
		for _, compPath := range related {
			sb.WriteString(b.formatComponent(compPath, false))
			sb.WriteString("\n")
		}
	}

	// Branch context
	sb.WriteString("## Git Context\n\n")
	sb.WriteString(fmt.Sprintf("- **Worktree:** `%s`\n", session.Worktree))
	sb.WriteString(fmt.Sprintf("- **Branch:** `%s`\n", session.Branch))
	sb.WriteString(fmt.Sprintf("- **Base Branch:** `%s`\n", session.BaseBranch))
	sb.WriteString("\n")

	// Architectural constraints
	if b.system != nil && len(b.system.Layers) > 0 {
		sb.WriteString("## Architectural Layers\n\n")
		sb.WriteString("The codebase is organized into these architectural layers:\n\n")
		for _, layer := range b.system.Layers {
			sb.WriteString(fmt.Sprintf("- **%s**\n", layer))
		}
		sb.WriteString("\n")
		sb.WriteString("Prefer maintaining layer boundaries (e.g., UI should not directly access Data layer).\n\n")
	}

	return sb.String()
}

// formatComponent formats a single component for context
func (b *ContextBuilder) formatComponent(fullPath string, isPrimary bool) string {
	var sb strings.Builder

	parts := strings.Split(fullPath, "/")
	if len(parts) != 2 {
		return fmt.Sprintf("- `%s` (invalid format)\n", fullPath)
	}
	domainName := parts[0]
	compName := parts[1]

	// Get component details
	var comp *model.Component
	var layer string
	if b.system != nil {
		if domain, ok := b.system.Domains[domainName]; ok {
			if c, ok := domain.Components[compName]; ok {
				comp = &c
				layer = c.Layer
			}
		}
	}

	// Header
	marker := ""
	if isPrimary {
		marker = " (PRIMARY)"
	}
	sb.WriteString(fmt.Sprintf("### %s [%s layer]%s\n\n", fullPath, layer, marker))

	// Description
	if comp != nil && comp.Description != "" {
		sb.WriteString(fmt.Sprintf("**Purpose:** %s\n\n", comp.Description))
	}

	// Files
	sb.WriteString("**Files:**\n")
	files := b.getComponentFiles(fullPath)
	if len(files) > 0 {
		for _, f := range files {
			sb.WriteString(fmt.Sprintf("- `%s`\n", f))
		}
	} else if comp != nil && len(comp.Files) > 0 {
		for _, pattern := range comp.Files {
			sb.WriteString(fmt.Sprintf("- `%s`\n", pattern))
		}
	}
	sb.WriteString("\n")

	// Exports
	if comp != nil && len(comp.Exports) > 0 {
		sb.WriteString("**Key Exports:** ")
		sb.WriteString(strings.Join(comp.Exports, ", "))
		sb.WriteString("\n\n")
	}

	// Dependencies
	if comp != nil && len(comp.DependsOn) > 0 {
		sb.WriteString("**Dependencies:** ")
		sb.WriteString(strings.Join(comp.DependsOn, ", "))
		sb.WriteString("\n\n")
	}

	return sb.String()
}

// getComponentFiles gets actual files for a component from the index
func (b *ContextBuilder) getComponentFiles(fullPath string) []string {
	if b.index == nil || b.index.Components == nil {
		return nil
	}

	if compInfo, ok := b.index.Components[fullPath]; ok {
		return compInfo.Files
	}
	return nil
}

// findRelatedComponents finds components that depend on or are depended by the given components
func (b *ContextBuilder) findRelatedComponents(components []string) []string {
	if b.system == nil {
		return nil
	}

	// Build set of input components
	inputSet := make(map[string]bool)
	for _, c := range components {
		inputSet[c] = true
	}

	// Find related
	relatedSet := make(map[string]bool)

	// Check all components for dependencies
	for domainName, domain := range b.system.Domains {
		for compName, comp := range domain.Components {
			fullName := domainName + "/" + compName

			// Skip if it's an input component
			if inputSet[fullName] {
				continue
			}

			// Check if this component depends on any input component
			for _, dep := range comp.DependsOn {
				if inputSet[dep] {
					relatedSet[fullName] = true
					break
				}
			}

			// Check if any input component depends on this one
			for _, inputComp := range components {
				parts := strings.Split(inputComp, "/")
				if len(parts) != 2 {
					continue
				}
				if d, ok := b.system.Domains[parts[0]]; ok {
					if c, ok := d.Components[parts[1]]; ok {
						for _, dep := range c.DependsOn {
							if dep == fullName {
								relatedSet[fullName] = true
								break
							}
						}
					}
				}
			}
		}
	}

	// Convert to sorted slice
	related := make([]string, 0, len(relatedSet))
	for c := range relatedSet {
		related = append(related, c)
	}
	sort.Strings(related)

	return related
}

// WriteContextFile writes the context to a file in the worktree
func (b *ContextBuilder) WriteContextFile(session *Session) (string, error) {
	context := b.BuildContext(session)

	// Write to .architect/context.md in the worktree
	contextDir := filepath.Join(session.Worktree, ".architect")
	if err := os.MkdirAll(contextDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create .architect directory: %w", err)
	}

	contextPath := filepath.Join(contextDir, "context.md")
	if err := os.WriteFile(contextPath, []byte(context), 0644); err != nil {
		return "", fmt.Errorf("failed to write context file: %w", err)
	}

	return contextPath, nil
}

// BuildPrompt builds a complete prompt including context for Claude
func (b *ContextBuilder) BuildPrompt(session *Session) string {
	var sb strings.Builder

	// Context
	sb.WriteString(b.BuildContext(session))

	// Separator
	sb.WriteString("---\n\n")

	// The actual task/prompt
	sb.WriteString("## Instructions\n\n")
	sb.WriteString(session.Task)
	sb.WriteString("\n\n")

	// Guidelines
	sb.WriteString("## Guidelines\n\n")
	sb.WriteString("1. Focus on the components listed above\n")
	sb.WriteString("2. Maintain architectural layer boundaries\n")
	sb.WriteString("3. Update tests if modifying behavior\n")
	sb.WriteString("4. Keep changes focused and reviewable\n")

	return sb.String()
}
