package analysis

import "github.com/context-plus/server/internal/store"

type CallGraphNode struct {
	Symbol   store.Symbol
	Calls    []int64 // Symbol IDs that this symbol calls
	CalledBy []int64 // Symbol IDs that call this symbol
}

type ImportGraphNode struct {
	FilePath string
	Imports  []string // Files this file imports
}

type GraphBuilder struct {
	store *store.Store
}

func NewGraphBuilder(s *store.Store) *GraphBuilder {
	return &GraphBuilder{store: s}
}
