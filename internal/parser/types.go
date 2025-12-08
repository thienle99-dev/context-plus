package parser

import "github.com/context-plus/server/internal/store"

type ParseResult struct {
	Symbols []store.Symbol
	Calls   []Call
}

type Call struct {
	FromSymbol string // Name of the calling function
	ToSymbol   string // Name of the called function
	Line       int    // Line number where the call occurs
}

type LanguageParser interface {
	CanParse(filePath string) bool
	Parse(filePath string, content []byte) (*ParseResult, error)
}
