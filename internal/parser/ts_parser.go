package parser

import (
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/typescript/tsx"
	"github.com/smacker/go-tree-sitter/typescript/typescript"

	"github.com/context-plus/server/internal/store"
)

type TypeScriptParser struct {
	isTypeScript bool
	isTSX        bool
}

func NewTypeScriptParser() *TypeScriptParser {
	return &TypeScriptParser{
		isTypeScript: true,
		isTSX:        false,
	}
}

func NewTSXParser() *TypeScriptParser {
	return &TypeScriptParser{
		isTypeScript: true,
		isTSX:        true,
	}
}

func NewJavaScriptParser() *TypeScriptParser {
	return &TypeScriptParser{
		isTypeScript: false,
		isTSX:        false,
	}
}

func NewJSXParser() *TypeScriptParser {
	return &TypeScriptParser{
		isTypeScript: false,
		isTSX:        true,
	}
}

func (p *TypeScriptParser) CanParse(path string) bool {
	ext := filepath.Ext(path)
	if p.isTypeScript {
		if p.isTSX {
			return ext == ".tsx"
		}
		return ext == ".ts"
	}
	if p.isTSX {
		return ext == ".jsx"
	}
	return ext == ".js"
}

func (p *TypeScriptParser) Parse(path string, content []byte) (*ParseResult, error) {
	parser := sitter.NewParser()
	defer parser.Close()

	var lang *sitter.Language
	if p.isTypeScript {
		if p.isTSX {
			lang = tsx.GetLanguage()
		} else {
			lang = typescript.GetLanguage()
		}
	} else {
		lang = javascript.GetLanguage()
	}

	parser.SetLanguage(lang)

	tree := parser.Parse(nil, content)
	defer tree.Close()

	root := tree.RootNode()

	var symbols []store.Symbol
	var references []ReferenceInfo

	p.extractSymbols(root, content, path, &symbols)
	p.extractReferences(root, content, path, &references)

	return &ParseResult{
		Symbols:    symbols,
		References: references,
	}, nil
}

func (p *TypeScriptParser) extractSymbols(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	if node == nil {
		return
	}

	nodeType := node.Type()

	switch nodeType {
	case "function_declaration", "function":
		p.extractFunction(node, content, filePath, symbols, "function")
	case "arrow_function":
		p.extractArrowFunction(node, content, filePath, symbols)
	case "method_definition":
		p.extractMethod(node, content, filePath, symbols)
	case "class_declaration", "class":
		p.extractClass(node, content, filePath, symbols)
	case "interface_declaration":
		p.extractInterface(node, content, filePath, symbols)
	case "type_alias_declaration":
		p.extractTypeAlias(node, content, filePath, symbols)
	case "enum_declaration":
		p.extractEnum(node, content, filePath, symbols)
	case "variable_declarator":
		p.extractVariable(node, content, filePath, symbols)
	case "lexical_declaration":
		p.extractLexicalDeclaration(node, content, filePath, symbols)
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		p.extractSymbols(child, content, filePath, symbols)
	}
}

func (p *TypeScriptParser) extractFunction(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol, kind string) {
	var name string
	var isAsync bool

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "identifier" {
			name = p.nodeText(child, content)
			break
		}
		if child.Type() == "async" {
			isAsync = true
		}
	}

	if name == "" {
		return
	}

	signature := name + "(...)"
	if isAsync {
		signature = "async " + signature
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      kind,
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: signature,
	})
}

func (p *TypeScriptParser) extractArrowFunction(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	parent := node.Parent()
	if parent != nil && parent.Type() == "variable_declarator" {
		for i := 0; i < int(parent.ChildCount()); i++ {
			child := parent.Child(i)
			if child.Type() == "identifier" {
				name := p.nodeText(child, content)
				*symbols = append(*symbols, store.Symbol{
					FilePath:  filePath,
					Name:      name,
					Kind:      "function",
					StartLine: int(node.StartPoint().Row) + 1,
					EndLine:   int(node.EndPoint().Row) + 1,
					Signature: name + " = (...) => {...}",
				})
				break
			}
		}
	}
}

func (p *TypeScriptParser) extractMethod(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var name string
	var isAsync bool
	var isStatic bool

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		childType := child.Type()

		if childType == "property_identifier" || childType == "identifier" {
			name = p.nodeText(child, content)
		}
		if childType == "async" {
			isAsync = true
		}
		if childType == "static" {
			isStatic = true
		}
	}

	if name == "" {
		return
	}

	signature := name + "(...)"
	if isAsync {
		signature = "async " + signature
	}
	if isStatic {
		signature = "static " + signature
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      "method",
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: signature,
	})
}

func (p *TypeScriptParser) extractClass(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var name string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "type_identifier" || child.Type() == "identifier" {
			name = p.nodeText(child, content)
			break
		}
	}

	if name == "" {
		return
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      "class",
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: "class " + name,
	})
}

func (p *TypeScriptParser) extractInterface(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var name string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "type_identifier" {
			name = p.nodeText(child, content)
			break
		}
	}

	if name == "" {
		return
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      "interface",
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: "interface " + name,
	})
}

func (p *TypeScriptParser) extractTypeAlias(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var name string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "type_identifier" {
			name = p.nodeText(child, content)
			break
		}
	}

	if name == "" {
		return
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      "type",
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: "type " + name,
	})
}

func (p *TypeScriptParser) extractEnum(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var name string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "identifier" {
			name = p.nodeText(child, content)
			break
		}
	}

	if name == "" {
		return
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      "enum",
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: "enum " + name,
	})
}

func (p *TypeScriptParser) extractVariable(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var name string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "identifier" {
			name = p.nodeText(child, content)
			break
		}
	}

	if name == "" {
		return
	}

	parent := node.Parent()
	kind := "variable"
	if parent != nil && parent.Type() == "variable_declaration" {
		for i := 0; i < int(parent.ChildCount()); i++ {
			child := parent.Child(i)
			if child.Type() == "const" {
				kind = "constant"
				break
			}
		}
	}

	*symbols = append(*symbols, store.Symbol{
		FilePath:  filePath,
		Name:      name,
		Kind:      kind,
		StartLine: int(node.StartPoint().Row) + 1,
		EndLine:   int(node.EndPoint().Row) + 1,
		Signature: kind + " " + name,
	})
}

func (p *TypeScriptParser) extractLexicalDeclaration(node *sitter.Node, content []byte, filePath string, symbols *[]store.Symbol) {
	var kind string
	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "const" {
			kind = "constant"
		} else if child.Type() == "let" {
			kind = "variable"
		}
	}

	if kind == "" {
		return
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "variable_declarator" {
			for j := 0; j < int(child.ChildCount()); j++ {
				grandchild := child.Child(j)
				if grandchild.Type() == "identifier" {
					name := p.nodeText(grandchild, content)
					*symbols = append(*symbols, store.Symbol{
						FilePath:  filePath,
						Name:      name,
						Kind:      kind,
						StartLine: int(child.StartPoint().Row) + 1,
						EndLine:   int(child.EndPoint().Row) + 1,
						Signature: kind + " " + name,
					})
					break
				}
			}
		}
	}
}

func (p *TypeScriptParser) extractReferences(node *sitter.Node, content []byte, filePath string, references *[]ReferenceInfo) {
	if node == nil {
		return
	}

	nodeType := node.Type()
	currentFunction := p.findEnclosingFunction(node, content)

	switch nodeType {
	case "call_expression":
		p.extractCallReference(node, content, filePath, currentFunction, references)
	case "new_expression":
		p.extractNewReference(node, content, filePath, currentFunction, references)
	case "import_statement":
		p.extractImportReference(node, content, filePath, references)
	}

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		p.extractReferences(child, content, filePath, references)
	}
}

func (p *TypeScriptParser) extractCallReference(node *sitter.Node, content []byte, filePath string, currentFunction string, references *[]ReferenceInfo) {
	var targetName string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		childType := child.Type()

		if childType == "identifier" {
			targetName = p.nodeText(child, content)
			break
		} else if childType == "member_expression" {
			targetName = p.extractMemberExpression(child, content)
			break
		}
	}

	if targetName != "" && currentFunction != "" {
		*references = append(*references, ReferenceInfo{
			SourceSymbolName: currentFunction,
			TargetSymbolName: targetName,
			FilePath:         filePath,
			Line:             int(node.StartPoint().Row) + 1,
			Kind:             "call",
		})
	}
}

func (p *TypeScriptParser) extractNewReference(node *sitter.Node, content []byte, filePath string, currentFunction string, references *[]ReferenceInfo) {
	var targetName string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		if child.Type() == "identifier" || child.Type() == "type_identifier" {
			targetName = p.nodeText(child, content)
			break
		}
	}

	if targetName != "" && currentFunction != "" {
		*references = append(*references, ReferenceInfo{
			SourceSymbolName: currentFunction,
			TargetSymbolName: targetName,
			FilePath:         filePath,
			Line:             int(node.StartPoint().Row) + 1,
			Kind:             "instantiation",
		})
	}
}

func (p *TypeScriptParser) extractImportReference(node *sitter.Node, content []byte, filePath string, references *[]ReferenceInfo) {
	var importedNames []string
	var source string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		childType := child.Type()

		if childType == "import_clause" {
			importedNames = p.extractImportClause(child, content)
		} else if childType == "string" {
			source = p.nodeText(child, content)
			source = strings.Trim(source, "\"'")
		}
	}

	for _, name := range importedNames {
		*references = append(*references, ReferenceInfo{
			SourceSymbolName: filePath,
			TargetSymbolName: name,
			FilePath:         source,
			Line:             int(node.StartPoint().Row) + 1,
			Kind:             "import",
		})
	}
}

func (p *TypeScriptParser) extractImportClause(node *sitter.Node, content []byte) []string {
	var names []string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		childType := child.Type()

		if childType == "identifier" {
			names = append(names, p.nodeText(child, content))
		} else if childType == "named_imports" {
			for j := 0; j < int(child.ChildCount()); j++ {
				grandchild := child.Child(j)
				if grandchild.Type() == "import_specifier" {
					for k := 0; k < int(grandchild.ChildCount()); k++ {
						ggchild := grandchild.Child(k)
						if ggchild.Type() == "identifier" {
							names = append(names, p.nodeText(ggchild, content))
							break
						}
					}
				}
			}
		}
	}

	return names
}

func (p *TypeScriptParser) extractMemberExpression(node *sitter.Node, content []byte) string {
	var parts []string

	for i := 0; i < int(node.ChildCount()); i++ {
		child := node.Child(i)
		childType := child.Type()

		if childType == "identifier" || childType == "property_identifier" {
			parts = append(parts, p.nodeText(child, content))
		} else if childType == "member_expression" {
			parts = append(parts, p.extractMemberExpression(child, content))
		}
	}

	return strings.Join(parts, ".")
}

func (p *TypeScriptParser) findEnclosingFunction(node *sitter.Node, content []byte) string {
	current := node.Parent()

	for current != nil {
		nodeType := current.Type()

		if nodeType == "function_declaration" || nodeType == "function" || nodeType == "method_definition" {
			for i := 0; i < int(current.ChildCount()); i++ {
				child := current.Child(i)
				if child.Type() == "identifier" || child.Type() == "property_identifier" {
					return p.nodeText(child, content)
				}
			}
		}

		if nodeType == "arrow_function" {
			parent := current.Parent()
			if parent != nil && parent.Type() == "variable_declarator" {
				for i := 0; i < int(parent.ChildCount()); i++ {
					child := parent.Child(i)
					if child.Type() == "identifier" {
						return p.nodeText(child, content)
					}
				}
			}
		}

		current = current.Parent()
	}

	return ""
}

func (p *TypeScriptParser) nodeText(node *sitter.Node, content []byte) string {
	if node == nil {
		return ""
	}
	start := node.StartByte()
	end := node.EndByte()
	if start >= uint32(len(content)) || end > uint32(len(content)) {
		return ""
	}
	return string(content[start:end])
}
