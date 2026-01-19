package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// CachedResult represents a cached query result
type CachedResult struct {
	Result    string    `json:"result"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// Global cache
var (
	cacheMu sync.RWMutex
	cache   = make(map[string]*CachedResult)
)

func (h *Handler) cacheQueryResultTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "cache_query_result",
		Description: "Cache the result of a query to speed up repeated requests",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "The query or operation identifier",
				},
				"result": map[string]interface{}{
					"type":        "string",
					"description": "The result to cache",
				},
				"ttl_seconds": map[string]interface{}{
					"type":        "integer",
					"description": "Time-to-live in seconds (default: 300)",
					"default":     300,
				},
			},
			"required": []string{"query", "result"},
		},
	}
}

func (h *Handler) HandleCacheQueryResult(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Query      string `json:"query"`
		Result     string `json:"result"`
		TTLSeconds int    `json:"ttl_seconds"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	if args.TTLSeconds == 0 {
		args.TTLSeconds = 300 // 5 minutes default
	}

	queryHash := hashQuery(args.Query)

	cacheMu.Lock()
	cache[queryHash] = &CachedResult{
		Result:    args.Result,
		ExpiresAt: time.Now().Add(time.Duration(args.TTLSeconds) * time.Second),
		CreatedAt: time.Now(),
	}
	cacheMu.Unlock()

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Result cached successfully (hash: %s, expires in %d seconds)", queryHash[:8], args.TTLSeconds),
			},
		},
	}, nil
}

func (h *Handler) getCachedResultTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_cached_result",
		Description: "Retrieve a previously cached query result if still valid",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "The query to look up in cache",
				},
			},
			"required": []string{"query"},
		},
	}
}

func (h *Handler) HandleGetCachedResult(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Query string `json:"query"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	queryHash := hashQuery(args.Query)

	cacheMu.RLock()
	cached, ok := cache[queryHash]
	cacheMu.RUnlock()

	if !ok {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: `{"cached": false, "reason": "not found"}`},
			},
		}, nil
	}

	// Check if expired
	if time.Now().After(cached.ExpiresAt) {
		cacheMu.Lock()
		delete(cache, queryHash)
		cacheMu.Unlock()

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: `{"cached": false, "reason": "expired"}`},
			},
		}, nil
	}

	// Return cached result
	response := map[string]interface{}{
		"cached":      true,
		"result":      cached.Result,
		"created_at":  cached.CreatedAt.Format(time.RFC3339),
		"expires_at":  cached.ExpiresAt.Format(time.RFC3339),
		"age_seconds": int(time.Since(cached.CreatedAt).Seconds()),
	}

	out, _ := json.MarshalIndent(response, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func hashQuery(query string) string {
	h := sha256.New()
	h.Write([]byte(query))
	return hex.EncodeToString(h.Sum(nil))
}

// CleanupExpiredCache removes expired entries from cache
func CleanupExpiredCache() {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	now := time.Now()
	for hash, cached := range cache {
		if now.After(cached.ExpiresAt) {
			delete(cache, hash)
		}
	}
}
