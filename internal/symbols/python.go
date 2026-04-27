package symbols

import (
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/python"
)

// PythonParser parses Python source files
type PythonParser struct {
	lang *sitter.Language
}

// NewPythonParser creates a new Python parser
func NewPythonParser() *PythonParser {
	return &PythonParser{
		lang: python.GetLanguage(),
	}
}

// Language returns the tree-sitter language
func (p *PythonParser) Language() *sitter.Language {
	return p.lang
}

// Parse extracts symbols from Python source
func (p *PythonParser) Parse(content []byte, tree *sitter.Tree) []Symbol {
	var symbols []Symbol
	root := tree.RootNode()

	p.walk(root, content, &symbols, "")

	return symbols
}

func (p *PythonParser) walk(node *sitter.Node, content []byte, symbols *[]Symbol, className string) {
	switch node.Type() {
	case "function_definition":
		if sym := p.parseFunction(node, content, className); sym != nil {
			*symbols = append(*symbols, *sym)
		}

	case "class_definition":
		if sym := p.parseClass(node, content); sym != nil {
			*symbols = append(*symbols, *sym)
			// Walk class body with class name context
			if body := p.getClassBody(node); body != nil {
				p.walk(body, content, symbols, sym.Name)
			}
		}
		return // Don't recurse normally, we handle class body specially

	case "import_statement", "import_from_statement":
		p.parseImport(node, content, symbols)
	}

	// Recurse into children
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		p.walk(child, content, symbols, className)
	}
}

func (p *PythonParser) parseFunction(node *sitter.Node, content []byte, className string) *Symbol {
	nameNode := node.ChildByFieldName("name")
	if nameNode == nil {
		return nil
	}

	name := string(content[nameNode.StartByte():nameNode.EndByte()])

	// Determine if this is a method (inside a class)
	kind := KindFunction
	receiver := ""
	if className != "" {
		kind = KindMethod
		receiver = className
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
		sym.Parameters = p.parseParameters(params, content, className != "")
	}

	// Parse return type annotation
	if returnType := node.ChildByFieldName("return_type"); returnType != nil {
		sym.ReturnType = string(content[returnType.StartByte():returnType.EndByte()])
	}

	sym.Signature = p.buildFuncSignature(name, sym.Parameters, sym.ReturnType, receiver)

	return sym
}

func (p *PythonParser) parseClass(node *sitter.Node, content []byte) *Symbol {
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

	// Try to extract fields from __init__ method
	if body := p.getClassBody(node); body != nil {
		sym.Fields = p.extractClassFields(body, content)
	}

	return sym
}

func (p *PythonParser) getClassBody(node *sitter.Node) *sitter.Node {
	return node.ChildByFieldName("body")
}

func (p *PythonParser) extractClassFields(body *sitter.Node, content []byte) []Field {
	var fields []Field

	// Look for __init__ method and extract self.x assignments
	for i := 0; i < int(body.ChildCount()); i++ {
		child := body.Child(i)
		if child.Type() == "function_definition" {
			nameNode := child.ChildByFieldName("name")
			if nameNode == nil {
				continue
			}
			name := string(content[nameNode.StartByte():nameNode.EndByte()])
			if name == "__init__" {
				// Found __init__, extract self.x = ... assignments
				if initBody := child.ChildByFieldName("body"); initBody != nil {
					fields = append(fields, p.extractSelfAssignments(initBody, content)...)
				}
				break
			}
		}
	}

	return fields
}

func (p *PythonParser) extractSelfAssignments(node *sitter.Node, content []byte) []Field {
	var fields []Field
	seen := make(map[string]bool)

	var walkForAssignments func(n *sitter.Node)
	walkForAssignments = func(n *sitter.Node) {
		if n.Type() == "assignment" || n.Type() == "expression_statement" {
			// Look for self.x patterns
			for i := 0; i < int(n.ChildCount()); i++ {
				child := n.Child(i)
				if child.Type() == "assignment" {
					walkForAssignments(child)
				} else if child.Type() == "attribute" {
					// Check if it's self.something
					text := string(content[child.StartByte():child.EndByte()])
					if strings.HasPrefix(text, "self.") {
						fieldName := strings.TrimPrefix(text, "self.")
						if !seen[fieldName] && !strings.Contains(fieldName, ".") {
							seen[fieldName] = true
							fields = append(fields, Field{Name: fieldName})
						}
					}
				}
			}
		}

		for i := 0; i < int(n.ChildCount()); i++ {
			walkForAssignments(n.Child(i))
		}
	}

	walkForAssignments(node)
	return fields
}

func (p *PythonParser) parseImport(node *sitter.Node, content []byte, symbols *[]Symbol) {
	nodeType := node.Type()

	if nodeType == "import_statement" {
		// import foo, bar
		for i := 0; i < int(node.ChildCount()); i++ {
			child := node.Child(i)
			if child.Type() == "dotted_name" || child.Type() == "aliased_import" {
				importPath := p.extractImportPath(child, content)
				if importPath != "" {
					*symbols = append(*symbols, Symbol{
						Kind:       KindImport,
						Name:       importPath,
						ImportPath: importPath,
						Line:       int(node.StartPoint().Row) + 1,
						Column:     int(node.StartPoint().Column),
						Signature:  importPath,
					})
				}
			}
		}
	} else if nodeType == "import_from_statement" {
		// from foo import bar
		var moduleName string
		if moduleNode := node.ChildByFieldName("module_name"); moduleNode != nil {
			moduleName = string(content[moduleNode.StartByte():moduleNode.EndByte()])
		}

		if moduleName != "" {
			*symbols = append(*symbols, Symbol{
				Kind:       KindImport,
				Name:       moduleName,
				ImportPath: moduleName,
				Line:       int(node.StartPoint().Row) + 1,
				Column:     int(node.StartPoint().Column),
				Signature:  moduleName,
			})
		}
	}
}

func (p *PythonParser) extractImportPath(node *sitter.Node, content []byte) string {
	if node.Type() == "aliased_import" {
		// import foo as bar -> extract foo
		if nameNode := node.ChildByFieldName("name"); nameNode != nil {
			return string(content[nameNode.StartByte():nameNode.EndByte()])
		}
	}
	return string(content[node.StartByte():node.EndByte()])
}

func (p *PythonParser) parseParameters(node *sitter.Node, content []byte, isMethod bool) []Parameter {
	var params []Parameter

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)

		switch child.Type() {
		case "identifier":
			name := string(content[child.StartByte():child.EndByte()])
			// Skip 'self' and 'cls' for methods
			if isMethod && (name == "self" || name == "cls") {
				continue
			}
			params = append(params, Parameter{Name: name})

		case "typed_parameter":
			if param := p.parseTypedParameter(child, content, isMethod); param != nil {
				params = append(params, *param)
			}

		case "default_parameter", "typed_default_parameter":
			if param := p.parseDefaultParameter(child, content, isMethod); param != nil {
				params = append(params, *param)
			}

		case "list_splat_pattern", "dictionary_splat_pattern":
			name := string(content[child.StartByte():child.EndByte()])
			params = append(params, Parameter{Name: name})
		}
	}

	return params
}

func (p *PythonParser) parseTypedParameter(node *sitter.Node, content []byte, isMethod bool) *Parameter {
	var name, paramType string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		switch child.Type() {
		case "identifier":
			name = string(content[child.StartByte():child.EndByte()])
		case "type":
			paramType = string(content[child.StartByte():child.EndByte()])
		}
	}

	// Skip 'self' and 'cls' for methods
	if isMethod && (name == "self" || name == "cls") {
		return nil
	}

	if name == "" {
		return nil
	}

	return &Parameter{
		Name: name,
		Type: paramType,
	}
}

func (p *PythonParser) parseDefaultParameter(node *sitter.Node, content []byte, isMethod bool) *Parameter {
	var name, paramType string

	if nameNode := node.ChildByFieldName("name"); nameNode != nil {
		name = string(content[nameNode.StartByte():nameNode.EndByte()])
	}

	if typeNode := node.ChildByFieldName("type"); typeNode != nil {
		paramType = string(content[typeNode.StartByte():typeNode.EndByte()])
	}

	// Skip 'self' and 'cls' for methods
	if isMethod && (name == "self" || name == "cls") {
		return nil
	}

	if name == "" {
		return nil
	}

	return &Parameter{
		Name: name,
		Type: paramType,
	}
}

func (p *PythonParser) buildFuncSignature(name string, params []Parameter, returnType string, receiver string) string {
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
		sig = receiver + "." + name + "(" + strings.Join(paramStrs, ", ") + ")"
	} else {
		sig = "def " + name + "(" + strings.Join(paramStrs, ", ") + ")"
	}

	if returnType != "" {
		sig += " -> " + returnType
	}

	return sig
}
