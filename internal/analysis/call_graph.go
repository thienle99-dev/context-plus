package analysis

import (
	"fmt"

	"github.com/context-plus/server/internal/store"
)

// GetCallGraph returns what functions a given symbol calls
func (g *GraphBuilder) GetCallGraph(symbolName, filePath string, depth int) (*CallGraphNode, error) {
	// Find the symbol
	symbols, err := g.store.GetSymbolsByFile(filePath)
	if err != nil {
		return nil, err
	}

	var targetSymbol *store.Symbol
	for _, sym := range symbols {
		if sym.Name == symbolName {
			targetSymbol = &sym
			break
		}
	}

	if targetSymbol == nil {
		return nil, fmt.Errorf("symbol %s not found in %s", symbolName, filePath)
	}

	node := &CallGraphNode{
		Symbol: *targetSymbol,
		Calls:  []int64{},
	}

	// Get references where this symbol is the source
	refs, err := g.store.GetReferencesFrom(targetSymbol.ID)
	if err != nil {
		return nil, err
	}

	for _, ref := range refs {
		if ref.Kind == "call" {
			node.Calls = append(node.Calls, ref.TargetSymbolID)
		}
	}

	return node, nil
}

// GetReverseCallGraph returns what functions call a given symbol
func (g *GraphBuilder) GetReverseCallGraph(symbolName, filePath string) (*CallGraphNode, error) {
	// Find the symbol
	symbols, err := g.store.GetSymbolsByFile(filePath)
	if err != nil {
		return nil, err
	}

	var targetSymbol *store.Symbol
	for _, sym := range symbols {
		if sym.Name == symbolName {
			targetSymbol = &sym
			break
		}
	}

	if targetSymbol == nil {
		return nil, fmt.Errorf("symbol %s not found in %s", symbolName, filePath)
	}

	node := &CallGraphNode{
		Symbol:   *targetSymbol,
		CalledBy: []int64{},
	}

	// Get references where this symbol is the target
	refs, err := g.store.GetReferencesTo(targetSymbol.ID)
	if err != nil {
		return nil, err
	}

	for _, ref := range refs {
		if ref.Kind == "call" {
			node.CalledBy = append(node.CalledBy, ref.SourceSymbolID)
		}
	}

	return node, nil
}

// GetSymbolByID retrieves a symbol by its ID
func (g *GraphBuilder) GetSymbolByID(id int64) (*store.Symbol, error) {
	return g.store.GetSymbolByID(id)
}
