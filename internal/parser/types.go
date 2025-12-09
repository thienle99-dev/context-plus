package parser

import "github.com/context-plus/server/internal/store"

type ParseResult struct {
	Symbols    []store.Symbol
	Calls      []Call
	References []ReferenceInfo
}

type Call struct {
	FromSymbol string
	ToSymbol   string
	Line       int
}

type ReferenceInfo struct {
	SourceSymbolName string
	TargetSymbolName string
	FilePath         string
	Line             int
	Kind             string
}

type LanguageParser interface {
	CanParse(filePath string) bool
	Parse(filePath string, content []byte) (*ParseResult, error)
}
