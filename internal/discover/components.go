package discover

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

// DiscoveredComponent represents an auto-discovered component
type DiscoveredComponent struct {
	Name        string
	Description string
	Layer       string
	Files       []string // glob patterns
	Domain      string
	Source      string // "manifest" or "directory"
}

// DiscoveredDomain represents an auto-discovered domain
type DiscoveredDomain struct {
	Name        string
	Description string
	Components  []*DiscoveredComponent
}

// DiscoverComponents auto-discovers all components in a project
func DiscoverComponents(project *ProjectInfo) ([]*DiscoveredDomain, error) {
	domains := make(map[string]*DiscoveredDomain)

	// Strategy 1: Discover from package manifests
	discoverFromManifests(project, domains)

	// Strategy 2: Discover from directory structure (for remaining directories)
	discoverFromDirectories(project, domains)

	// Convert map to sorted slice
	result := make([]*DiscoveredDomain, 0, len(domains))
	for _, domain := range domains {
		// Sort components within domain
		sort.Slice(domain.Components, func(i, j int) bool {
			return domain.Components[i].Name < domain.Components[j].Name
		})
		result = append(result, domain)
	}

	// Sort domains
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	return result, nil
}

// discoverFromManifests discovers components from package manifests
func discoverFromManifests(project *ProjectInfo, domains map[string]*DiscoveredDomain) {
	// Discover from Cargo.toml files
	for _, cargoPath := range project.CargoTomls {
		if cargoPath == "Cargo.toml" {
			continue // Skip root workspace Cargo.toml
		}
		comp := discoverFromCargoToml(project.RootDir, cargoPath)
		if comp != nil {
			addComponentToDomain(domains, comp)
		}
	}

	// Discover from package.json files
	for _, pkgPath := range project.PackageJsons {
		if pkgPath == "package.json" {
			continue // Skip root workspace package.json
		}
		comp := discoverFromPackageJson(project.RootDir, pkgPath)
		if comp != nil {
			addComponentToDomain(domains, comp)
		}
	}

	// Discover from go.mod files
	for _, modPath := range project.GoMods {
		if modPath == "go.mod" {
			continue // Skip root go.mod
		}
		comp := discoverFromGoMod(project.RootDir, modPath)
		if comp != nil {
			addComponentToDomain(domains, comp)
		}
	}
}

// discoverFromCargoToml extracts component info from a Cargo.toml
func discoverFromCargoToml(rootDir, cargoPath string) *DiscoveredComponent {
	fullPath := filepath.Join(rootDir, cargoPath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil
	}

	var cargo struct {
		Package struct {
			Name        string `toml:"name"`
			Description string `toml:"description"`
		} `toml:"package"`
	}
	if err := toml.Unmarshal(data, &cargo); err != nil {
		return nil
	}

	if cargo.Package.Name == "" {
		return nil
	}

	// Get the directory containing Cargo.toml
	dir := filepath.Dir(cargoPath)
	domain := extractDomain(dir)

	// Generate file patterns for the crate - include all files in the directory
	filePatterns := []string{
		dir + "/**",  // All files in the crate directory
	}

	return &DiscoveredComponent{
		Name:        cargo.Package.Name,
		Description: cargo.Package.Description,
		Layer:       inferLayerFromPath(dir),
		Files:       filePatterns,
		Domain:      domain,
		Source:      "manifest",
	}
}

// discoverFromPackageJson extracts component info from a package.json
func discoverFromPackageJson(rootDir, pkgPath string) *DiscoveredComponent {
	fullPath := filepath.Join(rootDir, pkgPath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil
	}

	var pkg struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil
	}

	if pkg.Name == "" {
		return nil
	}

	// Get the directory containing package.json
	dir := filepath.Dir(pkgPath)
	domain := extractDomain(dir)

	// Clean up scoped package names
	name := pkg.Name
	if strings.HasPrefix(name, "@") {
		parts := strings.Split(name, "/")
		if len(parts) > 1 {
			name = parts[1]
		}
	}

	// Generate file patterns - include all files in the directory
	filePatterns := []string{
		dir + "/**",  // All files in the package directory
	}

	return &DiscoveredComponent{
		Name:        name,
		Description: pkg.Description,
		Layer:       inferLayerFromPath(dir),
		Files:       filePatterns,
		Domain:      domain,
		Source:      "manifest",
	}
}

// discoverFromGoMod extracts component info from a go.mod
func discoverFromGoMod(rootDir, modPath string) *DiscoveredComponent {
	fullPath := filepath.Join(rootDir, modPath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil
	}

	// Parse module name
	var moduleName string
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			moduleName = strings.TrimPrefix(line, "module ")
			break
		}
	}

	if moduleName == "" {
		return nil
	}

	// Extract short name from module path
	parts := strings.Split(moduleName, "/")
	name := parts[len(parts)-1]

	dir := filepath.Dir(modPath)
	domain := extractDomain(dir)

	return &DiscoveredComponent{
		Name:        name,
		Description: "",
		Layer:       inferLayerFromPath(dir),
		Files:       []string{dir + "/**/*.go"},
		Domain:      domain,
		Source:      "manifest",
	}
}

// discoverFromDirectories discovers components from directory structure
func discoverFromDirectories(project *ProjectInfo, domains map[string]*DiscoveredDomain) {
	// Scan workspace directories
	for _, wsDir := range project.WorkspaceDirs {
		fullPath := filepath.Join(project.RootDir, wsDir)
		entries, err := os.ReadDir(fullPath)
		if err != nil {
			continue
		}

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			// Skip if we already have this as a manifest-discovered component
			subDir := filepath.Join(wsDir, entry.Name())
			if hasManifest(project.RootDir, subDir) {
				continue // Will be discovered from manifest
			}

			// Create component from directory
			comp := &DiscoveredComponent{
				Name:        entry.Name(),
				Description: "Auto-discovered from directory structure",
				Layer:       inferLayerFromPath(subDir),
				Files:       []string{subDir + "/**"},
				Domain:      wsDir,
				Source:      "directory",
			}
			addComponentToDomain(domains, comp)
		}
	}

	// If no workspace dirs, discover from src/ or root
	if len(project.WorkspaceDirs) == 0 {
		discoverFromSrcDirectory(project, domains)
	}
}

// discoverFromSrcDirectory discovers components from src/ subdirectories
func discoverFromSrcDirectory(project *ProjectInfo, domains map[string]*DiscoveredDomain) {
	srcDir := filepath.Join(project.RootDir, "src")
	if !dirExists(srcDir) {
		return
	}

	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		subDir := filepath.Join("src", entry.Name())
		comp := &DiscoveredComponent{
			Name:        entry.Name(),
			Description: "Auto-discovered from src directory",
			Layer:       inferLayerFromPath(subDir),
			Files:       []string{subDir + "/**"},
			Domain:      "src",
			Source:      "directory",
		}
		addComponentToDomain(domains, comp)
	}
}

// hasManifest checks if a directory has a package manifest
func hasManifest(rootDir, dir string) bool {
	fullDir := filepath.Join(rootDir, dir)
	return fileExists(filepath.Join(fullDir, "Cargo.toml")) ||
		fileExists(filepath.Join(fullDir, "package.json")) ||
		fileExists(filepath.Join(fullDir, "go.mod")) ||
		fileExists(filepath.Join(fullDir, "pyproject.toml"))
}

// extractDomain extracts the domain name from a path
func extractDomain(path string) string {
	parts := strings.Split(path, string(filepath.Separator))
	if len(parts) == 0 {
		return "default"
	}

	// For paths like "apps/desktop", "crates/audio", "packages/ui"
	// Return the first directory as the domain
	if len(parts) >= 1 {
		return parts[0]
	}

	return "default"
}

// addComponentToDomain adds a component to the appropriate domain
func addComponentToDomain(domains map[string]*DiscoveredDomain, comp *DiscoveredComponent) {
	domain, ok := domains[comp.Domain]
	if !ok {
		domain = &DiscoveredDomain{
			Name:        comp.Domain,
			Description: "Auto-discovered domain: " + comp.Domain,
			Components:  []*DiscoveredComponent{},
		}
		domains[comp.Domain] = domain
	}

	// Check for duplicate - merge file patterns if found
	for _, existing := range domain.Components {
		if existing.Name == comp.Name {
			// Merge file patterns instead of skipping
			for _, pattern := range comp.Files {
				if !containsString(existing.Files, pattern) {
					existing.Files = append(existing.Files, pattern)
				}
			}
			// Update description if the new one is more specific
			if comp.Description != "" && existing.Description == "" {
				existing.Description = comp.Description
			}
			return
		}
	}

	domain.Components = append(domain.Components, comp)
}

// containsString checks if a slice contains a string
func containsString(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
