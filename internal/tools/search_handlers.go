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
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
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

		results, err = p.Store.SearchCodeEmbeddings(queryVec, args.Limit)
		if err != nil {
			return nil, err
		}
	} else {
		results, err = p.Store.SearchChunks(args.Query, args.Limit)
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
