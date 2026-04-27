package symbols

import (
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/rust"
)

// RustParser parses Rust source files
type RustParser struct {
	lang *sitter.Language
}

// NewRustParser creates a new Rust parser
func NewRustParser() *RustParser {
	return &RustParser{
		lang: rust.GetLanguage(),
	}
}

// Language returns the tree-sitter language
func (p *RustParser) Language() *sitter.Language {
	return p.lang
}

// Parse extracts symbols from Rust source
func (p *RustParser) Parse(content []byte, tree *sitter.Tree) []Symbol {
	var symbols []Symbol
	root := tree.RootNode()

	p.walk(root, content, &symbols, "")

	return symbols
}

func (p *RustParser) walk(node *sitter.Node, content []byte, symbols *[]Symbol, implType string) {
	switch node.Type() {
	case "function_item":
		if sym := p.parseFunction(node, content, implType); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "struct_item":
		if sym := p.parseStruct(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "enum_item":
		if sym := p.parseEnum(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "trait_item":
		if sym := p.parseTrait(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "impl_item":
		// Extract the type being implemented for and walk the impl body
		typeName := p.getImplTypeName(node, content)
		if body := p.getImplBody(node); body != nil {
			for i := 0; i < int(body.ChildCount()); i++ {
				child := body.Child(i)
				p.walk(child, content, symbols, typeName)
			}
		}
		return // Don't recurse normally

	case "use_declaration":
		p.parseUse(node, content, symbols)
	}

	// Recurse into children
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		p.walk(child, content, symbols, implType)
	}
}

func (p *RustParser) parseFunction(node *sitter.Node, content []byte, implType string) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	// Determine if this is a method (inside an impl block)
	kind := KindFunction
	receiver := ""
	if implType != "" {
		kind = KindMethod
		receiver = implType
	}

	sym := &Symbol{
		Kind:      kind,
		Name:      name,
		Receiver:  receiver,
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
	if returnType := node.ChildByFieldName("return_type"); returnType != nil {
		sym.ReturnType = string(content[returnType.StartByte():returnType.EndByte()])
	}

	sym.Signature = p.buildFuncSignature(name, sym.Parameters, sym.ReturnType, receiver)

	return sym
}

func (p *RustParser) parseStruct(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	sym := &Symbol{
		Kind:      KindStruct,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
		Signature: "struct " + name,
	}

	// Parse struct fields
	if body := node.ChildByFieldName("body"); body != nil {
		sym.Fields = p.parseStructFields(body, content)
	}

	return sym
}

func (p *RustParser) parseEnum(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	return &Symbol{
		Kind:      KindEnum,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
		Signature: "enum " + name,
	}
}

func (p *RustParser) parseTrait(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	return &Symbol{
		Kind:      KindInterface, // Treating trait as interface
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
		Signature: "trait " + name,
	}
}

func (p *RustParser) parseUse(node *sitter.Node, content []byte, symbols *[]Symbol) {
	// Extract use path
	var path string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "use_clause", "scoped_identifier", "identifier", "use_wildcard", "use_list", "scoped_use_list":
			path = string(content[child.StartByte():child.EndByte()])
		}
	}

	if path == "" {
		return
	}

	*symbols = append(*symbols, Symbol{
		Kind:       KindImport,
		Name:       path,
		ImportPath: path,
		Line:       int(node.StartPoint().Row) + 1,
		Column:     int(node.StartPoint().Column),
		Signature:  path,
	})
}

func (p *RustParser) getImplTypeName(node *sitter.Node, content []byte) string {
	// Look for the type being implemented
	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		return string(content[typeNode.StartByte():typeNode.EndByte()])
	}

	// Also check for trait impl (impl Trait for Type)
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "type_identifier" || child.Type() == "generic_type" {
			return string(content[child.StartByte():child.EndByte()])
		}
	}

	return ""
}

func (p *RustParser) getImplBody(node *sitter.Node) *sitter.Node {
	return node.ChildByFieldName("body")
}

func (p *RustParser) parseStructFields(body *sitter.Node, content []byte) []Field {
	var fields []Field

	for i := 0; i < int(body.ChildCount()); i++ {
		child := body.Child(i)
		if child.Type() == "field_declaration" {
			if f := p.parseFieldDeclaration(child, content); f != nil {
				fields = append(fields, *f)
			}
		}
	}

	return fields
}

func (p *RustParser) parseFieldDeclaration(node *sitter.Node, content []byte) *Field {
	var name, fieldType string

	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		name = string(content[nameNode.StartByte():nameNode.EndByte()])
	}

	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		fieldType = string(content[typeNode.StartByte():typeNode.EndByte()])
	}

	if name == "" {
		return nil
	}

	return &Field{
		Name: name,
		Type: fieldType,
	}
}

func (p *RustParser) parseParameters(node *sitter.Node, content []byte) []Parameter {
	var params []Parameter

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)

		switch child.Type() {
		case "parameter":
			if param := p.parseParameter(child, content); param != nil {
				params = append(params, *param)
			}
		case "self_parameter":
			// Skip self parameter, it's implicit in Rust methods
			continue
		}
	}

	return params
}

func (p *RustParser) parseParameter(node *sitter.Node, content []byte) *Parameter {
	var name, paramType string

	if pattern := node.ChildByFieldName("pattern"); pattern != nil {
		name = string(content[pattern.StartByte():pattern.EndByte()])
	}

	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		paramType = string(content[typeNode.StartByte():typeNode.EndByte()])
	}

	if name == "" {
		return nil
	}

	return &Parameter{
		Name: name,
		Type: paramType,
	}
}

func (p *RustParser) buildFuncSignature(name string, params []Parameter, returnType string, receiver string) string {
	var paramStrs []string
	for _, p := range params {
		if p.Type != "" {
			paramStrs = append(paramStrs, p.Name+": "+p.Type)
		} else {
			paramStrs = append(paramStrs, p.Name)
		}
	}

	var sig string
	if receiver != "" {
		sig = receiver + "::" + name + "(" + strings.Join(paramStrs, ", ") + ")"
	} else {
		sig = "fn " + name + "(" + strings.Join(paramStrs, ", ") + ")"
	}

	if returnType != "" {
		sig += " -> " + returnType
	}

	return sig
}
