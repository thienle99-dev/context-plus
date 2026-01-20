package analysis

import (
	"context"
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

func (g *GraphBuilder) GetSymbolReferences(ctx context.Context, symbolName, filePath string) (*SymbolReferencesResult, error) {
	var targetSymbol *store.Symbol
	var err error

	if filePath != "" {
		targetSymbol, err = g.store.GetSymbolByNameAndFile(ctx, symbolName, filePath)
		if err != nil {
			symbols, err := g.store.FindSymbolByName(ctx, symbolName)
			if err != nil || len(symbols) == 0 {
				return nil, fmt.Errorf("symbol %s not found", symbolName)
			}
			targetSymbol = &symbols[0]
		}
	} else {
		symbols, err := g.store.FindSymbolByName(ctx, symbolName)
		if err != nil || len(symbols) == 0 {
			return nil, fmt.Errorf("symbol %s not found", symbolName)
		}
		targetSymbol = &symbols[0]
	}

	refs, err := g.store.GetReferencesTo(ctx, targetSymbol.ID)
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

func (g *GraphBuilder) GetSymbolDefinition(ctx context.Context, symbolName, contextFilePath string) (*store.Symbol, error) {
	if contextFilePath != "" {
		sym, err := g.store.GetSymbolByNameAndFile(ctx, symbolName, contextFilePath)
		if err == nil {
			return sym, nil
		}
	}

	symbols, err := g.store.FindSymbolByName(ctx, symbolName)
	if err != nil {
		return nil, err
	}

	if len(symbols) == 0 {
		return nil, fmt.Errorf("symbol %s not found", symbolName)
	}

	return &symbols[0], nil
}

func (g *GraphBuilder) GetTypeHierarchy(ctx context.Context, typeName string) (*TypeHierarchyResult, error) {
	symbols, err := g.store.FindSymbolByName(ctx, typeName)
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
		impls, err := g.store.GetInterfaceImplementations(ctx, typeName)
		if err == nil {
			result.Implementations = impls
		}
	}

	return result, nil
}

func (g *GraphBuilder) FindImplementations(ctx context.Context, interfaceName string) ([]store.Symbol, error) {
	symbols, err := g.store.FindSymbolByNameAndKind(ctx, interfaceName, "interface")
	if err != nil || len(symbols) == 0 {
		return nil, fmt.Errorf("interface %s not found", interfaceName)
	}

	return g.store.GetInterfaceImplementations(ctx, interfaceName)
}
