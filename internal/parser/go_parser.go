package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"

	"github.com/context-plus/server/internal/store"
)

type GoParser struct{}

func NewGoParser() *GoParser {
	return &GoParser{}
}

func (p *GoParser) CanParse(path string) bool {
	return filepath.Ext(path) == ".go"
}

func (p *GoParser) Parse(path string, content []byte) (*ParseResult, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, content, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var symbols []store.Symbol

	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return true
		}

		switch x := n.(type) {
		case *ast.FuncDecl:
			kind := "function"
			name := x.Name.Name
			if x.Recv != nil {
				kind = "method"
			}

			doc := x.Doc.Text()
			start := fset.Position(x.Pos())
			end := fset.Position(x.End())

			sig := name + "(...)"

			symbols = append(symbols, store.Symbol{
				FilePath:  path,
				Name:      name,
				Kind:      kind,
				StartLine: start.Line,
				EndLine:   end.Line,
				Doc:       strings.TrimSpace(doc),
				Signature: sig,
			})

		case *ast.GenDecl:
			for _, spec := range x.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					kind := "type"
					if _, ok := s.Type.(*ast.StructType); ok {
						kind = "struct"
					} else if _, ok := s.Type.(*ast.InterfaceType); ok {
						kind = "interface"
					}

					start := fset.Position(s.Pos())
					end := fset.Position(s.End())
					doc := x.Doc.Text()
					if s.Doc != nil {
						doc = s.Doc.Text()
					}

					symbols = append(symbols, store.Symbol{
						FilePath:  path,
						Name:      s.Name.Name,
						Kind:      kind,
						StartLine: start.Line,
						EndLine:   end.Line,
						Doc:       strings.TrimSpace(doc),
						Signature: "type " + s.Name.Name,
					})

				case *ast.ValueSpec:
					kind := "variable"
					if x.Tok == token.CONST {
						kind = "constant"
					}
					for _, name := range s.Names {
						start := fset.Position(name.Pos())
						end := fset.Position(name.End())
						doc := x.Doc.Text()
						if s.Doc != nil {
							doc = s.Doc.Text()
						}

						symbols = append(symbols, store.Symbol{
							FilePath:  path,
							Name:      name.Name,
							Kind:      kind,
							StartLine: start.Line,
							EndLine:   end.Line,
							Doc:       strings.TrimSpace(doc),
							Signature: kind + " " + name.Name,
						})
					}
				}
			}
		}
		return true
	})

	references := p.extractReferences(f, fset, path)

	return &ParseResult{
		Symbols:    symbols,
		References: references,
	}, nil
}

func (p *GoParser) extractReferences(f *ast.File, fset *token.FileSet, filePath string) []ReferenceInfo {
	var references []ReferenceInfo
	var currentFunction string

	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			return true
		}

		switch x := n.(type) {
		case *ast.FuncDecl:
			currentFunction = x.Name.Name

		case *ast.CallExpr:
			line := fset.Position(x.Pos()).Line
			var targetName string

			switch fun := x.Fun.(type) {
			case *ast.Ident:
				targetName = fun.Name
			case *ast.SelectorExpr:
				if ident, ok := fun.X.(*ast.Ident); ok {
					targetName = ident.Name + "." + fun.Sel.Name
				} else {
					targetName = fun.Sel.Name
				}
			}

			if targetName != "" && currentFunction != "" {
				references = append(references, ReferenceInfo{
					SourceSymbolName: currentFunction,
					TargetSymbolName: targetName,
					FilePath:         filePath,
					Line:             line,
					Kind:             "call",
				})
			}

		case *ast.CompositeLit:
			if ident, ok := x.Type.(*ast.Ident); ok {
				line := fset.Position(x.Pos()).Line
				if currentFunction != "" {
					references = append(references, ReferenceInfo{
						SourceSymbolName: currentFunction,
						TargetSymbolName: ident.Name,
						FilePath:         filePath,
						Line:             line,
						Kind:             "type_usage",
					})
				}
			}

		case *ast.SelectorExpr:
			if ident, ok := x.X.(*ast.Ident); ok {
				line := fset.Position(x.Pos()).Line
				if currentFunction != "" {
					references = append(references, ReferenceInfo{
						SourceSymbolName: currentFunction,
						TargetSymbolName: ident.Name + "." + x.Sel.Name,
						FilePath:         filePath,
						Line:             line,
						Kind:             "field_access",
					})
				}
			}
		}

		return true
	})

	return references
}
