package indexer

import "time"

// Config holds configuration for the Indexer
type Config struct {
	// WorkerCount is the number of concurrent indexing workers
	WorkerCount int
	// QueueSize is the size of the job queue
	QueueSize int
	// BatchSize for embedding (optional optimization)
	BatchSize int
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		WorkerCount: 4,
		QueueSize:   1000,
		BatchSize:   10,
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
