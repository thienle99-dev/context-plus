package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) initIndexTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "init_index",
		Description: "Initialize project index",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"root_path":    map[string]interface{}{"type": "string"},
				"project_id":   map[string]interface{}{"type": "string"},
				"use_local_db": map[string]interface{}{"type": "boolean", "description": "Store database in project root (.context-plus/index.db) instead of central directory"},
			},
			"required": []string{"root_path"},
		},
	}
}

func (h *Handler) HandleInitIndex(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		RootPath   string `json:"root_path"`
		ProjectID  string `json:"project_id"`
		UseLocalDB bool   `json:"use_local_db"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.InitProject(args.RootPath, args.ProjectID, args.UseLocalDB)
	if err != nil {
		return nil, fmt.Errorf("init failed: %v", err)
	}

	count, dur, err := p.Indexer.InitIndex(false)
	if err != nil {
		return nil, fmt.Errorf("indexing failed: %v", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Initialized project %s. Indexed %d files in %d ms (LocalDB: %v)", p.ID, count, dur, args.UseLocalDB),
			},
		},
	}, nil
}
