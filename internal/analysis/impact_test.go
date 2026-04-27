package analysis

import (
	"testing"

	"github.com/chati/architect/internal/model"
)

func TestImpactLevel_String(t *testing.T) {
	tests := []struct {
		level    ImpactLevel
		expected string
	}{
		{ImpactNone, "None"},
		{ImpactLow, "Low"},
		{ImpactMedium, "Medium"},
		{ImpactHigh, "High"},
		{ImpactCritical, "Critical"},
		{ImpactLevel(99), "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			got := tt.level.String()
			if got != tt.expected {
				t.Errorf("ImpactLevel.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestImpactLevel_Color(t *testing.T) {
	// Just verify no panic and returns non-empty
	levels := []ImpactLevel{ImpactNone, ImpactLow, ImpactMedium, ImpactHigh, ImpactCritical}
	for _, level := range levels {
		color := level.Color()
		if color == "" {
			t.Errorf("ImpactLevel.Color() returned empty for level %v", level)
		}
	}
}

func TestBuildComponentGraph(t *testing.T) {
	system := &model.System{
		Domains: map[string]model.Domain{
			"auth": {
				Components: map[string]model.Component{
					"service": {
						Description: "Auth service",
						Layer:       "service",
						DependsOn:   []string{"data/user_store"},
					},
				},
			},
			"data": {
				Components: map[string]model.Component{
					"user_store": {
						Description: "User data store",
						Layer:       "data",
						DependsOn:   []string{},
					},
				},
			},
		},
	}

	graph := BuildComponentGraph(system)

	// Check forward dependencies
	if deps, ok := graph.Dependencies["auth/service"]; !ok || len(deps) != 1 || deps[0] != "data/user_store" {
		t.Errorf("Expected auth/service to depend on data/user_store, got %v", deps)
	}

	// Check reverse dependencies
	if deps, ok := graph.Dependents["data/user_store"]; !ok || len(deps) != 1 || deps[0] != "auth/service" {
		t.Errorf("Expected data/user_store to have auth/service as dependent, got %v", deps)
	}

	// Check component map
	if comp, ok := graph.Components["auth/service"]; !ok || comp.Description != "Auth service" {
		t.Errorf("Expected to find auth/service component")
	}
}

func TestNewImpactAnalyzer(t *testing.T) {
	system := &model.System{
		Domains: map[string]model.Domain{
			"test": {
				Components: map[string]model.Component{
					"comp1": {Description: "Test component", Layer: "service"},
				},
			},
		},
	}

	analyzer := NewImpactAnalyzer(system, nil)
	if analyzer == nil {
		t.Fatal("NewImpactAnalyzer returned nil")
	}
	if analyzer.System != system {
		t.Error("Analyzer system not set correctly")
	}
	if analyzer.Graph == nil {
		t.Error("Analyzer graph not initialized")
	}
}

func TestCalculateRiskScore(t *testing.T) {
	tests := []struct {
		name     string
		result   *ImpactResult
		expected int
	}{
		{
			name:     "Empty result",
			result:   &ImpactResult{},
			expected: 0,
		},
		{
			name: "With risk factors",
			result: &ImpactResult{
				AffectedComponents: make([]AffectedComponent, 3),
				RiskFactors:        []string{"Public API signature changed"},
			},
			expected: 25, // 5 for components + 20 for public API
		},
		{
			name: "High impact",
			result: &ImpactResult{
				AffectedComponents: make([]AffectedComponent, 15),
				RiskFactors:        []string{"Database schema changes", "Security-sensitive components affected"},
			},
			expected: 65, // 20 for components + 25 for DB + 20 for security
		},
		{
			name: "Capped at 100",
			result: &ImpactResult{
				AffectedComponents: make([]AffectedComponent, 50),
				RiskFactors: []string{
					"Database schema changes",
					"Public API signature changed",
					"Security-sensitive components affected",
					"High fan-out components affected",
				},
			},
			expected: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calculateRiskScore(tt.result)
			if got != tt.expected {
				t.Errorf("calculateRiskScore() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestGetImpactLevelForScore(t *testing.T) {
	tests := []struct {
		score    int
		expected ImpactLevel
	}{
		{0, ImpactNone},
		{10, ImpactNone},
		{20, ImpactLow},
		{40, ImpactMedium},
		{60, ImpactHigh},
		{80, ImpactCritical},
		{100, ImpactCritical},
	}

	for _, tt := range tests {
		t.Run(tt.expected.String(), func(t *testing.T) {
			got := GetImpactLevelForScore(tt.score)
			if got != tt.expected {
				t.Errorf("GetImpactLevelForScore(%d) = %v, want %v", tt.score, got, tt.expected)
			}
		})
	}
}

func TestIsPublicAPI(t *testing.T) {
	tests := []struct {
		name     string
		comp     model.Component
		expected bool
	}{
		{
			name:     "API layer",
			comp:     model.Component{Layer: "api"},
			expected: true,
		},
		{
			name:     "Gateway layer",
			comp:     model.Component{Layer: "gateway"},
			expected: true,
		},
		{
			name:     "With exports",
			comp:     model.Component{Exports: []string{"/api/v1/users"}},
			expected: true,
		},
		{
			name:     "Regular service",
			comp:     model.Component{Layer: "service"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isPublicAPI(tt.comp)
			if got != tt.expected {
				t.Errorf("isPublicAPI() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestIsSecuritySensitive(t *testing.T) {
	tests := []struct {
		name     string
		comp     model.Component
		expected bool
	}{
		{
			name:     "Auth layer",
			comp:     model.Component{Layer: "auth"},
			expected: true,
		},
		{
			name:     "Security layer",
			comp:     model.Component{Layer: "security"},
			expected: true,
		},
		{
			name:     "Auth in description",
			comp:     model.Component{Description: "Handles user authentication"},
			expected: true,
		},
		{
			name:     "Token in description",
			comp:     model.Component{Description: "Manages API tokens"},
			expected: true,
		},
		{
			name:     "Regular service",
			comp:     model.Component{Description: "Business logic service"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isSecuritySensitive(tt.comp)
			if got != tt.expected {
				t.Errorf("isSecuritySensitive() = %v, want %v", got, tt.expected)
			}
		})
	}
}

func TestImpactResult_GetImpactSummary(t *testing.T) {
	result := &ImpactResult{
		RiskScore:       75,
		DirectCount:     3,
		TransitiveCount: 7,
	}

	summary := result.GetImpactSummary()
	expected := "Risk: 75/100 (High) - 3 direct, 7 transitive dependencies affected"
	if summary != expected {
		t.Errorf("GetImpactSummary() = %v, want %v", summary, expected)
	}
}

func TestImpactResult_GroupByDistance(t *testing.T) {
	result := &ImpactResult{
		AffectedComponents: []AffectedComponent{
			{ID: "a/1", Distance: 1},
			{ID: "b/1", Distance: 1},
			{ID: "c/1", Distance: 2},
			{ID: "d/1", Distance: 3},
		},
	}

	groups := result.GroupByDistance()

	if len(groups[1]) != 2 {
		t.Errorf("Expected 2 components at distance 1, got %d", len(groups[1]))
	}
	if len(groups[2]) != 1 {
		t.Errorf("Expected 1 component at distance 2, got %d", len(groups[2]))
	}
	if len(groups[3]) != 1 {
		t.Errorf("Expected 1 component at distance 3, got %d", len(groups[3]))
	}
}

func TestImpactResult_GroupByDomain(t *testing.T) {
	result := &ImpactResult{
		AffectedComponents: []AffectedComponent{
			{ID: "auth/service", Domain: "auth"},
			{ID: "auth/store", Domain: "auth"},
			{ID: "data/users", Domain: "data"},
		},
	}

	groups := result.GroupByDomain()

	if len(groups["auth"]) != 2 {
		t.Errorf("Expected 2 components in auth domain, got %d", len(groups["auth"]))
	}
	if len(groups["data"]) != 1 {
		t.Errorf("Expected 1 component in data domain, got %d", len(groups["data"]))
	}
}

func TestMatchesPattern(t *testing.T) {
	tests := []struct {
		file    string
		pattern string
		expected bool
	}{
		{"src/auth/service.go", "src/auth/**", true},
		{"src/auth/service.go", "src/auth/*", true},
		{"src/auth/service.go", "src/auth/**", true},
		{"src/auth/service.go", "src/other/**", false},
		{"config.yaml", "config.yaml", true},
		{"config.yaml", "other.yaml", false},
	}

	for _, tt := range tests {
		t.Run(tt.file+"_"+tt.pattern, func(t *testing.T) {
			got := matchesPattern(tt.file, tt.pattern)
			if got != tt.expected {
				t.Errorf("matchesPattern(%q, %q) = %v, want %v", tt.file, tt.pattern, got, tt.expected)
			}
		})
	}
}
