package types

import (
	"context"
)

// Parser is the interface implemented by all language parsers
type Parser interface {
	// Name returns the parser name
	Name() string

	// SupportedLanguages returns the languages this parser handles
	SupportedLanguages() []string

	// SupportedExtensions returns file extensions this parser handles
	SupportedExtensions() []string

	// DetectFramework attempts to detect the framework used in a project
	// Returns the detected framework and a confidence score (0-1)
	DetectFramework(root string) (string, float64)

	// Parse parses a single file
	Parse(ctx context.Context, file File) (*ParseResult, error)

	// ParseBatch parses multiple files efficiently
	ParseBatch(ctx context.Context, files []File) ([]*ParseResult, error)
}

// ParserRegistry manages available parsers
type ParserRegistry struct {
	parsers    map[string]Parser    // language -> parser
	extensions map[string]Parser    // extension -> parser
}

// NewParserRegistry creates a new parser registry
func NewParserRegistry() *ParserRegistry {
	return &ParserRegistry{
		parsers:    make(map[string]Parser),
		extensions: make(map[string]Parser),
	}
}

// Register adds a parser to the registry
func (r *ParserRegistry) Register(p Parser) {
	for _, lang := range p.SupportedLanguages() {
		r.parsers[lang] = p
	}
	for _, ext := range p.SupportedExtensions() {
		r.extensions[ext] = p
	}
}

// GetParserByLanguage returns the parser for a given language
func (r *ParserRegistry) GetParserByLanguage(language string) (Parser, bool) {
	p, ok := r.parsers[language]
	return p, ok
}

// GetParserByExtension returns the parser for a given file extension
func (r *ParserRegistry) GetParserByExtension(ext string) (Parser, bool) {
	p, ok := r.extensions[ext]
	return p, ok
}

// DetectLanguage attempts to detect the language from file content
func (r *ParserRegistry) DetectLanguage(file File) (string, float64) {
	// Try by extension first
	if p, ok := r.GetParserByExtension(getExtension(file.Path)); ok {
		return p.SupportedLanguages()[0], 0.9
	}

	// TODO: Content-based detection
	return "", 0
}

func getExtension(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '.' {
			return path[i:]
		}
		if path[i] == '/' || path[i] == '\\' {
			break
		}
	}
	return ""
}

// Language-specific metadata types

// TypeScriptMetadata contains TypeScript/React specific information
type TypeScriptMetadata struct {
	Framework          string   `json:"framework"`            // react, vue, angular, etc.
	IsComponent        bool     `json:"is_component"`
	IsHook             bool     `json:"is_hook"`
	IsServerComponent  bool     `json:"is_server_component"`
	Props              []string `json:"props"`
	HooksUsed          []string `json:"hooks_used"`
	PackageName        string   `json:"package_name"`
	IsDefaultExport    bool     `json:"is_default_export"`
	NamedExports       []string `json:"named_exports"`
}

// GoMetadata contains Go specific information
type GoMetadata struct {
	PackagePath           string   `json:"package_path"`
	ModulePath            string   `json:"module_path"`
	IsInterface           bool     `json:"is_interface"`
	IsStruct              bool     `json:"is_struct"`
	Methods               []string `json:"methods"`
	InterfacesImplemented []string `json:"interfaces_implemented"`
	IsExported            bool     `json:"is_exported"`
}

// PythonMetadata contains Python specific information
type PythonMetadata struct {
	ModulePath    string   `json:"module_path"`
	PackageName   string   `json:"package_name"`
	IsClass       bool     `json:"is_class"`
	IsFunction    bool     `json:"is_function"`
	IsAsync       bool     `json:"is_async"`
	Decorators    []string `json:"decorators"`
	TypeHints     string   `json:"type_hints"`
}

// TerraformMetadata contains Terraform specific information
type TerraformMetadata struct {
	ResourceType string            `json:"resource_type"`
	Provider     string            `json:"provider"`
	Attributes   map[string]string `json:"attributes"`
	Dependencies []string          `json:"dependencies"`
}
