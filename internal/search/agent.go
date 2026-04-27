package search

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chati/architect/internal/symbols"
)

// Mode represents the type of analysis query
type Mode int

const (
	ModeDiff Mode = iota
	ModeArch
	ModeImpact
	ModeCustom
	ModeSymbol
)

func (m Mode) String() string {
	switch m {
	case ModeDiff:
		return "diff"
	case ModeArch:
		return "arch"
	case ModeImpact:
		return "impact"
	case ModeCustom:
		return "custom"
	case ModeSymbol:
		return "symbol"
	default:
		return "unknown"
	}
}

// ModeFromString parses a mode string
func ModeFromString(s string) Mode {
	switch strings.ToLower(s) {
	case "diff":
		return ModeDiff
	case "arch", "architecture":
		return ModeArch
	case "impact":
		return ModeImpact
	case "custom":
		return ModeCustom
	case "symbol", "symbols":
		return ModeSymbol
	default:
		return ModeCustom
	}
}

// GitContext provides git information for queries
type GitContext struct {
	BaseBranch   string
	TargetBranch string
	ChangedFiles []string
}

// Response from a search query
type Response struct {
	Answer   string
	Sources  []Source
	Mode     Mode
	Query    string
	Symbols  []symbols.SearchResult
}

// Source represents a source file used in the response
type Source struct {
	FilePath string
	Score    float64
	Symbols  []symbols.Symbol
}

// Agent orchestrates symbol-based search
type Agent struct {
	indexer  *symbols.Indexer
	rootPath string
}

// NewAgent creates a new search agent
func NewAgent(rootPath string) (*Agent, error) {
	indexer, err := symbols.NewIndexer(rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create indexer: %w", err)
	}

	return &Agent{
		indexer:  indexer,
		rootPath: rootPath,
	}, nil
}

// Close closes the agent and its resources
func (a *Agent) Close() error {
	return a.indexer.Close()
}

// Indexer returns the underlying symbol indexer
func (a *Agent) Indexer() *symbols.Indexer {
	return a.indexer
}

// IndexAll indexes all files in the codebase
func (a *Agent) IndexAll(progress func(current, total int)) error {
	return a.indexer.IndexAll(progress)
}

// Query performs a search query
func (a *Agent) Query(ctx context.Context, mode Mode, query string, gitCtx GitContext) (*Response, error) {
	return a.QueryWithWidth(ctx, mode, query, gitCtx, 80) // Default width
}

// QueryWithWidth performs a search query with specified terminal width
func (a *Agent) QueryWithWidth(ctx context.Context, mode Mode, query string, gitCtx GitContext, width int) (*Response, error) {
	if width < 40 {
		width = 40
	}
	if width > 200 {
		width = 200
	}

	switch mode {
	case ModeSymbol:
		return a.searchSymbols(ctx, query)
	case ModeDiff:
		return a.analyzeDiff(ctx, gitCtx, width)
	case ModeImpact:
		return a.analyzeImpact(ctx, gitCtx.ChangedFiles)
	case ModeArch:
		return a.analyzeArchitecture(ctx, width)
	default:
		return a.searchSymbols(ctx, query)
	}
}

// searchSymbols searches for symbols matching the query
func (a *Agent) searchSymbols(ctx context.Context, query string) (*Response, error) {
	results, err := a.indexer.Search(query, 50)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	// Group results by file
	fileMap := make(map[string]*Source)
	for _, r := range results {
		if s, ok := fileMap[r.FilePath]; ok {
			s.Symbols = append(s.Symbols, r.Symbol)
			if r.Score > s.Score {
				s.Score = r.Score
			}
		} else {
			fileMap[r.FilePath] = &Source{
				FilePath: r.FilePath,
				Score:    r.Score,
				Symbols:  []symbols.Symbol{r.Symbol},
			}
		}
	}

	// Convert to slice
	sources := make([]Source, 0, len(fileMap))
	for _, s := range fileMap {
		sources = append(sources, *s)
	}

	// Build answer
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d symbols matching '%s':\n\n", len(results), query))

	for _, r := range results[:min(10, len(results))] {
		sb.WriteString(fmt.Sprintf("- %s %s in %s:%d\n",
			r.Symbol.Kind.String(),
			r.Symbol.Name,
			r.FilePath,
			r.Symbol.Line,
		))
		if r.Symbol.Signature != "" {
			sb.WriteString(fmt.Sprintf("  Signature: %s\n", r.Symbol.Signature))
		}
	}

	if len(results) > 10 {
		sb.WriteString(fmt.Sprintf("\n... and %d more results\n", len(results)-10))
	}

	return &Response{
		Answer:  sb.String(),
		Sources: sources,
		Mode:    ModeSymbol,
		Query:   query,
		Symbols: results,
	}, nil
}

// analyzeDiff analyzes changes between git refs
func (a *Agent) analyzeDiff(ctx context.Context, gitCtx GitContext, width int) (*Response, error) {
	if len(gitCtx.ChangedFiles) == 0 {
		return &Response{
			Answer: "┌─────────────────────────────────────────────────────────────────┐\n│                         NO CHANGES                              │\n│                                                                 │\n│  Working tree is clean. No uncommitted changes detected.        │\n└─────────────────────────────────────────────────────────────────┘\n",
			Mode:   ModeDiff,
		}, nil
	}

	var sb strings.Builder
	var allSymbols []symbols.SearchResult
	sources := make([]Source, 0)

	// Group files by directory
	dirFiles := make(map[string][]string)
	for _, file := range gitCtx.ChangedFiles {
		parts := strings.Split(file, "/")
		dir := "root"
		if len(parts) > 1 {
			dir = parts[0]
		}
		dirFiles[dir] = append(dirFiles[dir], file)
	}

	// Count symbols by type
	totalFuncs := 0
	totalMethods := 0
	totalStructs := 0

	// Header
	sb.WriteString("┌─────────────────────────────────────────────────────────────────┐\n")
	sb.WriteString(fmt.Sprintf("│  SEMANTIC DIFF: %s → %s\n", gitCtx.BaseBranch, gitCtx.TargetBranch))
	sb.WriteString("├─────────────────────────────────────────────────────────────────┤\n")
	sb.WriteString(fmt.Sprintf("│  Changed Files: %-4d  │  Directories Affected: %-3d            │\n",
		len(gitCtx.ChangedFiles), len(dirFiles)))
	sb.WriteString("└─────────────────────────────────────────────────────────────────┘\n\n")

	// Impact summary
	sb.WriteString("Impact Summary\n")
	sb.WriteString("─────────────────────────────────────────\n")

	// Changes by directory with visual tree
	sb.WriteString("\nChanges by Directory\n")
	sb.WriteString("─────────────────────────────────────────\n")

	dirIndex := 0
	for dir, files := range dirFiles {
		dirIndex++
		isLast := dirIndex == len(dirFiles)
		connector := "├─"
		if isLast {
			connector = "└─"
		}

		sb.WriteString(fmt.Sprintf("  %s 📁 %s (%d files)\n", connector, dir, len(files)))

		for i, file := range files {
			fileConnector := "│  ├─"
			if isLast {
				fileConnector = "   ├─"
			}
			if i == len(files)-1 {
				if isLast {
					fileConnector = "   └─"
				} else {
					fileConnector = "│  └─"
				}
			}

			// Get symbols for this file
			syms, err := a.indexer.GetFileSymbols(file)
			if err != nil {
				sb.WriteString(fmt.Sprintf("  %s 📄 %s\n", fileConnector, filepath.Base(file)))
				continue
			}

			// Count symbols
			funcs := 0
			methods := 0
			structs := 0
			for _, sym := range syms {
				switch sym.Kind {
				case symbols.KindFunction:
					funcs++
					totalFuncs++
				case symbols.KindMethod:
					methods++
					totalMethods++
				case symbols.KindStruct:
					structs++
					totalStructs++
				}
			}

			// File with symbol summary
			symbolSummary := ""
			if funcs > 0 || methods > 0 || structs > 0 {
				parts := []string{}
				if funcs > 0 {
					parts = append(parts, fmt.Sprintf("%d fn", funcs))
				}
				if methods > 0 {
					parts = append(parts, fmt.Sprintf("%d meth", methods))
				}
				if structs > 0 {
					parts = append(parts, fmt.Sprintf("%d struct", structs))
				}
				symbolSummary = " [" + strings.Join(parts, ", ") + "]"
			}

			sb.WriteString(fmt.Sprintf("  %s 📄 %s%s\n", fileConnector, filepath.Base(file), symbolSummary))

			for _, sym := range syms {
				if sym.Kind == symbols.KindImport {
					continue
				}
				allSymbols = append(allSymbols, symbols.SearchResult{
					FilePath: file,
					Symbol:   sym,
				})
			}

			sources = append(sources, Source{
				FilePath: file,
				Symbols:  syms,
			})
		}
	}

	// Symbol summary
	sb.WriteString("\n")
	sb.WriteString("Symbols Modified\n")
	sb.WriteString("─────────────────────────────────────────\n")
	sb.WriteString(fmt.Sprintf("  Functions: %d  │  Methods: %d  │  Structs: %d\n",
		totalFuncs, totalMethods, totalStructs))

	return &Response{
		Answer:  sb.String(),
		Sources: sources,
		Mode:    ModeDiff,
		Query:   fmt.Sprintf("diff %s..%s", gitCtx.BaseBranch, gitCtx.TargetBranch),
		Symbols: allSymbols,
	}, nil
}

// analyzeImpact analyzes the impact of changes to files
func (a *Agent) analyzeImpact(ctx context.Context, files []string) (*Response, error) {
	if len(files) == 0 {
		return &Response{
			Answer: "No files specified for impact analysis.",
			Mode:   ModeImpact,
		}, nil
	}

	var sb strings.Builder
	sb.WriteString("Impact Analysis\n\n")

	affectedFiles := make(map[string]bool)
	var allSymbols []symbols.SearchResult

	for _, file := range files {
		sb.WriteString(fmt.Sprintf("### %s\n", file))

		// Get what this file exports
		syms, err := a.indexer.GetFileSymbols(file)
		if err != nil {
			continue
		}

		// Check what imports this file
		refs, err := a.indexer.FindReferences(file)
		if err != nil {
			continue
		}

		if len(refs) > 0 {
			sb.WriteString("Referenced by:\n")
			for _, ref := range refs {
				sb.WriteString(fmt.Sprintf("- %s\n", ref))
				affectedFiles[ref] = true
			}
		}

		// Add symbols
		for _, sym := range syms {
			allSymbols = append(allSymbols, symbols.SearchResult{
				FilePath: file,
				Symbol:   sym,
			})
		}

		sb.WriteString("\n")
	}

	if len(affectedFiles) > 0 {
		sb.WriteString(fmt.Sprintf("\n**Total affected files: %d**\n", len(affectedFiles)))
	}

	sources := make([]Source, 0, len(files))
	for _, f := range files {
		sources = append(sources, Source{FilePath: f})
	}

	return &Response{
		Answer:  sb.String(),
		Sources: sources,
		Mode:    ModeImpact,
		Query:   fmt.Sprintf("impact: %v", files),
		Symbols: allSymbols,
	}, nil
}

// analyzeArchitecture provides an overview of the codebase structure with ASCII diagrams
func (a *Agent) analyzeArchitecture(ctx context.Context, width int) (*Response, error) {
	stats, err := a.indexer.GetStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	// Get all files to analyze directory structure
	allFiles, _ := a.indexer.GetAllFiles()

	var sb strings.Builder

	// Calculate responsive dimensions
	boxWidth := width - 4
	if boxWidth < 50 {
		boxWidth = 50
	}
	if boxWidth > 80 {
		boxWidth = 80
	}
	barWidth := (width - 30) / 2
	if barWidth < 15 {
		barWidth = 15
	}
	if barWidth > 40 {
		barWidth = 40
	}

	// Header with responsive width
	headerLine := strings.Repeat("─", boxWidth-2)
	sb.WriteString("┌" + headerLine + "┐\n")
	title := "CODEBASE ARCHITECTURE"
	padding := (boxWidth - 2 - len(title)) / 2
	sb.WriteString("│" + strings.Repeat(" ", padding) + title + strings.Repeat(" ", boxWidth-2-padding-len(title)) + "│\n")
	sb.WriteString("├" + headerLine + "┤\n")
	statsLine := fmt.Sprintf("  Files: %-6d  │  Symbols: %-6d  │  Languages: %-3d",
		stats.TotalFiles, stats.TotalSymbols, len(stats.ByLanguage))
	if len(statsLine) < boxWidth-2 {
		statsLine += strings.Repeat(" ", boxWidth-2-len(statsLine))
	}
	sb.WriteString("│" + statsLine + "│\n")
	sb.WriteString("└" + headerLine + "┘\n\n")

	// Language distribution as bar chart
	sb.WriteString("Language Distribution\n")
	sb.WriteString(strings.Repeat("─", min(width-4, 50)) + "\n")
	maxCount := 0
	for _, count := range stats.ByLanguage {
		if count > maxCount {
			maxCount = count
		}
	}
	for lang, count := range stats.ByLanguage {
		barLen := (count * barWidth) / max(maxCount, 1)
		bar := strings.Repeat("█", barLen) + strings.Repeat("░", barWidth-barLen)
		sb.WriteString(fmt.Sprintf("  %-12s │%s│ %d\n", truncateString(lang, 12), bar, count))
	}
	sb.WriteString("\n")

	// Symbol breakdown as horizontal bars
	sb.WriteString("Symbol Types\n")
	sb.WriteString(strings.Repeat("─", min(width-4, 50)) + "\n")
	symbolCounts := []struct {
		name  string
		count int
	}{
		{"Functions", stats.FunctionCount},
		{"Methods", stats.MethodCount},
		{"Structs", stats.StructCount},
		{"Classes", stats.ClassCount},
	}
	maxSymCount := 0
	for _, s := range symbolCounts {
		if s.count > maxSymCount {
			maxSymCount = s.count
		}
	}
	symBarWidth := barWidth - 5
	if symBarWidth < 10 {
		symBarWidth = 10
	}
	for _, s := range symbolCounts {
		barLen := (s.count * symBarWidth) / max(maxSymCount, 1)
		bar := strings.Repeat("▓", barLen) + strings.Repeat("░", symBarWidth-barLen)
		sb.WriteString(fmt.Sprintf("  %-10s │%s│ %d\n", s.name, bar, s.count))
	}
	sb.WriteString("\n")

	// Directory structure tree
	sb.WriteString("Directory Structure\n")
	sb.WriteString(strings.Repeat("─", min(width-4, 50)) + "\n")
	dirCounts := make(map[string]int)
	for _, file := range allFiles {
		parts := strings.Split(file, "/")
		if len(parts) > 0 {
			topDir := parts[0]
			dirCounts[topDir]++
		}
	}

	// Sort directories by count
	type dirEntry struct {
		name  string
		count int
	}
	dirs := make([]dirEntry, 0, len(dirCounts))
	for name, count := range dirCounts {
		dirs = append(dirs, dirEntry{name, count})
	}
	// Simple sort by count descending
	for i := 0; i < len(dirs)-1; i++ {
		for j := i + 1; j < len(dirs); j++ {
			if dirs[j].count > dirs[i].count {
				dirs[i], dirs[j] = dirs[j], dirs[i]
			}
		}
	}

	for i, d := range dirs {
		if i >= 10 {
			sb.WriteString(fmt.Sprintf("  └─ ... and %d more directories\n", len(dirs)-10))
			break
		}
		connector := "├─"
		if i == len(dirs)-1 || i == 9 {
			connector = "└─"
		}
		sb.WriteString(fmt.Sprintf("  %s 📁 %-20s (%d files)\n", connector, d.name, d.count))
	}
	sb.WriteString("\n")

	// Infer layers from directory names
	sb.WriteString("Architectural Layers (Inferred)\n")
	sb.WriteString("─────────────────────────────────────────\n")
	layers := map[string][]string{
		"API/Routes":     {"api", "routes", "handlers", "controllers", "endpoints"},
		"Services":       {"services", "service", "domain", "business", "core"},
		"Data/Storage":   {"data", "db", "database", "models", "entities", "repository"},
		"Infrastructure": {"infra", "infrastructure", "config", "utils", "helpers", "pkg"},
		"UI/Frontend":    {"ui", "views", "components", "frontend", "app", "src"},
	}

	for layerName, keywords := range layers {
		matchedDirs := []string{}
		for dir := range dirCounts {
			dirLower := strings.ToLower(dir)
			for _, kw := range keywords {
				if strings.Contains(dirLower, kw) {
					matchedDirs = append(matchedDirs, dir)
					break
				}
			}
		}
		if len(matchedDirs) > 0 {
			sb.WriteString(fmt.Sprintf("  ▼ %s\n", layerName))
			for _, d := range matchedDirs {
				sb.WriteString(fmt.Sprintf("    └─ %s (%d files)\n", d, dirCounts[d]))
			}
		}
	}
	sb.WriteString("\n")

	// Key Components (classes and structs)
	classes, _ := a.indexer.SearchByKind(symbols.KindClass, 8)
	structs, _ := a.indexer.SearchByKind(symbols.KindStruct, 8)

	if len(classes) > 0 || len(structs) > 0 {
		sb.WriteString("Key Components\n")
		sb.WriteString("─────────────────────────────────────────\n")

		if len(classes) > 0 {
			sb.WriteString("  Classes:\n")
			for _, c := range classes {
				shortPath := truncatePath(c.FilePath, 35)
				sb.WriteString(fmt.Sprintf("    ● %-25s %s\n", c.Symbol.Name, shortPath))
			}
		}

		if len(structs) > 0 {
			sb.WriteString("  Structs:\n")
			for i, s := range structs {
				if i >= 6 {
					sb.WriteString(fmt.Sprintf("    ... and %d more\n", len(structs)-6))
					break
				}
				shortPath := truncatePath(s.FilePath, 35)
				sb.WriteString(fmt.Sprintf("    ○ %-25s %s\n", s.Symbol.Name, shortPath))
			}
		}
	}

	return &Response{
		Answer: sb.String(),
		Mode:   ModeArch,
		Query:  "architecture overview",
	}, nil
}

// truncatePath shortens a file path for display
func truncatePath(path string, maxLen int) string {
	if len(path) <= maxLen {
		return path
	}
	return "..." + path[len(path)-maxLen+3:]
}

// truncateString shortens a string for display (handles unicode)
func truncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 1 {
		return "."
	}
	return string(runes[:maxLen-1]) + "."
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// SearchFunctions searches for functions matching a pattern
func (a *Agent) SearchFunctions(query string, limit int) ([]symbols.SearchResult, error) {
	results, err := a.indexer.Search(query, limit*2)
	if err != nil {
		return nil, err
	}

	// Filter to functions and methods only
	filtered := make([]symbols.SearchResult, 0, limit)
	for _, r := range results {
		if r.Symbol.Kind == symbols.KindFunction || r.Symbol.Kind == symbols.KindMethod {
			filtered = append(filtered, r)
			if len(filtered) >= limit {
				break
			}
		}
	}

	return filtered, nil
}

// GetFileContent reads a file's content
func (a *Agent) GetFileContent(filePath string) (string, error) {
	fullPath := filepath.Join(a.rootPath, filePath)
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
