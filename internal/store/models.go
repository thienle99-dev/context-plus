package store

import (
	"database/sql"
)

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

type ScoredChunk struct {
	CodeChunk
	Score float32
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

type MemoryEntry struct {
	Key       string
	Value     string
	Category  string
	UpdatedAt int64
}

type DecisionRecord struct {
	ID           int64
	Title        string
	Status       string
	Date         int64
	Context      string
	Decision     string
	Consequences string
}

type MemorySession struct {
	ID          string `json:"id"`
	ProjectPath string `json:"project_path"`
	SessionName string `json:"session_name"`
	StartedAt   int64  `json:"started_at"`
	EndedAt     int64  `json:"ended_at,omitempty"`
}

type Observation struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id,omitempty"`
	Type       string    `json:"type"` // e.g., 'bugfix', 'decision', 'architecture', 'refactor'
	Tags       string    `json:"tags"` // JSON or comma-separated
	Title      string    `json:"title"`
	Narrative  string    `json:"narrative"`
	RawData    string    `json:"raw_data,omitempty"`
	Embedding  []float32 `json:"-"`
	TokenCount int       `json:"token_count"`
	CreatedAt  int64     `json:"created_at"`
}

type ScoredObservation struct {
	Observation
	Score float32 `json:"score"`
}
