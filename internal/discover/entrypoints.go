package discover

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// EntryPointType represents the type of entry point
type EntryPointType int

const (
	EntryPointTypeUnknown EntryPointType = iota
	EntryPointTypeRoute                  // API route, page route
	EntryPointTypeCLI                    // CLI main/command
	EntryPointTypeWorker                 // Background worker
	EntryPointTypeEvent                  // Event handler/listener
	EntryPointTypeExport                 // Library export
)

func (t EntryPointType) String() string {
	switch t {
	case EntryPointTypeRoute:
		return "route"
	case EntryPointTypeCLI:
		return "cli"
	case EntryPointTypeWorker:
		return "worker"
	case EntryPointTypeEvent:
		return "event"
	case EntryPointTypeExport:
		return "export"
	default:
		return "unknown"
	}
}

// EntryPoint represents a discovered entry point into the application
type EntryPoint struct {
	Path        string
	Type        EntryPointType
	Name        string // Derived name (e.g., route path, command name)
	Description string
	Component   string // Which component this belongs to
}

// Entry point detection patterns
var entryPointPatterns = []struct {
	Pattern string
	Type    EntryPointType
}{
	// Next.js/SvelteKit/Remix routes
	{"**/app/**/page.tsx", EntryPointTypeRoute},
	{"**/app/**/page.ts", EntryPointTypeRoute},
	{"**/app/**/route.ts", EntryPointTypeRoute},
	{"**/app/**/route.tsx", EntryPointTypeRoute},
	{"**/pages/**/*.tsx", EntryPointTypeRoute},
	{"**/pages/**/*.ts", EntryPointTypeRoute},
	{"**/routes/**/+page.svelte", EntryPointTypeRoute},
	{"**/routes/**/+server.ts", EntryPointTypeRoute},
	{"**/routes/**/index.tsx", EntryPointTypeRoute},
	{"**/routes/**/*.tsx", EntryPointTypeRoute},

	// API routes
	{"**/api/**/*.ts", EntryPointTypeRoute},
	{"**/api/**/*.tsx", EntryPointTypeRoute},
	{"**/handlers/**/*.go", EntryPointTypeRoute},
	{"**/handlers/**/*.rs", EntryPointTypeRoute},

	// CLI entry points
	{"**/main.rs", EntryPointTypeCLI},
	{"**/main.go", EntryPointTypeCLI},
	{"**/bin/*.ts", EntryPointTypeCLI},
	{"**/bin/*.js", EntryPointTypeCLI},
	{"**/cli/**/*.ts", EntryPointTypeCLI},
	{"**/cmd/**/*.go", EntryPointTypeCLI},

	// Worker entry points
	{"**/workers/**/*.ts", EntryPointTypeWorker},
	{"**/workers/**/*.rs", EntryPointTypeWorker},
	{"**/jobs/**/*.ts", EntryPointTypeWorker},
	{"**/tasks/**/*.ts", EntryPointTypeWorker},

	// Event handlers
	{"**/listeners/**/*.ts", EntryPointTypeEvent},
	{"**/subscribers/**/*.ts", EntryPointTypeEvent},
	{"**/events/**/*.ts", EntryPointTypeEvent},
	{"**/hooks/**/*.ts", EntryPointTypeEvent},

	// Library exports
	{"**/index.ts", EntryPointTypeExport},
	{"**/mod.rs", EntryPointTypeExport},
	{"**/lib.rs", EntryPointTypeExport},
}

// FindEntryPoints discovers all entry points in the project
func FindEntryPoints(rootDir string, domains []*DiscoveredDomain) ([]*EntryPoint, error) {
	var entryPoints []*EntryPoint
	seen := make(map[string]bool)

	for _, ep := range entryPointPatterns {
		pattern := filepath.Join(rootDir, ep.Pattern)
		matches, err := doublestar.FilepathGlob(pattern)
		if err != nil {
			continue
		}

		for _, match := range matches {
			// Skip if already processed
			relPath, _ := filepath.Rel(rootDir, match)
			if seen[relPath] {
				continue
			}
			seen[relPath] = true

			// Skip test files
			if isTestFile(relPath) {
				continue
			}

			// Skip node_modules and similar
			if shouldSkipPath(relPath) {
				continue
			}

			entry := &EntryPoint{
				Path:      relPath,
				Type:      ep.Type,
				Name:      deriveEntryPointName(relPath, ep.Type),
				Component: findComponentForFile(relPath, domains),
			}

			// Try to extract description from file comments
			entry.Description = extractDescription(match)

			entryPoints = append(entryPoints, entry)
		}
	}

	// Also detect entry points by analyzing file content
	entryPoints = append(entryPoints, detectEntryPointsByContent(rootDir, domains)...)

	return entryPoints, nil
}

// deriveEntryPointName generates a human-readable name for the entry point
func deriveEntryPointName(path string, epType EntryPointType) string {
	dir := filepath.Dir(path)
	base := filepath.Base(path)

	switch epType {
	case EntryPointTypeRoute:
		// Convert path to route-like name
		// e.g., "apps/desktop/src/routes/app/main/+page.tsx" -> "/app/main"
		if idx := strings.Index(dir, "/routes/"); idx != -1 {
			route := dir[idx+len("/routes"):]
			route = strings.TrimSuffix(route, "/+page")
			route = strings.TrimSuffix(route, "/index")
			if route == "" {
				route = "/"
			}
			return route
		}
		if idx := strings.Index(dir, "/pages/"); idx != -1 {
			route := dir[idx+len("/pages"):]
			if route == "" {
				route = "/"
			}
			return route
		}
		if idx := strings.Index(dir, "/api/"); idx != -1 {
			return "API: " + dir[idx+len("/api"):]
		}
		return strings.TrimSuffix(base, filepath.Ext(base))

	case EntryPointTypeCLI:
		// Use directory name or file name
		if base == "main.rs" || base == "main.go" {
			// Get parent dir name
			parts := strings.Split(dir, string(filepath.Separator))
			if len(parts) > 0 {
				return parts[len(parts)-1]
			}
		}
		return strings.TrimSuffix(base, filepath.Ext(base))

	case EntryPointTypeWorker:
		return "Worker: " + strings.TrimSuffix(base, filepath.Ext(base))

	case EntryPointTypeEvent:
		return "Event: " + strings.TrimSuffix(base, filepath.Ext(base))

	case EntryPointTypeExport:
		// Use parent directory name
		parts := strings.Split(dir, string(filepath.Separator))
		if len(parts) > 0 {
			return parts[len(parts)-1]
		}
		return strings.TrimSuffix(base, filepath.Ext(base))

	default:
		return strings.TrimSuffix(base, filepath.Ext(base))
	}
}

// extractDescription tries to extract a description from the file's top comments
func extractDescription(filePath string) string {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return ""
	}

	lines := strings.Split(string(content), "\n")
	var description []string

	// Look for top-level comments
	inComment := false
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip empty lines at the start
		if line == "" && len(description) == 0 {
			continue
		}

		// Multi-line comment start
		if strings.HasPrefix(line, "/**") || strings.HasPrefix(line, "/*") {
			inComment = true
			line = strings.TrimPrefix(line, "/**")
			line = strings.TrimPrefix(line, "/*")
			line = strings.TrimSpace(line)
			if line != "" && line != "*" {
				description = append(description, strings.TrimPrefix(line, "* "))
			}
			continue
		}

		// Multi-line comment end
		if inComment && (strings.HasSuffix(line, "*/") || strings.Contains(line, "*/")) {
			line = strings.TrimSuffix(line, "*/")
			line = strings.TrimPrefix(strings.TrimSpace(line), "* ")
			if line != "" {
				description = append(description, line)
			}
			break
		}

		// Inside multi-line comment
		if inComment {
			line = strings.TrimPrefix(line, "*")
			line = strings.TrimSpace(line)
			if line != "" {
				description = append(description, line)
			}
			continue
		}

		// Single-line comments
		if strings.HasPrefix(line, "//") {
			line = strings.TrimPrefix(line, "//")
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "@") {
				description = append(description, line)
			}
			continue
		}

		// Rust doc comments
		if strings.HasPrefix(line, "///") || strings.HasPrefix(line, "//!") {
			line = strings.TrimPrefix(strings.TrimPrefix(line, "///"), "//!")
			line = strings.TrimSpace(line)
			if line != "" {
				description = append(description, line)
			}
			continue
		}

		// Python docstrings
		if strings.HasPrefix(line, `"""`) || strings.HasPrefix(line, `'''`) {
			// TODO: Handle multi-line docstrings
			continue
		}

		// Stop at first non-comment, non-empty line
		if line != "" {
			break
		}
	}

	if len(description) > 0 {
		// Return first meaningful line (up to 100 chars)
		result := strings.Join(description, " ")
		if len(result) > 100 {
			result = result[:97] + "..."
		}
		return result
	}

	return ""
}

// detectEntryPointsByContent looks for entry points by analyzing file content
func detectEntryPointsByContent(rootDir string, domains []*DiscoveredDomain) []*EntryPoint {
	var entryPoints []*EntryPoint

	// Patterns that indicate an entry point
	exportDefaultPattern := regexp.MustCompile(`export\s+default\s+(function|class|async\s+function)`)
	mainFnPattern := regexp.MustCompile(`fn\s+main\s*\(\s*\)`)
	funcMainPattern := regexp.MustCompile(`func\s+main\s*\(\s*\)`)

	filepath.Walk(rootDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			if info != nil && info.IsDir() && shouldSkipDir(info.Name()) {
				return filepath.SkipDir
			}
			return nil
		}

		if !isSourceFile(path) {
			return nil
		}

		relPath, _ := filepath.Rel(rootDir, path)
		if shouldSkipPath(relPath) || isTestFile(relPath) {
			return nil
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		contentStr := string(content)

		// Check for React page components (export default function Page)
		if strings.HasSuffix(relPath, ".tsx") || strings.HasSuffix(relPath, ".jsx") {
			if exportDefaultPattern.MatchString(contentStr) {
				// Check if it looks like a page component
				if strings.Contains(contentStr, "return") && strings.Contains(contentStr, "<") {
					if isLikelyPageComponent(relPath) {
						// Already covered by pattern matching
					}
				}
			}
		}

		// Check for Rust main function
		if strings.HasSuffix(relPath, ".rs") && !strings.HasSuffix(relPath, "lib.rs") {
			if mainFnPattern.MatchString(contentStr) {
				// Already covered by pattern matching
			}
		}

		// Check for Go main function
		if strings.HasSuffix(relPath, ".go") {
			if funcMainPattern.MatchString(contentStr) && strings.Contains(contentStr, "package main") {
				// Already covered by pattern matching
			}
		}

		return nil
	})

	return entryPoints
}

func isTestFile(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, ".test.") ||
		strings.Contains(lower, ".spec.") ||
		strings.Contains(lower, "_test.") ||
		strings.Contains(lower, "__tests__") ||
		strings.Contains(lower, "/test/") ||
		strings.Contains(lower, "/tests/")
}

func shouldSkipPath(path string) bool {
	lower := strings.ToLower(path)
	skipPatterns := []string{
		"node_modules", ".git", "target", "dist", "build",
		".next", "coverage", ".turbo", "__pycache__",
		".venv", "venv", ".virtualenv",
	}
	for _, pattern := range skipPatterns {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

func isLikelyPageComponent(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, "/pages/") ||
		strings.Contains(lower, "/routes/") ||
		strings.Contains(lower, "/app/") ||
		strings.HasSuffix(lower, "page.tsx") ||
		strings.HasSuffix(lower, "page.ts")
}
