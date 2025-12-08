package parser

import "github.com/context-plus/server/internal/store"

type ParseResult struct {
	Symbols []store.Symbol
	// In the future, we can add References or specific Calls here
}

type LanguageParser interface {
	CanParse(filePath string) bool
	Parse(filePath string, content []byte) (*ParseResult, error)
}
