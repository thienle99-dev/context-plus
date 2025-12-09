package embeddings

import "fmt"

type NoOpEmbedder struct{}

func (e *NoOpEmbedder) Embed(text string) ([]float32, error) {
	return nil, fmt.Errorf("embeddings not configured (no API key provided)")
}

func (e *NoOpEmbedder) EmbedBatch(texts []string) ([][]float32, error) {
	return nil, fmt.Errorf("embeddings not configured (no API key provided)")
}
