package tools

import (
	"context"
	"fmt"

	"github.com/context-plus/server/internal/embeddings"
)

// FallbackMode represents the operational mode when dependencies are unavailable
type FallbackMode struct {
	EmbedderAvailable bool
	LSPAvailable      bool
	GitAvailable      bool
}

// CheckDependencies checks which dependencies are available
func (h *Handler) CheckDependencies(ctx context.Context, projectID string) (*FallbackMode, error) {
	mode := &FallbackMode{
		EmbedderAvailable: true,
		LSPAvailable:      true,
		GitAvailable:      true,
	}

	// Check embedder
	if h.Embedder == nil {
		mode.EmbedderAvailable = false
	} else {
		// Try a test embedding
		_, err := h.Embedder.Embed("test")
		if err != nil {
			mode.EmbedderAvailable = false
		}
	}

	// Check LSP (if project exists)
	if projectID != "" {
		_, err := h.getProject(projectID)
		if err == nil {
			// LSP availability would be checked here
			// For now, assume available if project exists
			mode.LSPAvailable = true
		} else {
			mode.LSPAvailable = false
		}
	}

	// Check Git (if project exists)
	if projectID != "" {
		_, err := h.getProject(projectID)
		if err == nil {
			// Git availability - assume available if project exists
			mode.GitAvailable = true
		} else {
			mode.GitAvailable = false
		}
	}

	return mode, nil
}

// WithFallback wraps a function with fallback handling
func (h *Handler) WithFallback(ctx context.Context, projectID string, operation string, fn func() error) error {
	mode, err := h.CheckDependencies(ctx, projectID)
	if err != nil {
		return err
	}

	err = fn()
	if err != nil {
		// Check if error is due to missing dependency
		if !mode.EmbedderAvailable && isEmbedderError(err) {
			return ErrDependencyFailed("Embedder", fmt.Errorf("embeddings not available - running in reduced mode"))
		}
		if !mode.LSPAvailable && isLSPError(err) {
			return ErrDependencyFailed("LSP", fmt.Errorf("LSP not available - using fallback analysis"))
		}
		if !mode.GitAvailable && isGitError(err) {
			return ErrDependencyFailed("Git", fmt.Errorf("Git not available - history features disabled"))
		}
		return err
	}

	return nil
}

// Helper functions to detect dependency-specific errors
func isEmbedderError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "embed") || contains(errStr, "openai") || contains(errStr, "vector")
}

func isLSPError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "lsp") || contains(errStr, "gopls") || contains(errStr, "tsserver")
}

func isGitError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return contains(errStr, "git") || contains(errStr, "repository")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr))
}

// GetReducedModeCapabilities returns what's available in reduced mode
func (h *Handler) GetReducedModeCapabilities(mode *FallbackMode) map[string]bool {
	capabilities := map[string]bool{
		"file_operations":      true, // Always available
		"text_search":          true, // Always available
		"code_analysis":        true, // Always available (basic)
		"semantic_search":      mode.EmbedderAvailable,
		"context_optimization": mode.EmbedderAvailable,
		"lsp_features":         mode.LSPAvailable,
		"diagnostics":          mode.LSPAvailable,
		"completions":          mode.LSPAvailable,
		"git_history":          mode.GitAvailable,
		"git_blame":            mode.GitAvailable,
		"checkpoint_memory":    mode.GitAvailable && mode.EmbedderAvailable,
	}
	return capabilities
}

// NoOpEmbedder is a fallback embedder that returns empty vectors
type NoOpEmbedder struct{}

func (e *NoOpEmbedder) Embed(text string) ([]float32, error) {
	return nil, fmt.Errorf("embedder not configured")
}

func (e *NoOpEmbedder) EmbedBatch(texts []string) ([][]float32, error) {
	return nil, fmt.Errorf("embedder not configured")
}

// Ensure NoOpEmbedder implements Embedder interface
var _ embeddings.Embedder = (*NoOpEmbedder)(nil)
