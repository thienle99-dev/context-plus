package tools

import (
	"context"
	"encoding/json"
	"fmt"
	stdOs "os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) initIndexTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "init_index",
		Description: "Initialize project index",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"root_path":      map[string]interface{}{"type": "string", "description": "Project root path (default: current directory)"},
				"project_id":     map[string]interface{}{"type": "string"},
				"use_central_db": map[string]interface{}{"type": "boolean", "description": "Store database in central directory instead of project root"},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleInitIndex(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		RootPath     string `json:"root_path"`
		ProjectID    string `json:"project_id"`
		UseCentralDB bool   `json:"use_central_db"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.RootPath == "" {
		wd, err := stdOs.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get current directory: %v", err)
		}
		args.RootPath = wd
	}

	p, err := h.Manager.InitProject(args.RootPath, args.ProjectID, args.UseCentralDB)
	if err != nil {
		return nil, fmt.Errorf("init failed: %v", err)
	}

	count, dur, err := p.Indexer.InitIndex(ctx, false)
	if err != nil {
		return nil, fmt.Errorf("indexing failed: %v", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Initialized project %s. Indexed %d files in %d ms (CentralDB: %v)", p.ID, count, dur, args.UseCentralDB),
			},
		},
	}, nil
}
