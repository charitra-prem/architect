package index

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/chati/architect/internal/model"
)

// Index represents the generated index mapping files to components
type Index struct {
	Version     int                      `json:"version"`
	GeneratedAt string                   `json:"generated_at"`
	Files       map[string]FileInfo      `json:"files"`
	Components  map[string]ComponentInfo `json:"components"`
	Domains     map[string]DomainInfo    `json:"domains"`
	Uncovered   []string                 `json:"uncovered"`
	Stats       Stats                    `json:"stats"`
}

// FileInfo contains information about a single file
type FileInfo struct {
	Domain    string `json:"domain"`
	Component string `json:"component"`
	Layer     string `json:"layer"`
}

// ComponentInfo contains information about a component
type ComponentInfo struct {
	Files  []string `json:"files"`
	Layer  string   `json:"layer"`
	Domain string   `json:"domain"`
}

// DomainInfo contains information about a domain
type DomainInfo struct {
	Components []string `json:"components"`
	FileCount  int      `json:"file_count"`
}

// Stats contains statistics about the index
type Stats struct {
	TotalFiles      int     `json:"total_files"`
	CoveredFiles    int     `json:"covered_files"`
	CoveragePercent float64 `json:"coverage_percent"`
}

// Engine is responsible for generating the index
type Engine struct {
	system  *model.System
	rootDir string
}

// NewEngine creates a new index engine
func NewEngine(system *model.System, rootDir string) *Engine {
	return &Engine{
		system:  system,
		rootDir: rootDir,
	}
}

// Generate creates the index by scanning the filesystem
func (e *Engine) Generate() (*Index, error) {
	index := &Index{
		Version:     1,
		GeneratedAt: time.Now().Format(time.RFC3339),
		Files:       make(map[string]FileInfo),
		Components:  make(map[string]ComponentInfo),
		Domains:     make(map[string]DomainInfo),
		Uncovered:   []string{},
	}

	// Initialize component and domain maps
	for domainName, domain := range e.system.Domains {
		domainInfo := DomainInfo{
			Components: []string{},
			FileCount:  0,
		}

		for compName := range domain.Components {
			fullName := domainName + "/" + compName
			domainInfo.Components = append(domainInfo.Components, compName)

			index.Components[fullName] = ComponentInfo{
				Files:  []string{},
				Layer:  domain.Components[compName].Layer,
				Domain: domainName,
			}
		}

		index.Domains[domainName] = domainInfo
	}

	// Find all files in project (excluding common ignore patterns)
	allFiles, err := e.scanFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to scan files: %w", err)
	}

	// Convert to map of relative paths for faster lookup
	allFilesMap := make(map[string]bool)
	for _, file := range allFiles {
		relPath, err := filepath.Rel(e.rootDir, file)
		if err != nil {
			relPath = file
		}
		allFilesMap[relPath] = true
	}

	// Match files to components
	matched := make(map[string]bool)

	for domainName, domain := range e.system.Domains {
		for compName, comp := range domain.Components {
			fullName := domainName + "/" + compName

			// Match each file pattern
			for _, pattern := range comp.Files {
				matches, err := e.matchPattern(pattern)
				if err != nil {
					return nil, fmt.Errorf("failed to match pattern '%s': %w", pattern, err)
				}

				for _, match := range matches {
					// Normalize path
					relPath, err := filepath.Rel(e.rootDir, match)
					if err != nil {
						relPath = match
					}

					// Only include if it's in our scanned files
					if !allFilesMap[relPath] {
						continue
					}

					// Record in index (only once per file)
					if _, exists := index.Files[relPath]; !exists {
						index.Files[relPath] = FileInfo{
							Domain:    domainName,
							Component: compName,
							Layer:     comp.Layer,
						}
					}

					// Add to component file list
					compInfo := index.Components[fullName]
					compInfo.Files = append(compInfo.Files, relPath)
					index.Components[fullName] = compInfo

					matched[relPath] = true
				}
			}
		}
	}

	// Find uncovered files (files in allFiles but not matched)
	for relPath := range allFilesMap {
		if !matched[relPath] {
			index.Uncovered = append(index.Uncovered, relPath)
		}
	}

	// Update domain file counts
	for domainName := range e.system.Domains {
		domainInfo := index.Domains[domainName]
		fileCount := 0

		for _, compName := range domainInfo.Components {
			fullName := domainName + "/" + compName
			fileCount += len(index.Components[fullName].Files)
		}

		domainInfo.FileCount = fileCount
		index.Domains[domainName] = domainInfo
	}

	// Calculate stats
	index.Stats.TotalFiles = len(allFiles)
	index.Stats.CoveredFiles = len(matched)
	if index.Stats.TotalFiles > 0 {
		index.Stats.CoveragePercent = float64(index.Stats.CoveredFiles) / float64(index.Stats.TotalFiles) * 100
	}

	return index, nil
}

// matchPattern finds all files matching a glob pattern
func (e *Engine) matchPattern(pattern string) ([]string, error) {
	// If pattern is relative, make it relative to root
	if !filepath.IsAbs(pattern) {
		pattern = filepath.Join(e.rootDir, pattern)
	}

	// Use doublestar for ** support
	matches, err := doublestar.FilepathGlob(pattern)
	if err != nil {
		return nil, err
	}

	// Filter out directories
	var files []string
	for _, match := range matches {
		info, err := os.Stat(match)
		if err != nil {
			continue
		}
		if !info.IsDir() {
			files = append(files, match)
		}
	}

	return files, nil
}

// scanFiles finds all relevant files in the project
func (e *Engine) scanFiles() ([]string, error) {
	var files []string

	// Include source files and important config/build files
	includeExts := map[string]bool{
		// Source code
		".rs":    true,
		".ts":    true,
		".tsx":   true,
		".js":    true,
		".jsx":   true,
		".go":    true,
		".py":    true,
		".c":     true,
		".cpp":   true,
		".h":     true,
		".hpp":   true,
		".swift": true,
		".kt":    true,
		".java":  true,
		// Config/build files
		".toml": true,
		".json": true,
		".yaml": true,
		".yml":  true,
		".md":   true,
	}

	// Common directories to exclude
	excludeDirs := map[string]bool{
		"node_modules":  true,
		".git":          true,
		"target":        true,
		"dist":          true,
		"build":         true,
		".next":         true,
		"coverage":      true,
		".turbo":        true,
		"__pycache__":   true,
		".pytest_cache": true,
		"vendor":        true,
		".venv":         true,
		"venv":          true,
		".virtualenv":   true,
		"sidecars":      true,
		".idea":         true,
		".vscode":       true,
		".cache":        true,
		"out":           true,
		".output":       true,
		".nuxt":         true,
		".svelte-kit":   true,
	}

	err := filepath.Walk(e.rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip excluded directories
		if info.IsDir() {
			if excludeDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}

		// Include files with relevant extensions or specific names
		ext := filepath.Ext(path)
		name := info.Name()
		if includeExts[ext] || name == "Cargo.toml" || name == "package.json" {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// SaveIndex writes the index to a JSON file
func (i *Index) Save(path string) error {
	// Create directory if needed
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Marshal to JSON with indentation
	data, err := json.MarshalIndent(i, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal index: %w", err)
	}

	// Write file
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write index: %w", err)
	}

	return nil
}

// LoadIndex reads an index from a JSON file
// rootPath should be the project root directory
func LoadIndex(rootPath string) (*Index, error) {
	// Build path to index.json
	path := filepath.Join(rootPath, ".architect", "index.json")

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read index: %w", err)
	}

	var index Index
	if err := json.Unmarshal(data, &index); err != nil {
		return nil, fmt.Errorf("failed to parse index: %w", err)
	}

	return &index, nil
}
