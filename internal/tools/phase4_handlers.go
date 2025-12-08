package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/context-plus/server/internal/history"
	"github.com/context-plus/server/internal/metrics"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// History Tools

func (h *Handler) getFileHistoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_file_history",
		Description: "Get change history for a specific file",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
				"limit":      map[string]interface{}{"type": "integer", "default": 10},
			},
			"required": []string{"project_id", "file_path"},
		},
	}
}

func (h *Handler) HandleGetFileHistory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
		Limit     int    `json:"limit"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Limit == 0 {
		args.Limit = 10
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	tracker := history.NewHistoryTracker(p.Store)
	entries, err := tracker.GetFileHistory(args.FilePath, args.Limit)
	if err != nil {
		return nil, err
	}

	// Format timestamps
	type FormattedEntry struct {
		FilePath  string `json:"file_path"`
		Timestamp string `json:"timestamp"`
		Action    string `json:"action"`
		Author    string `json:"author"`
		Diff      string `json:"diff"`
	}

	formatted := make([]FormattedEntry, len(entries))
	for i, e := range entries {
		formatted[i] = FormattedEntry{
			FilePath:  e.FilePath,
			Timestamp: time.Unix(e.Timestamp, 0).Format(time.RFC3339),
			Action:    e.Action,
			Author:    e.Author,
			Diff:      e.Diff,
		}
	}

	out, _ := json.MarshalIndent(formatted, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getChangeLogTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_change_log",
		Description: "Get recent changes across the project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"limit":      map[string]interface{}{"type": "integer", "default": 20},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleGetChangeLog(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Limit     int    `json:"limit"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Limit == 0 {
		args.Limit = 20
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	tracker := history.NewHistoryTracker(p.Store)
	entries, err := tracker.GetChangeLog(args.Limit)
	if err != nil {
		return nil, err
	}

	// Format timestamps
	type FormattedEntry struct {
		FilePath  string `json:"file_path"`
		Timestamp string `json:"timestamp"`
		Action    string `json:"action"`
		Author    string `json:"author"`
	}

	formatted := make([]FormattedEntry, len(entries))
	for i, e := range entries {
		formatted[i] = FormattedEntry{
			FilePath:  e.FilePath,
			Timestamp: time.Unix(e.Timestamp, 0).Format(time.RFC3339),
			Action:    e.Action,
			Author:    e.Author,
		}
	}

	out, _ := json.MarshalIndent(formatted, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

// Metrics Tools

func (h *Handler) getCodeMetricsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_code_metrics",
		Description: "Get code metrics for a file or project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleGetCodeMetrics(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	calc := metrics.NewMetricsCalculator(p.Store)

	var result interface{}

	if args.FilePath != "" {
		// File-specific metrics
		content, err := os.ReadFile(args.FilePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read file: %v", err)
		}

		fileMetrics, err := calc.CalculateFileMetrics(args.FilePath, content)
		if err != nil {
			return nil, err
		}

		funcMetrics, err := calc.CalculateFunctionMetrics(args.FilePath, content)
		if err != nil {
			return nil, err
		}

		result = map[string]interface{}{
			"file":      fileMetrics,
			"functions": funcMetrics,
		}
	} else {
		// Project-wide metrics
		projectMetrics, err := calc.GetProjectMetrics()
		if err != nil {
			return nil, err
		}
		result = projectMetrics
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}
