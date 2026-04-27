package symbols

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	sitter "github.com/smacker/go-tree-sitter"
)

// LanguageParser defines the interface for language-specific parsers
type LanguageParser interface {
	Language() *sitter.Language
	Parse(content []byte, tree *sitter.Tree) []Symbol
}

// Parser coordinates parsing across multiple languages
type Parser struct {
	parsers map[string]LanguageParser
}

// NewParser creates a new multi-language parser
func NewParser() *Parser {
	p := &Parser{
		parsers: make(map[string]LanguageParser),
	}

	// Register language parsers
	p.parsers["go"] = NewGoParser()
	p.parsers["typescript"] = NewTypeScriptParser()
	p.parsers["python"] = NewPythonParser()
	p.parsers["rust"] = NewRustParser()

	return p
}

// ParseFile parses a file and returns its symbol index
func (p *Parser) ParseFile(filePath string) (*FileIndex, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	lang := detectLanguage(filePath)
	if lang == "" {
		return nil, fmt.Errorf("unsupported file type: %s", filePath)
	}

	parser, ok := p.parsers[lang]
	if !ok {
		return nil, fmt.Errorf("no parser for language: %s", lang)
	}

	// Create tree-sitter parser
	tsParser := sitter.NewParser()
	tsParser.SetLanguage(parser.Language())

	tree, err := tsParser.ParseCtx(context.Background(), nil, content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse: %w", err)
	}

	symbols := parser.Parse(content, tree)

	// Compute content hash
	hash := fmt.Sprintf("%x", sha256.Sum256(content))

	return &FileIndex{
		FilePath:    filePath,
		Language:    lang,
		Hash:        hash[:16], // Use first 16 chars
		LastIndexed: time.Now(),
		Symbols:     symbols,
	}, nil
}

// detectLanguage returns the language name based on file extension
func detectLanguage(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))

	switch ext {
	case ".go":
		return "go"
	case ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs":
		return "typescript"
	case ".py", ".pyw":
		return "python"
	case ".rs":
		return "rust"
	default:
		return ""
	}
}

// SupportedExtensions returns all file extensions supported by the parser
func SupportedExtensions() []string {
	return []string{".go", ".ts", ".tsx", ".js", ".jsx", ".mjs", ".cjs", ".py", ".pyw", ".rs"}
}

// IsSupported checks if a file path is supported
func IsSupported(filePath string) bool {
	ext := strings.ToLower(filepath.Ext(filePath))
	for _, supported := range SupportedExtensions() {
		if ext == supported {
			return true
		}
	}
	return false
}
