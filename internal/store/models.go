package store

import "database/sql"

type FileMeta struct {
	Path            string
	Hash            string
	Size            int64
	ModTime         int64
	Language        string
	LOC             int
	Complexity      int
	LastSummaryHash string
}

type CodeChunk struct {
	FilePath  string
	StartLine int
	EndLine   int
	Text      string
	Vector    []float32 `json:"-"` // Embedding vector
}

type Symbol struct {
	ID        int64
	FilePath  string
	Name      string
	Kind      string
	StartLine int
	EndLine   int
	Signature string
	Doc       string
}

type Reference struct {
	ID             int64
	SourceSymbolID int64
	TargetSymbolID int64
	FilePath       string
	Line           int
	Kind           string
}

// NullString helper if needed elsewhere, but kept minimal.
// We can use sql.NullString directly in implementation.
func NewNullString(s string) sql.NullString {
	if len(s) == 0 {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

type HistoryEntry struct {
	ID        int64
	FilePath  string
	Timestamp int64
	Diff      string
	Author    string
	Action    string
}

type ReferenceWithContext struct {
	Reference
	SourceSymbol Symbol
	TargetSymbol Symbol
}

type FileCoverage struct {
	FilePath        string
	Percent         float64
	UncoveredRanges string // e.g. "10-20,35-40"
	UpdatedAt       int64
}
