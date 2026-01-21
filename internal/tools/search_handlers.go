package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) searchCodeTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_code",
		Description: "Search code using text matches or semantic embeddings",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"query":      map[string]interface{}{"type": "string", "description": "Search query"},
				"mode": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"keyword", "semantic"},
					"description": "Search mode (default: keyword)",
					"default":     "keyword",
				},
				"limit": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum number of results (default: 20)",
					"default":     20,
				},
			},
			"required": []string{"query"},
		},
	}
}

func (h *Handler) HandleSearchCode(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
		Mode      string `json:"mode"`
		Limit     int    `json:"limit"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	if args.Mode == "" {
		args.Mode = "keyword"
	}
	if args.Limit == 0 {
		args.Limit = 20
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	var results interface{}

	if args.Mode == "semantic" {
		if h.Embedder == nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: "Semantic search is not enabled (no embedder configured)."},
				},
				IsError: true,
			}, nil
		}

		queryVec, err := h.Embedder.Embed(args.Query)
		if err != nil {
			return nil, fmt.Errorf("embedding failed: %v", err)
		}

		results, err = p.Store.SearchCodeEmbeddings(ctx, queryVec, args.Limit)
		if err != nil {
			return nil, err
		}
	} else {
		results, err = p.Store.SearchChunks(ctx, args.Query, args.Limit)
		if err != nil {
			return nil, err
		}
	}

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) parallelSearchTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "parallel_search",
		Description: "DEPRECATED: Use batch_execute_tools instead. Perform multiple searches in parallel.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"queries": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "List of search queries",
				},
				"modes": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "string",
						"enum": []string{"keyword", "semantic"},
					},
					"description": "Modes corresponding to queries (or single mode for all)",
				},
				"limit": map[string]interface{}{"type": "integer", "default": 20},
			},
			"required": []string{"queries"},
		},
	}
}

// Maximum concurrent search queries
const maxConcurrentSearches = 6

func (h *Handler) HandleParallelSearch(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string   `json:"project_id"`
		Queries   []string `json:"queries"`
		Modes     []string `json:"modes"`
		Limit     int      `json:"limit"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	if len(args.Queries) == 0 {
		return nil, fmt.Errorf("queries cannot be empty")
	}

	if args.Limit <= 0 {
		args.Limit = 20
	}

	type searchResult struct {
		Index int         `json:"-"`
		Query string      `json:"query"`
		Mode  string      `json:"mode"`
		Data  interface{} `json:"data"`
		Error string      `json:"error,omitempty"`
	}

	results := make([]searchResult, len(args.Queries))
	resultsChan := make(chan searchResult, len(args.Queries))

	// Semaphore to limit concurrent searches
	sem := make(chan struct{}, maxConcurrentSearches)

	for i, q := range args.Queries {
		mode := "keyword"
		if len(args.Modes) > i {
			mode = args.Modes[i]
		} else if len(args.Modes) == 1 {
			mode = args.Modes[0]
		}

		go func(idx int, query, mode string) {
			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Check context cancellation
			select {
			case <-ctx.Done():
				resultsChan <- searchResult{
					Index: idx,
					Query: query,
					Mode:  mode,
					Error: ctx.Err().Error(),
				}
				return
			default:
			}

			var res interface{}
			var err error

			if mode == "semantic" {
				if h.Embedder == nil {
					err = fmt.Errorf("semantic search not enabled")
				} else {
					qVec, e := h.Embedder.Embed(query)
					if e != nil {
						err = e
					} else {
						res, err = p.Store.SearchCodeEmbeddings(ctx, qVec, args.Limit)
					}
				}
			} else {
				res, err = p.Store.SearchChunks(ctx, query, args.Limit)
			}

			errMsg := ""
			if err != nil {
				errMsg = err.Error()
			}

			resultsChan <- searchResult{
				Index: idx,
				Query: query,
				Mode:  mode,
				Data:  res,
				Error: errMsg,
			}
		}(i, q, mode)
	}

	// Collect results maintaining order
	for i := 0; i < len(args.Queries); i++ {
		r := <-resultsChan
		results[r.Index] = r
	}

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}
