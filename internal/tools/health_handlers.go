package tools

import (
	"context"
	"encoding/json"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) getProjectHealthTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_project_health",
		Description: "Get the health status of the project, including indexing status and basic metrics.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleGetProjectHealth(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	// 1. Check Store Health (Basic)
	files, err := p.Store.ListFiles(ctx)
	filesCount := 0
	if err == nil {
		filesCount = len(files)
	}

	// 2. Metrics Summary
	loc := 0
	for _, f := range files {
		loc += f.LOC
	}

	// 3. Last Updated (Find max mod_time)
	var lastUpdated int64
	for _, f := range files {
		if f.ModTime > lastUpdated {
			lastUpdated = f.ModTime
		}
	}

	health := map[string]interface{}{
		"status":          "healthy",
		"file_count":      filesCount,
		"total_loc":       loc,
		"last_updated":    time.Unix(lastUpdated, 0).Format(time.RFC3339),
		"indexer_running": false, // Placeholder until we expose Indexer state
	}

	if filesCount == 0 {
		health["status"] = "empty"
		health["recommendation"] = "Run init_index to index the codebase."
	}

	out, _ := json.MarshalIndent(health, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}
