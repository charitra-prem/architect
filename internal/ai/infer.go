package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/chati/architect/internal/index"
	"github.com/chati/architect/internal/model"
)

// FlowInferrer uses RAG + Bedrock to infer flows
type FlowInferrer struct {
	bedrock  *bedrockruntime.Client
	system   *model.System
	index    *index.Index
	rootPath string
}

// InferredFlow represents a flow inferred by the LLM
type InferredFlow struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Steps       []string `json:"steps"`
}

// NewFlowInferrer creates a new flow inferrer
func NewFlowInferrer(rootPath string, system *model.System, idx *index.Index) (*FlowInferrer, error) {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	client := bedrockruntime.NewFromConfig(cfg)

	return &FlowInferrer{
		bedrock:  client,
		system:   system,
		index:    idx,
		rootPath: rootPath,
	}, nil
}

// InferFlows uses RAG to find relevant context and infer flows
func (f *FlowInferrer) InferFlows(ctx context.Context) ([]InferredFlow, error) {
	// Step 1: Build a summary of the architecture
	archSummary := f.buildArchitectureSummary()

	// Step 2: Find key entry points and sample their content (RAG-like retrieval)
	relevantContext := f.retrieveRelevantContext()

	// Step 3: Call Bedrock to infer flows
	flows, err := f.callBedrock(ctx, archSummary, relevantContext)
	if err != nil {
		return nil, err
	}

	return flows, nil
}

// buildArchitectureSummary creates a concise summary of the system
func (f *FlowInferrer) buildArchitectureSummary() string {
	var b strings.Builder

	b.WriteString(fmt.Sprintf("# Project: %s\n\n", f.system.Project.Name))

	// Summarize domains and components
	b.WriteString("## Components by Domain:\n\n")
	for domainName, domain := range f.system.Domains {
		b.WriteString(fmt.Sprintf("### %s\n", domainName))
		for compName, comp := range domain.Components {
			fileCount := f.countFiles(domainName, compName)
			b.WriteString(fmt.Sprintf("- %s/%s [%s] (%d files)", domainName, compName, comp.Layer, fileCount))
			if comp.Description != "" {
				b.WriteString(fmt.Sprintf(": %s", comp.Description))
			}
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// List layers
	b.WriteString("## Layers (top to bottom):\n")
	for _, layer := range f.system.Layers {
		b.WriteString(fmt.Sprintf("- %s\n", layer))
	}

	return b.String()
}

// retrieveRelevantContext finds and reads key entry point files
func (f *FlowInferrer) retrieveRelevantContext() string {
	var b strings.Builder

	// Find entry points by pattern
	entryPoints := f.findEntryPoints()

	b.WriteString("## Key Entry Points:\n\n")

	// Read first ~50 lines of each entry point to understand the flow
	for _, ep := range entryPoints {
		fullPath := filepath.Join(f.rootPath, ep.path)
		content, err := os.ReadFile(fullPath)
		if err != nil {
			continue
		}

		// Get first 50 lines or less
		lines := strings.Split(string(content), "\n")
		maxLines := 50
		if len(lines) < maxLines {
			maxLines = len(lines)
		}

		b.WriteString(fmt.Sprintf("### %s (%s/%s)\n", ep.path, ep.domain, ep.component))
		b.WriteString("```\n")
		b.WriteString(strings.Join(lines[:maxLines], "\n"))
		b.WriteString("\n```\n\n")

		// Limit total context
		if b.Len() > 30000 {
			break
		}
	}

	return b.String()
}

type entryPoint struct {
	path      string
	domain    string
	component string
	priority  int
}

func (f *FlowInferrer) findEntryPoints() []entryPoint {
	var entries []entryPoint

	// Priority patterns for entry points
	patterns := map[string]int{
		"main.rs":      10,
		"main.go":      10,
		"main.ts":      10,
		"index.ts":     5,
		"index.tsx":    5,
		"page.tsx":     8,
		"route.ts":     8,
		"+page.svelte": 8,
		"+server.ts":   8,
		"handler.go":   7,
		"handlers.rs":  7,
		"api.ts":       7,
		"routes.ts":    7,
		"App.tsx":      6,
		"app.ts":       6,
	}

	for filePath, info := range f.index.Files {
		for pattern, priority := range patterns {
			if strings.HasSuffix(filePath, pattern) {
				entries = append(entries, entryPoint{
					path:      filePath,
					domain:    info.Domain,
					component: info.Component,
					priority:  priority,
				})
				break
			}
		}
	}

	// Sort by priority (highest first)
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].priority > entries[j].priority
	})

	// Limit to top 20
	if len(entries) > 20 {
		entries = entries[:20]
	}

	return entries
}

func (f *FlowInferrer) countFiles(domain, component string) int {
	count := 0
	for _, info := range f.index.Files {
		if info.Domain == domain && info.Component == component {
			count++
		}
	}
	return count
}

// callBedrock calls Bedrock to infer flows
func (f *FlowInferrer) callBedrock(ctx context.Context, archSummary, relevantContext string) ([]InferredFlow, error) {
	prompt := fmt.Sprintf(`You are analyzing a software system's architecture to infer user and data flows.

%s

%s

Based on this architecture and code samples, infer the most important user flows and data flows through the system.

For each flow:
1. Give it a clear, descriptive name (e.g., "User Authentication Flow", "Meeting Recording Flow")
2. Write a brief description of what the flow does
3. List the steps as component references in "domain/component" format, showing the actual path data/requests take

Focus on:
- User-facing flows (what happens when a user does X)
- Data flows (how data moves through the system)
- Integration flows (how external systems connect)

Return your answer as a JSON array of flows:
[
  {
    "id": "auth_flow",
    "name": "User Authentication Flow",
    "description": "User logs in via OAuth, session is created, user data is loaded",
    "steps": ["apps/web", "plugins/auth", "packages/supabase", "packages/db"]
  }
]

Only include flows where you're confident about the component chain based on the architecture and code.
Return 5-10 of the most important flows. Return ONLY the JSON array, no other text.`, archSummary, relevantContext)

	// Build Bedrock request for Claude
	requestBody := map[string]interface{}{
		"anthropic_version": "bedrock-2023-05-31",
		"max_tokens":        4096,
		"messages": []map[string]interface{}{
			{
				"role":    "user",
				"content": prompt,
			},
		},
	}

	requestBytes, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Use Claude 3.5 Sonnet on Bedrock
	modelID := "anthropic.claude-3-5-sonnet-20241022-v2:0"

	resp, err := f.bedrock.InvokeModel(ctx, &bedrockruntime.InvokeModelInput{
		ModelId:     &modelID,
		Body:        requestBytes,
		ContentType: stringPtr("application/json"),
		Accept:      stringPtr("application/json"),
	})
	if err != nil {
		return nil, fmt.Errorf("Bedrock API error: %w", err)
	}

	// Parse response
	var bedrockResp struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}

	if err := json.Unmarshal(resp.Body, &bedrockResp); err != nil {
		return nil, fmt.Errorf("failed to parse Bedrock response: %w", err)
	}

	// Extract text content
	responseText := ""
	for _, block := range bedrockResp.Content {
		if block.Type == "text" {
			responseText = block.Text
			break
		}
	}

	// Parse JSON response
	var flows []InferredFlow
	if err := json.Unmarshal([]byte(responseText), &flows); err != nil {
		// Try to extract JSON from markdown code block
		if start := strings.Index(responseText, "["); start != -1 {
			if end := strings.LastIndex(responseText, "]"); end != -1 {
				jsonStr := responseText[start : end+1]
				if err := json.Unmarshal([]byte(jsonStr), &flows); err != nil {
					return nil, fmt.Errorf("failed to parse response as JSON: %w\nResponse: %s", err, responseText)
				}
			}
		} else {
			return nil, fmt.Errorf("failed to parse response as JSON: %w\nResponse: %s", err, responseText)
		}
	}

	return flows, nil
}

func stringPtr(s string) *string {
	return &s
}
