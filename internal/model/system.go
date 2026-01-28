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
func LoadSystem(path string) (*System, error) {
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

	// Validate
	if err := system.Validate(); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	return &system, nil
}

// Validate checks that the system definition is valid
func (s *System) Validate() error {
	// Check project name
	if s.Project.Name == "" {
		return fmt.Errorf("project.name is required")
	}

	// Check layers exist
	if len(s.Layers) == 0 {
		return fmt.Errorf("at least one layer must be defined")
	}

	// Build layer map for validation
	layerMap := make(map[string]bool)
	for _, layer := range s.Layers {
		layerMap[layer] = true
	}

	// Validate domains
	if len(s.Domains) == 0 {
		return fmt.Errorf("at least one domain must be defined")
	}

	componentMap := make(map[string]bool)

	for domainName, domain := range s.Domains {
		if domain.Description == "" {
			return fmt.Errorf("domain '%s' missing description", domainName)
		}

		if len(domain.Components) == 0 {
			return fmt.Errorf("domain '%s' has no components", domainName)
		}

		for compName, comp := range domain.Components {
			fullName := domainName + "/" + compName
			componentMap[fullName] = true

			// Check layer is valid
			if !layerMap[comp.Layer] {
				return fmt.Errorf("component '%s' has invalid layer '%s'", fullName, comp.Layer)
			}

			// Check files pattern exists
			if len(comp.Files) == 0 {
				return fmt.Errorf("component '%s' has no file patterns", fullName)
			}
		}
	}

	// Validate dependencies reference existing components
	for domainName, domain := range s.Domains {
		for compName, comp := range domain.Components {
			fullName := domainName + "/" + compName

			for _, dep := range comp.DependsOn {
				// If dep doesn't contain /, assume same domain
				depFullName := dep
				if filepath.Base(dep) == dep {
					// No domain specified, use current domain
					depFullName = domainName + "/" + dep
				}

				if !componentMap[depFullName] {
					return fmt.Errorf("component '%s' depends on non-existent component '%s'", fullName, dep)
				}
			}
		}
	}

	// Validate flows
	for flowName, flow := range s.Flows {
		if flow.Name == "" {
			return fmt.Errorf("flow '%s' missing name", flowName)
		}

		if len(flow.Steps) == 0 {
			return fmt.Errorf("flow '%s' has no steps", flowName)
		}

		for _, step := range flow.Steps {
			if !componentMap[step] {
				return fmt.Errorf("flow '%s' references non-existent component '%s'", flowName, step)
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
