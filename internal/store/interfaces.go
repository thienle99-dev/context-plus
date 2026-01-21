package store

import (
	"context"
)

// FileStore handles file metadata and content chunks
type FileStore interface {
	UpsertFile(ctx context.Context, meta FileMeta) error
	GetFile(ctx context.Context, path string) (FileMeta, bool, error)
	ListFiles(ctx context.Context) ([]FileMeta, error)
	DeleteFile(ctx context.Context, path string) error
	ReplaceChunks(ctx context.Context, path string, chunks []CodeChunk) error
	SearchChunks(ctx context.Context, query string, limit int) ([]CodeChunk, error)
	GetChunksByFile(ctx context.Context, filePath string) ([]CodeChunk, error)
}

// SymbolStore handles code symbols and their relationships
type SymbolStore interface {
	InsertSymbol(ctx context.Context, sym Symbol) (int64, error)
	GetSymbolsByFile(ctx context.Context, path string) ([]Symbol, error)
	DeleteSymbols(ctx context.Context, filePath string) error
	GetSymbolByID(ctx context.Context, id int64) (*Symbol, error)
	FindSymbolByName(ctx context.Context, name string) ([]Symbol, error)
	FindSymbolByNameAndKind(ctx context.Context, name, kind string) ([]Symbol, error)
	GetSymbolByNameAndFile(ctx context.Context, name, filePath string) (*Symbol, error)
	GetInterfaceImplementations(ctx context.Context, interfaceName string) ([]Symbol, error)
}

// ReferenceStore handles symbol references
type ReferenceStore interface {
	InsertReference(ctx context.Context, ref Reference) error
	GetReferencesTo(ctx context.Context, symbolID int64) ([]Reference, error)
	GetReferencesFrom(ctx context.Context, symbolID int64) ([]Reference, error)
	GetAllReferencesToSymbol(ctx context.Context, symbolName string) ([]ReferenceWithContext, error)
}

// HistoryStore handles file history/versioning
type HistoryStore interface {
	InsertHistory(ctx context.Context, entry HistoryEntry) (int64, error)
	GetFileHistory(ctx context.Context, filePath string, limit int) ([]HistoryEntry, error)
	GetRecentHistory(ctx context.Context, limit int) ([]HistoryEntry, error)
}

// CoverageStore handles test coverage data
type CoverageStore interface {
	UpsertCoverage(ctx context.Context, cvg FileCoverage) error
	GetCoverage(ctx context.Context, filePath string) (*FileCoverage, error)
	ListLowCoverageFiles(ctx context.Context, threshold float64) ([]FileCoverage, error)
}

// MemoryStore handles advanced memory features
type MemoryStore interface {
	StoreObservation(ctx context.Context, obs Observation) error
	GetRecentObservations(ctx context.Context, limit int) ([]Observation, error)
	SearchObservations(ctx context.Context, query string, limit int) ([]Observation, error)
	SearchSemanticObservations(ctx context.Context, queryVec []float32, limit int) ([]Observation, error)
}

// CoreStore combines all sub-interfaces
type CoreStore interface {
	FileStore
	SymbolStore
	ReferenceStore
	HistoryStore
	CoverageStore
	MemoryStore

	Close() error
	SearchCodeEmbeddings(ctx context.Context, queryVec []float32, limit int) ([]ScoredChunk, error)
}
