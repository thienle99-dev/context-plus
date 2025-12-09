package analysis

import (
	"fmt"

	"github.com/context-plus/server/internal/store"
)

type SymbolReferencesResult struct {
	Symbol     store.Symbol
	References []ReferenceLocation
	TotalCount int
}

type ReferenceLocation struct {
	FilePath string
	Line     int
	Kind     string
	Context  string
}

type TypeHierarchyResult struct {
	Type            store.Symbol
	Implementations []store.Symbol
	Interfaces      []store.Symbol
}

func (g *GraphBuilder) GetSymbolReferences(symbolName, filePath string) (*SymbolReferencesResult, error) {
	var targetSymbol *store.Symbol
	var err error

	if filePath != "" {
		targetSymbol, err = g.store.GetSymbolByNameAndFile(symbolName, filePath)
		if err != nil {
			symbols, err := g.store.FindSymbolByName(symbolName)
			if err != nil || len(symbols) == 0 {
				return nil, fmt.Errorf("symbol %s not found", symbolName)
			}
			targetSymbol = &symbols[0]
		}
	} else {
		symbols, err := g.store.FindSymbolByName(symbolName)
		if err != nil || len(symbols) == 0 {
			return nil, fmt.Errorf("symbol %s not found", symbolName)
		}
		targetSymbol = &symbols[0]
	}

	refs, err := g.store.GetReferencesTo(targetSymbol.ID)
	if err != nil {
		return nil, err
	}

	var locations []ReferenceLocation
	for _, ref := range refs {
		locations = append(locations, ReferenceLocation{
			FilePath: ref.FilePath,
			Line:     ref.Line,
			Kind:     ref.Kind,
			Context:  "",
		})
	}

	return &SymbolReferencesResult{
		Symbol:     *targetSymbol,
		References: locations,
		TotalCount: len(locations),
	}, nil
}

func (g *GraphBuilder) GetSymbolDefinition(symbolName, contextFilePath string) (*store.Symbol, error) {
	if contextFilePath != "" {
		sym, err := g.store.GetSymbolByNameAndFile(symbolName, contextFilePath)
		if err == nil {
			return sym, nil
		}
	}

	symbols, err := g.store.FindSymbolByName(symbolName)
	if err != nil {
		return nil, err
	}

	if len(symbols) == 0 {
		return nil, fmt.Errorf("symbol %s not found", symbolName)
	}

	return &symbols[0], nil
}

func (g *GraphBuilder) GetTypeHierarchy(typeName string) (*TypeHierarchyResult, error) {
	symbols, err := g.store.FindSymbolByName(typeName)
	if err != nil || len(symbols) == 0 {
		return nil, fmt.Errorf("type %s not found", typeName)
	}

	targetType := symbols[0]

	result := &TypeHierarchyResult{
		Type:            targetType,
		Implementations: []store.Symbol{},
		Interfaces:      []store.Symbol{},
	}

	if targetType.Kind == "interface" {
		impls, err := g.store.GetInterfaceImplementations(typeName)
		if err == nil {
			result.Implementations = impls
		}
	}

	return result, nil
}

func (g *GraphBuilder) FindImplementations(interfaceName string) ([]store.Symbol, error) {
	symbols, err := g.store.FindSymbolByNameAndKind(interfaceName, "interface")
	if err != nil || len(symbols) == 0 {
		return nil, fmt.Errorf("interface %s not found", interfaceName)
	}

	return g.store.GetInterfaceImplementations(interfaceName)
}
