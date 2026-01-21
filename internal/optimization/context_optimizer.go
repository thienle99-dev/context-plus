package optimization

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/context-plus/server/internal/store"
)

type ContextOptimizer struct {
	store      *store.Store
	summarizer *Summarizer
	scorer     *RelevanceScorer
	compressor *Compressor
	tokenizer  *Tokenizer
	cache      *OptimizerCache
}

func NewContextOptimizer(s *store.Store) *ContextOptimizer {
	return &ContextOptimizer{
		store:      s,
		summarizer: NewSummarizer(s),
		scorer:     NewRelevanceScorer(s),
		compressor: NewCompressor("moderate"),
		tokenizer:  NewTokenizer("go"),
		cache:      NewOptimizerCache(2 * time.Minute), // Short TTL
	}
}

type OptimizedContext struct {
	Context           string           `json:"context"`
	OriginalTokens    int              `json:"original_tokens"`
	OptimizedTokens   int              `json:"optimized_tokens"`
	SavingsPercent    float64          `json:"savings_percent"`
	FilesIncluded     []string         `json:"files_included"`
	FilesExcluded     []string         `json:"files_excluded"`
	OptimizationLevel string           `json:"optimization_level"`
	Detail            []ContextDetails `json:"detail"`
}

type ContextDetails struct {
	FilePath   string  `json:"file_path"`
	Score      float64 `json:"score"`
	StartLine  int     `json:"start_line"`
	EndLine    int     `json:"end_line"`
	TokenCount int     `json:"token_count"`
}

func (co *ContextOptimizer) OptimizeForQuery(ctx context.Context, query string, filePaths []string, maxTokens int, level string) (*OptimizedContext, error) {
	// Use local compressor to avoid race condition on shared state
	compressor := co.compressor
	if level != "" {
		compressor = NewCompressor(level)
	}

	if len(filePaths) == 0 {
		files, err := co.store.ListFiles(ctx)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			filePaths = append(filePaths, f.Path)
		}
	}

	cacheKey := CacheKey(query, filePaths, maxTokens, level)
	if cached, ok := co.cache.Get(cacheKey); ok {
		return cached, nil
	}

	scores := co.scorer.ScoreFiles(ctx, query, filePaths)

	var contextParts []string
	totalTokens := 0
	var included []string
	var excluded []string
	var details []ContextDetails

	for _, score := range scores {
		if score.Score < 0.1 {
			excluded = append(excluded, score.FilePath)
			continue
		}

		content, err := co.getFileContent(ctx, score.FilePath)
		if err != nil {
			excluded = append(excluded, score.FilePath)
			continue
		}

		compressed := compressor.Compress(content)
		estimate := co.tokenizer.EstimateTokens(compressed.CompressedCode)

		if totalTokens+estimate.TokenCount > maxTokens {
			excluded = append(excluded, score.FilePath)
			continue
		}

		contextParts = append(contextParts, fmt.Sprintf("// File: %s (relevance: %.2f)\n%s\n",
			score.FilePath, score.Score, compressed.CompressedCode))
		totalTokens += estimate.TokenCount
		included = append(included, score.FilePath)

		details = append(details, ContextDetails{
			FilePath:   score.FilePath,
			Score:      score.Score,
			TokenCount: estimate.TokenCount,
		})
	}

	originalTokens := co.estimateOriginalTokens(ctx, included)
	savingsPercent := 0.0
	if originalTokens > 0 {
		savingsPercent = (float64(originalTokens-totalTokens) / float64(originalTokens)) * 100.0
	}

	result := &OptimizedContext{
		Context:           joinContext(contextParts),
		OriginalTokens:    originalTokens,
		OptimizedTokens:   totalTokens,
		SavingsPercent:    savingsPercent,
		FilesIncluded:     included,
		FilesExcluded:     excluded,
		OptimizationLevel: compressor.level,
		Detail:            details,
	}

	co.cache.Set(cacheKey, result)
	return result, nil
}

func (co *ContextOptimizer) GetRelevantContext(ctx context.Context, query string, maxTokens int) (*OptimizedContext, error) {
	topFiles, err := co.scorer.GetTopFiles(ctx, query, 50)
	if err != nil {
		return nil, err
	}

	return co.OptimizeForQuery(ctx, query, topFiles, maxTokens, "moderate")
}

func (co *ContextOptimizer) getFileContent(ctx context.Context, filePath string) (string, error) {
	chunks, err := co.store.SearchChunks(ctx, filePath, 1000)
	if err != nil {
		return "", err
	}

	var content string
	for _, chunk := range chunks {
		content += chunk.Text + "\n"
	}

	return content, nil
}

func (co *ContextOptimizer) estimateOriginalTokens(ctx context.Context, filePaths []string) int {
	total := 0
	for _, path := range filePaths {
		content, err := co.getFileContent(ctx, path)
		if err != nil {
			continue
		}
		estimate := co.tokenizer.EstimateTokens(content)
		total += estimate.TokenCount
	}
	return total
}

func joinContext(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, part := range parts {
		sb.WriteString(part)
		sb.WriteString("\n\n")
	}
	return sb.String()
}
