package embeddings

// Config holds configuration for the Embedder
type Config struct {
	Type        string // "openai" or "noop"
	APIKey      string
	Model       string
	BaseURL     string
	Timeout     int // seconds
	BatchSize   int
	Concurrency int
}

// DefaultConfig returns the default configuration
func DefaultConfig() Config {
	return Config{
		Type:        "noop",
		Model:       "text-embedding-3-small",
		BatchSize:   10,
		Concurrency: 5,
	}
}

// Factory to create embedder from config
func NewEmbedder(cfg Config) Embedder {
	switch cfg.Type {
	case "openai":
		e := NewOpenAIEmbedder(cfg.APIKey)
		if cfg.Model != "" {
			e.model = cfg.Model
		}
		if cfg.BaseURL != "" {
			e.baseURL = cfg.BaseURL
		}
		// Apply other config map if OpenAI struct supported it
		return e
	default:
		return &NoOpEmbedder{}
	}
}
