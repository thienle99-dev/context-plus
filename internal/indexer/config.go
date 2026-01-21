package indexer

import "time"

// Default configuration values
const (
	DefaultWorkerCount = 4
	DefaultQueueSize   = 1000
	DefaultBatchSize   = 10
	DefaultChunkSize   = 50 // Lines per chunk
	DefaultChunkOverlap = 5 // Overlap between chunks
)

// Config holds configuration for the Indexer
type Config struct {
	// WorkerCount is the number of concurrent indexing workers
	WorkerCount int
	// QueueSize is the size of the job queue
	QueueSize int
	// BatchSize for embedding (optional optimization)
	BatchSize int
	// ChunkSize is the number of lines per code chunk
	ChunkSize int
	// ChunkOverlap is the number of overlapping lines between chunks
	ChunkOverlap int
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		WorkerCount:  DefaultWorkerCount,
		QueueSize:    DefaultQueueSize,
		BatchSize:    DefaultBatchSize,
		ChunkSize:    DefaultChunkSize,
		ChunkOverlap: DefaultChunkOverlap,
	}
}

// Metrics holds runtime metrics for the Indexer
type Metrics struct {
	QueueDepth     int
	ProcessingRate float64 // Files per second (approx)
	TotalIndexed   int64
	LastIndexed    time.Time
	Errors         int64
}
