package ai

import (
	"context"
	"fmt"
	"strings"
)

// EntitySummary holds AI-generated metadata for a code entity
type EntitySummary struct {
	Name        string   `json:"name"`
	Type        string   `json:"type"` // function, class, module
	Summary     string   `json:"summary"`
	Tags        []string `json:"tags"` // security_sensitive, user_flow, latency_critical, etc.
	Layer       string   `json:"layer,omitempty"`
	Complexity  string   `json:"complexity,omitempty"` // low, medium, high
}

// ArchViolation represents a detected architectural issue
type ArchViolation struct {
	Source      string `json:"source"`
	Target      string `json:"target"`
	Violation   string `json:"violation"`
	Severity    string `json:"severity"` // warning, error
}

// FlowImpact describes how a change affects a user flow
type FlowImpact struct {
	FlowName    string   `json:"flow_name"`
	Impact      string   `json:"impact"`
	RiskLevel   string   `json:"risk_level"`
	AffectedSteps []string `json:"affected_steps"`
}

// RiskAssessment aggregates risk signals
type RiskAssessment struct {
	Score       int      `json:"score"` // 0-10
	Level       string   `json:"level"` // low, medium, high, critical
	Signals     []string `json:"signals"`
	Suggestions []string `json:"suggestions"`
}

// SummarizeEntity generates a summary and tags for a code entity
func (c *Client) SummarizeEntity(ctx context.Context, entity, code, context string) (*EntitySummary, error) {
	prompt := fmt.Sprintf(`Analyze this code entity and respond with ONLY valid JSON (no markdown):

Entity: %s
Context: %s

Code:
%s

Respond with this exact JSON structure:
{"name":"%s","type":"function|class|module","summary":"one sentence description","tags":["tag1","tag2"],"complexity":"low|medium|high"}

Valid tags: security_sensitive, user_flow, latency_critical, data_access, external_api, error_handling, auth, cache, async`, entity, context, code, entity)

	resp, err := c.Complete(ctx, TaskFast, prompt)
	if err != nil {
		return nil, err
	}

	return parseEntitySummary(resp)
}

// AnalyzeArchitecture checks for architectural violations
func (c *Client) AnalyzeArchitecture(ctx context.Context, changes string, layerRules string) ([]ArchViolation, error) {
	prompt := fmt.Sprintf(`Analyze these code changes for architectural violations.

Layer Rules:
%s

Changes:
%s

Respond with ONLY a JSON array of violations (empty array if none):
[{"source":"module.function","target":"other.function","violation":"description","severity":"warning|error"}]`, layerRules, changes)

	resp, err := c.Complete(ctx, TaskReasoning, prompt)
	if err != nil {
		return nil, err
	}

	return parseArchViolations(resp)
}

// AnalyzeFlowImpact determines how changes affect user flows
func (c *Client) AnalyzeFlowImpact(ctx context.Context, flows, changes string) ([]FlowImpact, error) {
	prompt := fmt.Sprintf(`Analyze how these changes impact the defined user flows.

Flows:
%s

Changes:
%s

Respond with ONLY a JSON array:
[{"flow_name":"name","impact":"description","risk_level":"low|medium|high","affected_steps":["step1","step2"]}]`, flows, changes)

	resp, err := c.Complete(ctx, TaskReasoning, prompt)
	if err != nil {
		return nil, err
	}

	return parseFlowImpacts(resp)
}

// AssessRisk generates an overall risk assessment
func (c *Client) AssessRisk(ctx context.Context, summary string) (*RiskAssessment, error) {
	prompt := fmt.Sprintf(`Assess the risk of these changes.

Changes Summary:
%s

Respond with ONLY valid JSON:
{"score":0-10,"level":"low|medium|high|critical","signals":["signal1"],"suggestions":["suggestion1"]}`, summary)

	resp, err := c.Complete(ctx, TaskHeavy, prompt)
	if err != nil {
		return nil, err
	}

	return parseRiskAssessment(resp)
}

// Helper to extract JSON from response (handles markdown code blocks)
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		lines := strings.Split(s, "\n")
		var result []string
		inBlock := false
		for _, line := range lines {
			if strings.HasPrefix(line, "```") {
				inBlock = !inBlock
				continue
			}
			if inBlock {
				result = append(result, line)
			}
		}
		return strings.Join(result, "\n")
	}
	return s
}
