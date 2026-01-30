package ai

import (
	"encoding/json"
	"strings"
)

func parseEntitySummary(resp string) (*EntitySummary, error) {
	resp = extractJSON(resp)
	var s EntitySummary
	if err := json.Unmarshal([]byte(resp), &s); err != nil {
		// Fallback: extract what we can
		return &EntitySummary{Summary: strings.TrimSpace(resp)}, nil
	}
	return &s, nil
}

func parseArchViolations(resp string) ([]ArchViolation, error) {
	resp = extractJSON(resp)
	var v []ArchViolation
	if err := json.Unmarshal([]byte(resp), &v); err != nil {
		return nil, nil // No violations parseable
	}
	return v, nil
}

func parseFlowImpacts(resp string) ([]FlowImpact, error) {
	resp = extractJSON(resp)
	var f []FlowImpact
	if err := json.Unmarshal([]byte(resp), &f); err != nil {
		return nil, nil
	}
	return f, nil
}

func parseRiskAssessment(resp string) (*RiskAssessment, error) {
	resp = extractJSON(resp)
	var r RiskAssessment
	if err := json.Unmarshal([]byte(resp), &r); err != nil {
		// Fallback
		return &RiskAssessment{Score: 5, Level: "medium", Signals: []string{"Unable to parse assessment"}}, nil
	}
	return &r, nil
}
