package symbols

import "time"

// SymbolKind represents the type of symbol
type SymbolKind int

const (
	KindFunction SymbolKind = iota
	KindMethod
	KindClass
	KindStruct
	KindInterface
	KindEnum
	KindImport
)

func (k SymbolKind) String() string {
	switch k {
	case KindFunction:
		return "function"
	case KindMethod:
		return "method"
	case KindClass:
		return "class"
	case KindStruct:
		return "struct"
	case KindInterface:
		return "interface"
	case KindEnum:
		return "enum"
	case KindImport:
		return "import"
	default:
		return "unknown"
	}
}

// ParseSymbolKind converts a string to SymbolKind
func ParseSymbolKind(s string) (SymbolKind, bool) {
	switch s {
	case "function":
		return KindFunction, true
	case "method":
		return KindMethod, true
	case "class":
		return KindClass, true
	case "struct":
		return KindStruct, true
	case "interface":
		return KindInterface, true
	case "enum":
		return KindEnum, true
	case "import":
		return KindImport, true
	default:
		return 0, false
	}
}

// Parameter represents a function/method parameter
type Parameter struct {
	Name string
	Type string
}

// Field represents a struct/class field
type Field struct {
	Name string
	Type string
	Tag  string // For Go struct tags
}

// Symbol represents an extracted code symbol
type Symbol struct {
	Kind       SymbolKind
	Name       string
	Line       int
	Column     int
	EndLine    int
	EndColumn  int

	// Function/Method specific
	Parameters []Parameter
	ReturnType string
	Receiver   string // For Go methods (receiver type)

	// Class/Struct specific
	Fields []Field

	// Import specific
	ImportPath string
	Alias      string

	// General
	Signature string
}

// FileIndex represents all symbols in a single file
type FileIndex struct {
	FilePath    string
	Language    string
	Hash        string // Content hash for change detection
	LastIndexed time.Time
	Symbols     []Symbol
}

// IndexStats holds statistics about the index
type IndexStats struct {
	TotalFiles    int
	TotalSymbols  int
	FunctionCount int
	MethodCount   int
	ClassCount    int
	StructCount   int
	ImportCount   int
	ByLanguage    map[string]int
}
