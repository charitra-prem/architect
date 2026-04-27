package typescript

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/chati/architect/pkg/types"
)

// Parser implements the types.Parser interface for TypeScript/JavaScript
// This is a simplified MVP parser using regex patterns.
// Future: Replace with tree-sitter for full AST parsing.
type Parser struct {
	// Regex patterns for parsing
	importPattern      *regexp.Regexp
	exportPattern      *regexp.Regexp
	functionPattern    *regexp.Regexp
	classPattern       *regexp.Regexp
	interfacePattern   *regexp.Regexp
	variablePattern    *regexp.Regexp
	componentPattern   *regexp.Regexp
}

// NewParser creates a new TypeScript parser
func NewParser() *Parser {
	return &Parser{
		// Match: import { foo, bar } from 'module' or import * as foo from 'module'
		importPattern: regexp.MustCompile(`(?m)^\s*import\s+(?:(?:\{([^}]+)\}|\*\s+as\s+(\w+)|(\w+))\s+from\s+)?['"]([^'"]+)['"]`),
		
		// Match: export { ... } or export const/function/class
		exportPattern: regexp.MustCompile(`(?m)^\s*export\s+(?:\{[^}]*\}|(?:default\s+)?(?:const|let|var|function|class|interface|type|enum)\s+(\w+))`),
		
		// Match: function name(...) or export function name(...)
		functionPattern: regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:async\s+)?function\s+(\w+)`),
		
		// Match: class Name or export class Name
		classPattern: regexp.MustCompile(`(?m)^\s*(?:export\s+)?class\s+(\w+)`),
		
		// Match: interface Name or export interface Name
		interfacePattern: regexp.MustCompile(`(?m)^\s*(?:export\s+)?interface\s+(\w+)`),
		
		// Match: const Name = ... or export const Name = ...
		variablePattern: regexp.MustCompile(`(?m)^\s*(?:export\s+)?(?:const|let|var)\s+(\w+)\s*[:=]`),
		
		// Match: const Component = (...) => or function Component(...)
		componentPattern: regexp.MustCompile(`(?m)(?:const|function)\s+([A-Z][A-Za-z0-9]*)\s*(?::\s*[^=]+)?\s*=\s*(?:\([^)]*\)|<[^>]+>)\s*=>`),
	}
}

// Name returns the parser name
func (p *Parser) Name() string {
	return "typescript"
}

// SupportedLanguages returns the languages this parser handles
func (p *Parser) SupportedLanguages() []string {
	return []string{"typescript", "javascript", "tsx", "jsx"}
}

// SupportedExtensions returns file extensions this parser handles
func (p *Parser) SupportedExtensions() []string {
	return []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs"}
}

// DetectFramework attempts to detect the framework used in a project
func (p *Parser) DetectFramework(root string) (string, float64) {
	// TODO: Implement by checking for config files
	// For now, return react as default for TSX files
	return "react", 0.6
}

// Parse parses a single TypeScript/JavaScript file
func (p *Parser) Parse(ctx context.Context, file types.File) (*types.ParseResult, error) {
	content := string(file.Content)
	
	result := &types.ParseResult{
		Language:  p.detectLanguage(file.Path),
		Framework: p.detectFileFramework(file.Path, file.Content),
		Nodes:     make([]*types.Node, 0),
		Edges:     make([]*types.Edge, 0),
		Dependencies: make([]string, 0),
	}

	// Parse imports
	p.parseImports(content, file, result)
	
	// Parse exports
	p.parseExports(content, file, result)
	
	// Parse functions
	p.parseFunctions(content, file, result)
	
	// Parse classes
	p.parseClasses(content, file, result)
	
	// Parse interfaces
	p.parseInterfaces(content, file, result)
	
	// Parse variables (including React components)
	p.parseVariables(content, file, result)
	
	// Infer layer from file path
	p.inferLayer(result, file.Path)

	return result, nil
}

// ParseBatch parses multiple files efficiently
func (p *Parser) ParseBatch(ctx context.Context, files []types.File) ([]*types.ParseResult, error) {
	results := make([]*types.ParseResult, len(files))
	for i, file := range files {
		result, err := p.Parse(ctx, file)
		if err != nil {
			return nil, fmt.Errorf("failed to parse %s: %w", file.Path, err)
		}
		results[i] = result
	}
	return results, nil
}

func (p *Parser) detectLanguage(path string) string {
	ext := filepath.Ext(path)
	switch ext {
	case ".tsx", ".jsx":
		return "tsx"
	case ".ts":
		return "typescript"
	case ".js", ".mjs", ".cjs":
		return "javascript"
	default:
		return "typescript"
	}
}

func (p *Parser) detectFileFramework(path string, content []byte) string {
	contentStr := string(content)

	// Check for React-specific patterns
	if strings.Contains(contentStr, "from 'react'") ||
		strings.Contains(contentStr, "from \"react\"") ||
		strings.Contains(contentStr, "import React") {
		return "react"
	}

	// Check for Next.js
	if strings.Contains(contentStr, "from 'next/") ||
		strings.Contains(contentStr, "from \"next/") {
		return "nextjs"
	}

	// Check for Vue
	if strings.Contains(contentStr, "from 'vue'") ||
		strings.Contains(contentStr, "createApp") {
		return "vue"
	}

	return ""
}

func (p *Parser) parseImports(content string, file types.File, result *types.ParseResult) {
	// Find all import statement indices first
	indices := p.importPattern.FindAllStringIndex(content, -1)
	matches := p.importPattern.FindAllStringSubmatch(content, -1)
	
	for i, match := range matches {
		if i >= len(indices) {
			break
		}
		
		// match[4] is the module path
		modulePath := match[4]
		if modulePath == "" {
			continue
		}
		
		result.Dependencies = append(result.Dependencies, modulePath)
		
		// Get line number from index
		lineNum := p.lineFromIndex(content, indices[i][0])
		
		// Parse named imports from match[1]
		if match[1] != "" {
			names := strings.Split(match[1], ",")
			for _, name := range names {
				name = strings.TrimSpace(name)
				if name == "" {
					continue
				}
				// Handle "as" aliases
				if strings.Contains(name, " as ") {
					parts := strings.Split(name, " as ")
					name = strings.TrimSpace(parts[len(parts)-1])
				}
				
				n := &types.Node{
					ID:   types.GenerateID(file.Path, lineNum, name),
					Type: types.NodeTypeVariable,
					Name: name,
					Location: types.Location{
						FilePath:  file.Path,
						StartLine: lineNum,
					},
					Architecture: types.ArchitectureMetadata{
						IsPublic: false,
					},
					Confidence: types.Confidence{
						Score:     0.7,
						Source:    types.MirrorStatic,
						Reasoning: "Detected via import statement",
					},
					Metadata: &types.TypeScriptMetadata{
						PackageName: modulePath,
					},
				}
				result.Nodes = append(result.Nodes, n)
			}
		}
		
		// Handle default import (match[3])
		if match[3] != "" {
			name := match[3]
			
			n := &types.Node{
				ID:   types.GenerateID(file.Path, lineNum, name),
				Type: types.NodeTypeVariable,
				Name: name,
				Location: types.Location{
					FilePath:  file.Path,
					StartLine: lineNum,
				},
				Architecture: types.ArchitectureMetadata{
					IsPublic: false,
				},
				Confidence: types.Confidence{
					Score:     0.7,
					Source:    types.MirrorStatic,
					Reasoning: "Detected via import statement",
				},
				Metadata: &types.TypeScriptMetadata{
					PackageName: modulePath,
				},
			}
			result.Nodes = append(result.Nodes, n)
		}
		
		// Handle namespace import (match[2]): import * as foo from 'bar'
		if match[2] != "" {
			name := match[2]
			
			n := &types.Node{
				ID:   types.GenerateID(file.Path, lineNum, name),
				Type: types.NodeTypeVariable,
				Name: name,
				Location: types.Location{
					FilePath:  file.Path,
					StartLine: lineNum,
				},
				Architecture: types.ArchitectureMetadata{
					IsPublic: false,
				},
				Confidence: types.Confidence{
					Score:     0.7,
					Source:    types.MirrorStatic,
					Reasoning: "Detected via import statement",
				},
				Metadata: &types.TypeScriptMetadata{
					PackageName: modulePath,
				},
			}
			result.Nodes = append(result.Nodes, n)
		}
	}
}

func (p *Parser) parseExports(content string, file types.File, result *types.ParseResult) {
	matches := p.exportPattern.FindAllStringSubmatch(content, -1)
	
	for _, match := range matches {
		if len(match) > 1 && match[1] != "" {
			name := match[1]
			lineNum := p.findLineNumber(content, "export "+name)
			
			// Update existing node or create new one
			nodeID := types.GenerateID(file.Path, lineNum, name)
			if node, ok := findNodeInResult(result, nodeID); ok {
				node.Architecture.IsPublic = true
			} else {
				n := &types.Node{
					ID:   nodeID,
					Type: types.NodeTypeVariable,
					Name: name,
					Location: types.Location{
						FilePath:  file.Path,
						StartLine: lineNum,
					},
					Architecture: types.ArchitectureMetadata{
						IsPublic: true,
					},
					Confidence: types.Confidence{
						Score:     0.8,
						Source:    types.MirrorStatic,
						Reasoning: "Exported symbol",
					},
				}
				result.Nodes = append(result.Nodes, n)
			}
		}
	}
}

func (p *Parser) parseFunctions(content string, file types.File, result *types.ParseResult) {
	matches := p.functionPattern.FindAllStringSubmatchIndex(content, -1)
	
	for _, match := range matches {
		if len(match) >= 4 {
			name := content[match[2]:match[3]]
			lineNum := p.lineFromIndex(content, match[0])
			isExported := p.isExportedAtLine(content, match[0])
			
			n := &types.Node{
				ID:   types.GenerateID(file.Path, lineNum, name),
				Type: types.NodeTypeFunction,
				Name: name,
				Location: types.Location{
					FilePath:  file.Path,
					StartLine: lineNum,
				},
				Architecture: types.ArchitectureMetadata{
					IsPublic: isExported,
				},
				Confidence: types.Confidence{
					Score:     0.9,
					Source:    types.MirrorStatic,
					Reasoning: "Function declaration",
				},
				Metadata: &types.TypeScriptMetadata{
					IsComponent: isComponent(name),
				},
			}
			result.Nodes = append(result.Nodes, n)
		}
	}
}

func (p *Parser) parseClasses(content string, file types.File, result *types.ParseResult) {
	matches := p.classPattern.FindAllStringSubmatchIndex(content, -1)
	
	for _, match := range matches {
		if len(match) >= 4 {
			name := content[match[2]:match[3]]
			lineNum := p.lineFromIndex(content, match[0])
			isExported := p.isExportedAtLine(content, match[0])
			
			n := &types.Node{
				ID:   types.GenerateID(file.Path, lineNum, name),
				Type: types.NodeTypeClass,
				Name: name,
				Location: types.Location{
					FilePath:  file.Path,
					StartLine: lineNum,
				},
				Architecture: types.ArchitectureMetadata{
					IsPublic: isExported,
				},
				Confidence: types.Confidence{
					Score:     0.9,
					Source:    types.MirrorStatic,
					Reasoning: "Class declaration",
				},
			}
			result.Nodes = append(result.Nodes, n)
		}
	}
}

func (p *Parser) parseInterfaces(content string, file types.File, result *types.ParseResult) {
	matches := p.interfacePattern.FindAllStringSubmatchIndex(content, -1)
	
	for _, match := range matches {
		if len(match) >= 4 {
			name := content[match[2]:match[3]]
			lineNum := p.lineFromIndex(content, match[0])
			isExported := p.isExportedAtLine(content, match[0])
			
			n := &types.Node{
				ID:   types.GenerateID(file.Path, lineNum, name),
				Type: types.NodeTypeInterface,
				Name: name,
				Location: types.Location{
					FilePath:  file.Path,
					StartLine: lineNum,
				},
				Architecture: types.ArchitectureMetadata{
					IsPublic: isExported,
				},
				Confidence: types.Confidence{
					Score:     0.9,
					Source:    types.MirrorStatic,
					Reasoning: "Interface declaration",
				},
			}
			result.Nodes = append(result.Nodes, n)
		}
	}
}

func (p *Parser) parseVariables(content string, file types.File, result *types.ParseResult) {
	matches := p.variablePattern.FindAllStringSubmatchIndex(content, -1)
	
	for _, match := range matches {
		if len(match) >= 4 {
			name := content[match[2]:match[3]]
			lineNum := p.lineFromIndex(content, match[0])
			isExported := p.isExportedAtLine(content, match[0])
			
			// Check if this looks like a component
			isComp := isComponent(name)
			
			// Skip if we already found this as a function
			nodeID := types.GenerateID(file.Path, lineNum, name)
			if _, ok := findNodeInResult(result, nodeID); ok {
				continue
			}
			
			n := &types.Node{
				ID:   nodeID,
				Type: types.NodeTypeVariable,
				Name: name,
				Location: types.Location{
					FilePath:  file.Path,
					StartLine: lineNum,
				},
				Architecture: types.ArchitectureMetadata{
					IsPublic: isExported,
				},
				Confidence: types.Confidence{
					Score:     0.8,
					Source:    types.MirrorStatic,
					Reasoning: "Variable declaration",
				},
				Metadata: &types.TypeScriptMetadata{
					IsComponent: isComp,
				},
			}
			result.Nodes = append(result.Nodes, n)
		}
	}
}

func (p *Parser) inferLayer(result *types.ParseResult, path string) {
	// Infer layer from file path
	layer := inferLayerFromPath(path)
	
	for _, node := range result.Nodes {
		if node.Architecture.Layer == "" {
			node.Architecture.Layer = layer
		}
	}
}

// Helper methods

func (p *Parser) findLineNumber(content, search string) int {
	idx := strings.Index(content, search)
	if idx == -1 {
		return 1
	}
	return p.lineFromIndex(content, idx)
}

func (p *Parser) lineFromIndex(content string, index int) int {
	lines := 1
	for i := 0; i < index && i < len(content); i++ {
		if content[i] == '\n' {
			lines++
		}
	}
	return lines
}

func (p *Parser) isExportedAtLine(content string, index int) bool {
	// Check if "export" appears before this index on the same line
	lineStart := index
	for lineStart > 0 && content[lineStart-1] != '\n' {
		lineStart--
	}
	line := content[lineStart:index]
	return strings.Contains(line, "export")
}

func findNodeInResult(result *types.ParseResult, id string) (*types.Node, bool) {
	for _, node := range result.Nodes {
		if node.ID == id {
			return node, true
		}
	}
	return nil, false
}

// Layer inference (shared with existing codebase)
var layerPatterns = map[string]string{
	"components":   "ui",
	"component":    "ui",
	"ui":           "ui",
	"views":        "ui",
	"pages":        "ui",
	"app":          "ui",
	"api":          "api",
	"routes":       "api",
	"controllers":  "api",
	"handlers":     "api",
	"services":     "service",
	"service":      "service",
	"usecases":     "service",
	"domain":       "service",
	"workers":      "worker",
	"worker":       "worker",
	"jobs":         "worker",
	"tasks":        "worker",
	"connectors":   "connector",
	"adapter":      "connector",
	"adapters":     "connector",
	"clients":      "connector",
	"db":           "data",
	"database":     "data",
	"models":       "data",
	"repositories": "data",
	"store":        "data",
	"stores":       "data",
	"platform":     "platform",
	"infra":        "platform",
	"infrastructure": "platform",
	"config":       "platform",
	"utils":        "platform",
	"helpers":      "platform",
	"shared":       "platform",
}

func inferLayerFromPath(path string) string {
	parts := strings.Split(strings.ToLower(path), string(filepath.Separator))
	
	// Check each path component
	for _, part := range parts {
		if layer, ok := layerPatterns[part]; ok {
			return layer
		}
	}
	
	// Default layer
	return "service"
}

func isExportedName(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}

func isComponent(name string) bool {
	return isExportedName(name)
}
