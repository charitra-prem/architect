package symbols

import (
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

// TypeScriptParser parses TypeScript/JavaScript source files
type TypeScriptParser struct {
	lang *sitter.Language
}

// NewTypeScriptParser creates a new TypeScript parser
func NewTypeScriptParser() *TypeScriptParser {
	return &TypeScriptParser{
		lang: typescript.GetLanguage(),
	}
}

// Language returns the tree-sitter language
func (p *TypeScriptParser) Language() *sitter.Language {
	return p.lang
}

// Parse extracts symbols from TypeScript/JavaScript source
func (p *TypeScriptParser) Parse(content []byte, tree *sitter.Tree) []Symbol {
	var symbols []Symbol
	root := tree.RootNode()

	p.walk(root, content, &symbols)

	return symbols
}

func (p *TypeScriptParser) walk(node *sitter.Node, content []byte, symbols *[]Symbol) {
	switch node.Type() {
	case "function_declaration":
		if sym := p.parseFunction(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "method_definition":
		if sym := p.parseMethod(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "class_declaration":
		if sym := p.parseClass(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "interface_declaration":
		if sym := p.parseInterface(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "enum_declaration":
		if sym := p.parseEnum(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "import_statement":
		p.parseImport(node, content, symbols)

	case "lexical_declaration", "variable_declaration":
		// Check for arrow functions or function expressions
		p.parseVariableDecl(node, content, symbols)
	}

	// Recurse into children
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		p.walk(child, content, symbols)
	}
}

func (p *TypeScriptParser) parseFunction(node *sitter.Node, content []byte) *Symbol {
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
	if returnType := node.ChildByFieldName("return_type"); returnType != nil {
		sym.ReturnType = p.extractTypeAnnotation(returnType, content)
	}

	sym.Signature = p.buildFuncSignature(name, sym.Parameters, sym.ReturnType)

	return sym
}

func (p *TypeScriptParser) parseMethod(node *sitter.Node, content []byte) *Symbol {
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

	// Parse parameters
	if params := node.ChildByFieldName("parameters"); params != nil {
		sym.Parameters = p.parseParameters(params, content)
	}

	// Parse return type
	if returnType := node.ChildByFieldName("return_type"); returnType != nil {
		sym.ReturnType = p.extractTypeAnnotation(returnType, content)
	}

	sym.Signature = p.buildFuncSignature(name, sym.Parameters, sym.ReturnType)

	return sym
}

func (p *TypeScriptParser) parseClass(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	sym := &Symbol{
		Kind:      KindClass,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
		Signature: "class " + name,
	}

	// Parse class body for fields
	if body := node.ChildByFieldName("body"); body != nil {
		sym.Fields = p.parseClassBody(body, content)
	}

	return sym
}

func (p *TypeScriptParser) parseInterface(node *sitter.Node, content []byte) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	return &Symbol{
		Kind:      KindInterface,
		Name:      name,
		Line:      int(node.StartPoint().Row) + 1,
		Column:    int(node.StartPoint().Column),
		EndLine:   int(node.EndPoint().Row) + 1,
		EndColumn: int(node.EndPoint().Column),
		Signature: "interface " + name,
	}
}

func (p *TypeScriptParser) parseEnum(node *sitter.Node, content []byte) *Symbol {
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

func (p *TypeScriptParser) parseImport(node *sitter.Node, content []byte, symbols *[]Symbol) {
	// Find the import source (the string literal with the path)
	var importPath string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "string" {
			path := string(content[child.StartByte():child.EndByte()])
			// Remove quotes
			importPath = strings.Trim(path, "\"'`")
			break
		}
	}

	if importPath == "" {
		return
	}

	*symbols = append(*symbols, Symbol{
		Kind:       KindImport,
		Name:       importPath,
		ImportPath: importPath,
		Line:       int(node.StartPoint().Row) + 1,
		Column:     int(node.StartPoint().Column),
		Signature:  importPath,
	})
}

func (p *TypeScriptParser) parseVariableDecl(node *sitter.Node, content []byte, symbols *[]Symbol) {
	// Look for variable declarators
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "variable_declarator" {
			p.parseVariableDeclarator(child, content, symbols)
		}
	}
}

func (p *TypeScriptParser) parseVariableDeclarator(node *sitter.Node, content []byte, symbols *[]Symbol) {
	nameNode := node.ChildByFieldName("name")
	valueNode := node.ChildByFieldName("value")

	if nameNode == nil || valueNode == nil {
		return
	}

	// Check if value is an arrow function or function expression
	valueType := valueNode.Type()
	if valueType != "arrow_function" && valueType != "function" {
		return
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

	// Parse parameters from the arrow function/function expression
	if params := valueNode.ChildByFieldName("parameters"); params != nil {
		sym.Parameters = p.parseParameters(params, content)
	}

	// Parse return type
	if returnType := valueNode.ChildByFieldName("return_type"); returnType != nil {
		sym.ReturnType = p.extractTypeAnnotation(returnType, content)
	}

	sym.Signature = p.buildFuncSignature(name, sym.Parameters, sym.ReturnType)

	*symbols = append(*symbols, *sym)
}

func (p *TypeScriptParser) parseClassBody(node *sitter.Node, content []byte) []Field {
	var fields []Field

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)

		switch child.Type() {
		case "public_field_definition", "field_definition":
			if f := p.parseFieldDefinition(child, content); f != nil {
				fields = append(fields, *f)
			}
		}
	}

	return fields
}

func (p *TypeScriptParser) parseFieldDefinition(node *sitter.Node, content []byte) *Field {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])
	var fieldType string

	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		fieldType = p.extractTypeAnnotation(typeNode, content)
	}

	return &Field{
		Name: name,
		Type: fieldType,
	}
}

func (p *TypeScriptParser) parseParameters(node *sitter.Node, content []byte) []Parameter {
	var params []Parameter

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)

		switch child.Type() {
		case "required_parameter", "optional_parameter":
			if param := p.parseParam(child, content); param != nil {
				params = append(params, *param)
			}
		case "identifier":
			// Simple parameter without type annotation
			name := string(content[child.StartByte():child.EndByte()])
			params = append(params, Parameter{Name: name})
		}
	}

	return params
}

func (p *TypeScriptParser) parseParam(node *sitter.Node, content []byte) *Parameter {
	var name, paramType string

	// Look for pattern (the name) and type annotation
	if pattern := node.ChildByFieldName("pattern"); pattern != nil {
		name = string(content[pattern.StartByte():pattern.EndByte()])
	}

	if typeAnnotation := node.ChildByFieldName("type"); typeAnnotation != nil {
		paramType = p.extractTypeAnnotation(typeAnnotation, content)
	}

	if name == "" {
		return nil
	}

	return &Parameter{
		Name: name,
		Type: paramType,
	}
}

func (p *TypeScriptParser) extractTypeAnnotation(node *sitter.Node, content []byte) string {
	// Type annotation nodes often have a ":" prefix in the text
	text := string(content[node.StartByte():node.EndByte()])
	text = strings.TrimPrefix(text, ":")
	text = strings.TrimSpace(text)
	return text
}

func (p *TypeScriptParser) buildFuncSignature(name string, params []Parameter, returnType string) string {
	var paramStrs []string
	for _, p := range params {
		if p.Type != "" {
			paramStrs = append(paramStrs, p.Name+": "+p.Type)
		} else {
			paramStrs = append(paramStrs, p.Name)
		}
	}

	sig := "function " + name + "(" + strings.Join(paramStrs, ", ") + ")"
	if returnType != "" {
		sig += ": " + returnType
	}
	return sig
}
