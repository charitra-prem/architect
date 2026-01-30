package discover

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// FileNode represents a file in the dependency graph
type FileNode struct {
	Path       string
	Component  string
	Imports    []string // files this file imports
	ImportedBy []string // files that import this file
}

// ComponentNode represents a component in the dependency graph
type ComponentNode struct {
	Name       string
	Files      []string
	Imports    []string // components this component imports
	ImportedBy []string // components that import this component
}

// DependencyGraph represents the project's dependency structure
type DependencyGraph struct {
	Files      map[string]*FileNode      // path -> FileNode
	Components map[string]*ComponentNode // component name -> ComponentNode
}

// NewDependencyGraph creates an empty dependency graph
func NewDependencyGraph() *DependencyGraph {
	return &DependencyGraph{
		Files:      make(map[string]*FileNode),
		Components: make(map[string]*ComponentNode),
	}
}

// BuildDependencyGraph analyzes the project and builds a complete dependency graph
func BuildDependencyGraph(rootDir string, domains []*DiscoveredDomain) (*DependencyGraph, error) {
	graph := NewDependencyGraph()

	// Build file-to-component mapping
	fileToComp := make(map[string]string)
	for _, domain := range domains {
		for _, comp := range domain.Components {
			graph.Components[comp.Name] = &ComponentNode{
				Name:       comp.Name,
				Files:      []string{},
				Imports:    []string{},
				ImportedBy: []string{},
			}
		}
	}

	// Scan all source files and parse imports
	err := filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		// Skip directories
		if info.IsDir() {
			if shouldSkipDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		// Only process source files
		if !isSourceFile(path) {
			return nil
		}

		relPath, err := filepath.Rel(rootDir, path)
		if err != nil {
			relPath = path
		}

		// Find which component this file belongs to
		compName := findComponentForFile(relPath, domains)
		fileToComp[relPath] = compName

		// Parse imports
		imports, err := parseImports(path)
		if err != nil {
			return nil // Skip files we can't parse
		}

		// Resolve import paths to file paths
		resolvedImports := resolveImports(relPath, imports, rootDir)

		graph.Files[relPath] = &FileNode{
			Path:       relPath,
			Component:  compName,
			Imports:    resolvedImports,
			ImportedBy: []string{},
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Build ImportedBy relationships
	for filePath, node := range graph.Files {
		for _, importPath := range node.Imports {
			if importedNode, ok := graph.Files[importPath]; ok {
				importedNode.ImportedBy = append(importedNode.ImportedBy, filePath)
			}
		}
	}

	// Build component-level dependencies
	for filePath, node := range graph.Files {
		srcComp := fileToComp[filePath]
		if srcComp == "" {
			continue
		}

		for _, importPath := range node.Imports {
			destComp := fileToComp[importPath]
			if destComp == "" || destComp == srcComp {
				continue // Same component or unknown
			}

			// Add component dependency
			srcNode := graph.Components[srcComp]
			if srcNode != nil && !contains(srcNode.Imports, destComp) {
				srcNode.Imports = append(srcNode.Imports, destComp)
			}

			destNode := graph.Components[destComp]
			if destNode != nil && !contains(destNode.ImportedBy, srcComp) {
				destNode.ImportedBy = append(destNode.ImportedBy, srcComp)
			}
		}
	}

	return graph, nil
}

// parseImports parses import statements from a file based on its extension
func parseImports(filePath string) ([]string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs":
		return parseTypeScriptImports(string(content)), nil
	case ".rs":
		return parseRustImports(string(content)), nil
	case ".go":
		return parseGoImports(string(content)), nil
	case ".py":
		return parsePythonImports(string(content)), nil
	default:
		return nil, nil
	}
}

// TypeScript/JavaScript import patterns
var (
	tsImportRegex   = regexp.MustCompile(`import\s+(?:(?:\{[^}]*\}|[^{}\s]+)\s+from\s+)?['"]([^'"]+)['"]`)
	tsRequireRegex  = regexp.MustCompile(`require\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	tsDynamicRegex  = regexp.MustCompile(`import\s*\(\s*['"]([^'"]+)['"]\s*\)`)
	tsExportRegex   = regexp.MustCompile(`export\s+(?:\*|{[^}]*})\s+from\s+['"]([^'"]+)['"]`)
)

func parseTypeScriptImports(content string) []string {
	var imports []string
	seen := make(map[string]bool)

	addImport := func(imp string) {
		if !seen[imp] && !strings.HasPrefix(imp, "@types/") {
			seen[imp] = true
			imports = append(imports, imp)
		}
	}

	// Standard imports: import X from 'path'
	for _, match := range tsImportRegex.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			addImport(match[1])
		}
	}

	// require() calls
	for _, match := range tsRequireRegex.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			addImport(match[1])
		}
	}

	// Dynamic imports: import('path')
	for _, match := range tsDynamicRegex.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			addImport(match[1])
		}
	}

	// Re-exports: export * from 'path'
	for _, match := range tsExportRegex.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			addImport(match[1])
		}
	}

	return imports
}

// Rust import patterns
var (
	rustUseRegex = regexp.MustCompile(`use\s+((?:crate|super|self)(?:::\w+)+)`)
	rustModRegex = regexp.MustCompile(`mod\s+(\w+)\s*;`)
)

func parseRustImports(content string) []string {
	var imports []string
	seen := make(map[string]bool)

	// use statements
	for _, match := range rustUseRegex.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			imp := match[1]
			if !seen[imp] {
				seen[imp] = true
				imports = append(imports, imp)
			}
		}
	}

	// mod statements (file-level modules)
	for _, match := range rustModRegex.FindAllStringSubmatch(content, -1) {
		if len(match) > 1 {
			mod := "mod:" + match[1]
			if !seen[mod] {
				seen[mod] = true
				imports = append(imports, mod)
			}
		}
	}

	return imports
}

// Go import patterns
var goImportRegex = regexp.MustCompile(`import\s+(?:\(\s*([^)]+)\s*\)|"([^"]+)")`)
var goSingleImport = regexp.MustCompile(`"([^"]+)"`)

func parseGoImports(content string) []string {
	var imports []string
	seen := make(map[string]bool)

	// Find import blocks
	matches := goImportRegex.FindAllStringSubmatch(content, -1)
	for _, match := range matches {
		if len(match) > 1 && match[1] != "" {
			// Multi-import block
			for _, singleMatch := range goSingleImport.FindAllStringSubmatch(match[1], -1) {
				if len(singleMatch) > 1 && !seen[singleMatch[1]] {
					seen[singleMatch[1]] = true
					imports = append(imports, singleMatch[1])
				}
			}
		} else if len(match) > 2 && match[2] != "" {
			// Single import
			if !seen[match[2]] {
				seen[match[2]] = true
				imports = append(imports, match[2])
			}
		}
	}

	return imports
}

// Python import patterns
var (
	pyImportRegex     = regexp.MustCompile(`^import\s+(\S+)`)
	pyFromImportRegex = regexp.MustCompile(`^from\s+(\S+)\s+import`)
)

func parsePythonImports(content string) []string {
	var imports []string
	seen := make(map[string]bool)

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// import X
		if match := pyImportRegex.FindStringSubmatch(line); len(match) > 1 {
			imp := strings.Split(match[1], ",")[0]
			imp = strings.TrimSpace(imp)
			if !seen[imp] {
				seen[imp] = true
				imports = append(imports, imp)
			}
		}

		// from X import Y
		if match := pyFromImportRegex.FindStringSubmatch(line); len(match) > 1 {
			imp := match[1]
			if !seen[imp] {
				seen[imp] = true
				imports = append(imports, imp)
			}
		}
	}

	return imports
}

// resolveImports attempts to resolve import paths to actual file paths
func resolveImports(currentFile string, imports []string, rootDir string) []string {
	var resolved []string
	currentDir := filepath.Dir(currentFile)

	for _, imp := range imports {
		// Skip external packages
		if isExternalImport(imp) {
			continue
		}

		// Handle relative imports
		if strings.HasPrefix(imp, "./") || strings.HasPrefix(imp, "../") {
			resolved = append(resolved, resolveRelativeImport(currentDir, imp, rootDir)...)
		} else if strings.HasPrefix(imp, "@/") || strings.HasPrefix(imp, "~/") {
			// Alias imports - try to resolve from src/
			aliasPath := strings.TrimPrefix(strings.TrimPrefix(imp, "@/"), "~/")
			resolved = append(resolved, resolveAliasImport(aliasPath, rootDir)...)
		} else if strings.HasPrefix(imp, "crate::") || strings.HasPrefix(imp, "super::") {
			// Rust crate-local imports
			resolved = append(resolved, resolveRustImport(currentFile, imp, rootDir)...)
		}
	}

	return resolved
}

func resolveRelativeImport(currentDir, imp, rootDir string) []string {
	// Resolve the relative path
	resolved := filepath.Join(currentDir, imp)
	resolved = filepath.Clean(resolved)

	// Try various extensions
	extensions := []string{"", ".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.tsx", "/index.js"}
	var results []string

	for _, ext := range extensions {
		candidate := resolved + ext
		fullPath := filepath.Join(rootDir, candidate)
		if fileExists(fullPath) {
			results = append(results, candidate)
			break
		}
	}

	return results
}

func resolveAliasImport(aliasPath, rootDir string) []string {
	// Common alias roots
	roots := []string{"src", "app", ""}

	for _, root := range roots {
		basePath := filepath.Join(root, aliasPath)
		extensions := []string{"", ".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.tsx"}

		for _, ext := range extensions {
			candidate := basePath + ext
			fullPath := filepath.Join(rootDir, candidate)
			if fileExists(fullPath) {
				return []string{candidate}
			}
		}
	}

	return nil
}

func resolveRustImport(currentFile, imp, rootDir string) []string {
	// Convert crate::foo::bar to file path
	parts := strings.Split(imp, "::")
	if len(parts) < 2 {
		return nil
	}

	// Get the crate root from current file
	currentDir := filepath.Dir(currentFile)

	// Navigate based on crate/super
	var basePath string
	switch parts[0] {
	case "crate":
		// Find src/ directory in current crate
		basePath = findCrateSrc(currentDir, rootDir)
	case "super":
		basePath = filepath.Dir(currentDir)
	default:
		return nil
	}

	if basePath == "" {
		return nil
	}

	// Build the module path
	modPath := filepath.Join(basePath, filepath.Join(parts[1:]...))

	// Try mod.rs or direct .rs file
	candidates := []string{
		modPath + ".rs",
		filepath.Join(modPath, "mod.rs"),
	}

	for _, candidate := range candidates {
		if fileExists(filepath.Join(rootDir, candidate)) {
			return []string{candidate}
		}
	}

	return nil
}

func findCrateSrc(currentDir, rootDir string) string {
	// Walk up to find Cargo.toml
	dir := currentDir
	for dir != "." && dir != "" {
		cargoPath := filepath.Join(rootDir, dir, "Cargo.toml")
		if fileExists(cargoPath) {
			return filepath.Join(dir, "src")
		}
		dir = filepath.Dir(dir)
	}
	return ""
}

func isExternalImport(imp string) bool {
	// External if it doesn't start with relative path or alias
	if strings.HasPrefix(imp, ".") || strings.HasPrefix(imp, "@/") || strings.HasPrefix(imp, "~/") {
		return false
	}
	if strings.HasPrefix(imp, "crate::") || strings.HasPrefix(imp, "super::") || strings.HasPrefix(imp, "self::") {
		return false
	}
	if strings.HasPrefix(imp, "mod:") {
		return false
	}

	// Check for scoped packages (@org/pkg) - these are external
	if strings.HasPrefix(imp, "@") && !strings.HasPrefix(imp, "@/") {
		return true
	}

	// Node built-ins and common packages
	nodeBuiltins := map[string]bool{
		"fs": true, "path": true, "os": true, "util": true, "http": true,
		"https": true, "crypto": true, "stream": true, "events": true,
		"child_process": true, "buffer": true, "url": true, "querystring": true,
	}
	if nodeBuiltins[imp] || nodeBuiltins[strings.Split(imp, "/")[0]] {
		return true
	}

	// If it doesn't contain a slash and isn't relative, it's likely external
	if !strings.Contains(imp, "/") {
		return true
	}

	return false
}

func isSourceFile(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	sourceExts := map[string]bool{
		".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
		".rs": true, ".go": true, ".py": true,
	}
	return sourceExts[ext]
}

func shouldSkipDir(name string) bool {
	skipDirs := map[string]bool{
		"node_modules": true, ".git": true, "target": true, "dist": true,
		"build": true, ".next": true, "coverage": true, ".turbo": true,
		"__pycache__": true, ".pytest_cache": true, "vendor": true,
		".venv": true, "venv": true, ".virtualenv": true,
	}
	return skipDirs[name]
}

func findComponentForFile(filePath string, domains []*DiscoveredDomain) string {
	for _, domain := range domains {
		for _, comp := range domain.Components {
			for _, pattern := range comp.Files {
				// Simple glob matching
				if matchesPattern(filePath, pattern) {
					return comp.Name
				}
			}
		}
	}
	return ""
}

func matchesPattern(path, pattern string) bool {
	// Simple pattern matching - supports ** and *
	pattern = strings.ReplaceAll(pattern, "**", ".*")
	pattern = strings.ReplaceAll(pattern, "*", "[^/]*")
	pattern = "^" + pattern + "$"

	matched, _ := regexp.MatchString(pattern, path)
	return matched
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}
