package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) searchTextTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_text",
		Description: "Search text chunks",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"query":      map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "query"},
		},
	}
}

func (h *Handler) HandleSearchText(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	chunks, err := p.Store.SearchChunks(args.Query, 50)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(chunks, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) searchSemanticTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_semantic",
		Description: "Search code semantically using embeddings",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"query":      map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "query"},
		},
	}
}

func (h *Handler) HandleSearchSemantic(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if h.Embedder == nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: "Semantic search is not enabled (no embedder configured).",
				},
			},
			IsError: true,
		}, nil
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	queryVec, err := h.Embedder.Embed(args.Query)
	if err != nil {
		return nil, fmt.Errorf("embedding failed: %v", err)
	}

	results, err := p.Store.SearchCodeEmbeddings(queryVec, 20)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}
