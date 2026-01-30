package discover

import (
	"path/filepath"
	"strings"
)

// Default layers in hierarchical order (top to bottom)
var DefaultLayers = []string{
	"ui",        // User interface, presentation
	"api",       // API endpoints, routes, handlers
	"service",   // Business logic, use cases
	"worker",    // Background jobs, async processing
	"connector", // External integrations, clients
	"data",      // Data access, repositories, models
	"platform",  // Platform-specific, low-level
}

// Layer patterns: map of directory/file name patterns to layer names
var layerPatterns = map[string]string{
	// UI layer
	"components": "ui",
	"views":      "ui",
	"pages":      "ui",
	"ui":         "ui",
	"frontend":   "ui",
	"web":        "ui",
	"desktop":    "ui",
	"mobile":     "ui",
	"app":        "ui",

	// API layer
	"api":         "api",
	"routes":      "api",
	"handlers":    "api",
	"controllers": "api",
	"endpoints":   "api",
	"rest":        "api",
	"graphql":     "api",
	"grpc":        "api",

	// Service layer
	"services":  "service",
	"service":   "service",
	"usecases":  "service",
	"usecase":   "service",
	"domain":    "service",
	"logic":     "service",
	"business":  "service",
	"core":      "service",
	"lib":       "service",
	"llm":       "service",
	"template":  "service",
	"analytics": "service",

	// Worker layer
	"workers":   "worker",
	"worker":    "worker",
	"jobs":      "worker",
	"tasks":     "worker",
	"queue":     "worker",
	"async":     "worker",
	"crates":    "worker", // Rust crates default to worker
	"audio":     "worker",
	"vad":       "worker",
	"whisper":   "worker",
	"moonshine": "worker",
	"transcrib": "worker",
	"onnx":      "worker",

	// Connector layer
	"connectors":   "connector",
	"connector":    "connector",
	"integrations": "connector",
	"integration":  "connector",
	"clients":      "connector",
	"client":       "connector",
	"external":     "connector",
	"adapters":     "connector",
	"adapter":      "connector",
	"slack":        "connector",
	"notion":       "connector",
	"calendar":     "connector",
	"gmail":        "connector",
	"s3":           "connector",
	"supabase":     "connector",
	"nango":        "connector",
	"openai":       "connector",

	// Data layer
	"data":        "data",
	"models":      "data",
	"model":       "data",
	"database":    "data",
	"db":          "data",
	"store":       "data",
	"stores":      "data",
	"repository":  "data",
	"repositories": "data",
	"persistence": "data",
	"cache":       "data",
	"file":        "data",
	"turso":       "data",

	// Platform layer
	"platform":     "platform",
	"native":       "platform",
	"os":           "platform",
	"system":       "platform",
	"mac":          "platform",
	"windows":      "platform",
	"linux":        "platform",
	"notification": "platform",
	"detect":       "platform",
	"host":         "platform",
	"tcc":          "platform",
	"notch":        "platform",

	// Extensions/Plugins - default to service
	"plugins":    "service",
	"plugin":     "service",
	"extensions": "service",
	"extension":  "service",
}

// inferLayerFromPath determines the layer based on path components
func inferLayerFromPath(path string) string {
	// Normalize path separators
	path = strings.ToLower(path)
	parts := strings.Split(path, string(filepath.Separator))

	// Also split on dashes and underscores for names like "audio-capture"
	var allParts []string
	for _, part := range parts {
		subParts := strings.FieldsFunc(part, func(r rune) bool {
			return r == '-' || r == '_'
		})
		allParts = append(allParts, subParts...)
	}

	// Check each path component against layer patterns
	for _, part := range allParts {
		if layer, ok := layerPatterns[part]; ok {
			return layer
		}
	}

	// Check for partial matches (e.g., "transcribe-aws" contains "transcrib")
	for _, part := range allParts {
		for pattern, layer := range layerPatterns {
			if strings.Contains(part, pattern) || strings.Contains(pattern, part) {
				return layer
			}
		}
	}

	// Default based on top-level directory
	if len(parts) > 0 {
		switch parts[0] {
		case "apps":
			return "ui"
		case "crates":
			return "worker"
		case "packages":
			return "service"
		case "plugins":
			return "service"
		case "src":
			return "service"
		}
	}

	// Fallback default
	return "service"
}

// InferLayer determines the layer for a component based on path and optionally imports
func InferLayer(path string) string {
	return inferLayerFromPath(path)
}

// ValidateLayers checks if the layer assignments follow proper dependency direction
// Returns warnings for any violations (e.g., data layer importing from UI)
func ValidateLayers(components []*DiscoveredComponent, deps map[string][]string) []string {
	var warnings []string

	// Layer hierarchy: lower index = higher layer
	layerOrder := map[string]int{
		"ui":        0,
		"api":       1,
		"service":   2,
		"worker":    3,
		"connector": 4,
		"data":      5,
		"platform":  6,
	}

	// Build component name to layer map
	compLayers := make(map[string]string)
	for _, comp := range components {
		compLayers[comp.Name] = comp.Layer
	}

	// Check dependency directions
	for compName, compDeps := range deps {
		compLayer := compLayers[compName]
		compOrder, ok := layerOrder[compLayer]
		if !ok {
			continue
		}

		for _, depName := range compDeps {
			depLayer := compLayers[depName]
			depOrder, ok := layerOrder[depLayer]
			if !ok {
				continue
			}

			// Lower layers should not depend on higher layers
			if compOrder > depOrder {
				warnings = append(warnings,
					"Layer violation: "+compName+" ("+compLayer+") depends on "+depName+" ("+depLayer+")")
			}
		}
	}

	return warnings
}

// GetDefaultLayers returns the default layer hierarchy
func GetDefaultLayers() []string {
	return DefaultLayers
}

// IsValidLayer checks if a layer name is valid
func IsValidLayer(layer string) bool {
	for _, l := range DefaultLayers {
		if l == layer {
			return true
		}
	}
	return false
}
