package model

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// System represents the complete system architecture definition
type System struct {
	Project Project           `yaml:"project"`
	Ignore  []string          `yaml:"ignore,omitempty"`
	Layers  []string          `yaml:"layers"`
	Domains map[string]Domain `yaml:"domains"`
	Flows   map[string]Flow   `yaml:"flows,omitempty"`
}

// Project contains metadata about the project
type Project struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// Domain represents a business/feature area
type Domain struct {
	Description string               `yaml:"description"`
	Components  map[string]Component `yaml:"components"`
}

// Component represents a cohesive unit within a domain
type Component struct {
	Description string   `yaml:"description"`
	Layer       string   `yaml:"layer"`
	Files       []string `yaml:"files"`
	Exports     []string `yaml:"exports,omitempty"`
	DependsOn   []string `yaml:"depends_on,omitempty"`
}

// Flow represents an ordered sequence of components
type Flow struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Steps       []string `yaml:"steps"`
}

// LoadSystem loads and parses a system.yaml file
func LoadSystem(rootPath string) (*System, error) {
	// Build path to system.yaml
	path := filepath.Join(rootPath, ".architect", "system.yaml")

	// Read file
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read system.yaml: %w", err)
	}

	// Parse YAML
	var system System
	if err := yaml.Unmarshal(data, &system); err != nil {
		return nil, fmt.Errorf("failed to parse system.yaml: %w", err)
	}

	// Validate (sets defaults)
	if err := system.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &system, nil
}

// Validate checks that the system definition is valid
func (s *System) Validate() error {
	// Set default project name if missing
	if s.Project.Name == "" {
		s.Project.Name = "Project"
	}

	// Set default layers if missing
	if len(s.Layers) == 0 {
		s.Layers = []string{"ui", "api", "service", "data", "worker", "connector"}
	}

	// Build layer map for validation
	layerMap := make(map[string]bool)
	for _, layer := range s.Layers {
		layerMap[layer] = true
	}

	// Domains are optional
	if len(s.Domains) == 0 {
		return nil
	}

	componentMap := make(map[string]bool)

	for domainName, domain := range s.Domains {
		for compName, comp := range domain.Components {
			fullName := domainName + "/" + compName
			componentMap[fullName] = true

			// Skip layer validation if layer not in list (auto-add it)
			if comp.Layer != "" && !layerMap[comp.Layer] {
				layerMap[comp.Layer] = true
				s.Layers = append(s.Layers, comp.Layer)
			}
		}
	}

	return nil
}

// GetComponent retrieves a component by its full name (domain/component)
func (s *System) GetComponent(fullName string) (*Component, string, string, error) {
	// Parse domain/component
	domain := filepath.Dir(fullName)
	component := filepath.Base(fullName)

	if domain == "." {
		return nil, "", "", fmt.Errorf("component name must be in format 'domain/component'")
	}

	// Find domain
	d, ok := s.Domains[domain]
	if !ok {
		return nil, "", "", fmt.Errorf("domain '%s' not found", domain)
	}

	// Find component
	c, ok := d.Components[component]
	if !ok {
		return nil, "", "", fmt.Errorf("component '%s' not found in domain '%s'", component, domain)
	}

	return &c, domain, component, nil
}

// IsIgnored checks if a file path matches any ignore pattern
func (s *System) IsIgnored(path string) bool {
	for _, pattern := range s.Ignore {
		// Try exact match first
		if path == pattern {
			return true
		}

		// Try glob match
		matched, err := filepath.Match(pattern, path)
		if err == nil && matched {
			return true
		}

		// Try prefix match for patterns like ".specs/**/*"
		if len(pattern) > 3 && pattern[len(pattern)-4:] == "/**/*" {
			prefix := pattern[:len(pattern)-4]
			if len(path) >= len(prefix) && path[:len(prefix)] == prefix {
				return true
			}
		}

		// Try simple prefix for patterns like ".specs/"
		if pattern[len(pattern)-1] == '/' {
			prefix := pattern[:len(pattern)-1]
			if len(path) > len(prefix) && path[:len(prefix)] == prefix {
				return true
			}
		}
	}
	return false
}
