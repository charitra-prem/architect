package symbols

import (
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
)

// GoParser parses Go source files
type GoParser struct {
	lang *sitter.Language
}

// NewGoParser creates a new Go parser
func NewGoParser() *GoParser {
	return &GoParser{
		lang: golang.GetLanguage(),
	}
}

// Language returns the tree-sitter language
func (p *GoParser) Language() *sitter.Language {
	return p.lang
}

// Parse extracts symbols from Go source
func (p *GoParser) Parse(content []byte, tree *sitter.Tree) []Symbol {
	var symbols []Symbol
	root := tree.RootNode()

	// Walk the tree and extract symbols
	p.walk(root, content, &symbols)

	return symbols
}

func (p *GoParser) walk(node *sitter.Node, content []byte, symbols *[]Symbol) {
	switch node.Type() {
	case "function_declaration":
		if sym := p.parseFunction(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "method_declaration":
		if sym := p.parseMethod(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "type_declaration":
		p.parseTypeDecl(node, content, symbols)

	case "import_declaration":
		p.parseImport(node, content, symbols)
	}

	// Recurse into children
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		p.walk(child, content, symbols)
	}
}

func (p *GoParser) parseFunction(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	sym := &Symbol{
		Kind:      KindFunction,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
	}

	// Parse parameters
	if params := node.ChildByFieldName("parameters"); params != nil {
		sym.Parameters = p.parseParameters(params, content)
	}

	// Parse return type
	if result := node.ChildByFieldName("result"); result != nil {
		sym.ReturnType = string(content[result.StartByte():result.EndByte()])
	}

	// Build signature
	sym.Signature = p.buildFuncSignature(name, sym.Parameters, sym.ReturnType)

	return sym
}

func (p *GoParser) parseMethod(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	sym := &Symbol{
		Kind:      KindMethod,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
	}

	// Parse receiver
	if receiver := node.ChildByFieldName("receiver"); receiver != nil {
		// Extract receiver type
		for i := 0; i < int(receiver.ChildCount()); i++ {
			child := receiver.Child(i)
			if child.Type() == "parameter_declaration" {
				if typeNode := child.ChildByFieldName("type"); typeNode != nil {
					sym.Receiver = string(content[typeNode.StartByte():typeNode.EndByte()])
				}
			}
		}
	}

	// Parse parameters
	if params := node.ChildByFieldName("parameters"); params != nil {
		sym.Parameters = p.parseParameters(params, content)
	}

	// Parse return type
	if result := node.ChildByFieldName("result"); result != nil {
		sym.ReturnType = string(content[result.StartByte():result.EndByte()])
	}

	// Build signature
	sig := p.buildFuncSignature(name, sym.Parameters, sym.ReturnType)
	if sym.Receiver != "" {
		sig = "(" + sym.Receiver + ") " + sig
	}
	sym.Signature = sig

	return sym
}

func (p *GoParser) parseTypeDecl(node *sitter.Node, content []byte, symbols *[]Symbol) {
	// Type declarations can have multiple specs
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "type_spec" {
			if sym := p.parseTypeSpec(child, content); sym != nil {
				*symbols = append(*symbols, *sym)
			}
		}
	}
}

func (p *GoParser) parseTypeSpec(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])
	typeNode := node.ChildByFieldName("type")
	if typeNode == nil {
		return nil
	}

	var kind SymbolKind
	var fields []Field

	switch typeNode.Type() {
	case "struct_type":
		kind = KindStruct
		fields = p.parseStructFields(typeNode, content)
	case "interface_type":
		kind = KindInterface
	default:
		// Type alias - treat as struct for simplicity
		kind = KindStruct
	}

	return &Symbol{
		Kind:      kind,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
		Fields:    fields,
		Signature: "type " + name,
	}
}

func (p *GoParser) parseStructFields(node *sitter.Node, content []byte) []Field {
	var fields []Field

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "field_declaration_list" {
			for j := 0; j < int(child.ChildCount()); j++ {
				field := child.Child(j)
				if field.Type() == "field_declaration" {
					f := p.parseField(field, content)
					fields = append(fields, f...)
				}
			}
		}
	}

	return fields
}

func (p *GoParser) parseField(node *sitter.Node, content []byte) []Field {
	var fields []Field

	var names []string
	var fieldType string
	var tag string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "field_identifier":
			names = append(names, string(content[child.StartByte():child.EndByte()]))
		case "raw_string_literal", "interpreted_string_literal":
			tag = string(content[child.StartByte():child.EndByte()])
		default:
			if fieldType == "" {
				fieldType = string(content[child.StartByte():child.EndByte()])
			}
		}
	}

	// Handle embedded fields (no name, just type)
	if len(names) == 0 && fieldType != "" {
		names = append(names, fieldType)
	}

	for _, name := range names {
		fields = append(fields, Field{
			Name: name,
			Type: fieldType,
			Tag:  tag,
		})
	}

	return fields
}

func (p *GoParser) parseImport(node *sitter.Node, content []byte, symbols *[]Symbol) {
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "import_spec":
			if sym := p.parseImportSpec(child, content); sym != nil {
				*symbols = append(*symbols, *sym)
			}
		case "import_spec_list":
			for j := 0; j < int(child.ChildCount()); j++ {
				spec := child.Child(j)
				if spec.Type() == "import_spec" {
					if sym := p.parseImportSpec(spec, content); sym != nil {
						*symbols = append(*symbols, *sym)
					}
				}
			}
		}
	}
}

func (p *GoParser) parseImportSpec(node *sitter.Node, content []byte) *Symbol {
	var alias string
	var path string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "package_identifier", "blank_identifier", "dot":
			alias = string(content[child.StartByte():child.EndByte()])
		case "interpreted_string_literal":
			path = string(content[child.StartByte():child.EndByte()])
			// Remove quotes
			path = strings.Trim(path, "\"")
		}
	}

	if path == "" {
		return nil
	}

	return &Symbol{
		Kind:       KindImport,
		Name:       path,
		ImportPath: path,
		Alias:      alias,
		Line:       int(node.StartPoint().Row) + 1,
		Column:     int(node.StartPoint().Column),
		Signature:  path,
	}
}

func (p *GoParser) parseParameters(node *sitter.Node, content []byte) []Parameter {
	var params []Parameter

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "parameter_declaration" {
			ps := p.parseParamDecl(child, content)
			params = append(params, ps...)
		}
	}

	return params
}

func (p *GoParser) parseParamDecl(node *sitter.Node, content []byte) []Parameter {
	var params []Parameter
	var names []string
	var paramType string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "identifier":
			names = append(names, string(content[child.StartByte():child.EndByte()]))
		default:
			if paramType == "" && child.Type() != "," {
				paramType = string(content[child.StartByte():child.EndByte()])
			}
		}
	}

	// If no names, it's just a type (like in interface method signatures)
	if len(names) == 0 {
		params = append(params, Parameter{Type: paramType})
	} else {
		for _, name := range names {
			params = append(params, Parameter{Name: name, Type: paramType})
		}
	}

	return params
}

func (p *GoParser) buildFuncSignature(name string, params []Parameter, returnType string) string {
	var paramStrs []string
	for _, p := range params {
		if p.Name != "" {
			paramStrs = append(paramStrs, p.Name+" "+p.Type)
		} else {
			paramStrs = append(paramStrs, p.Type)
		}
	}

	sig := "func " + name + "(" + strings.Join(paramStrs, ", ") + ")"
	if returnType != "" {
		sig += " " + returnType
	}
	return sig
}
