package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) getDiagnosticsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_diagnostics",
		Description: "Get diagnostics (errors, warnings) from LSP",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "file_path"},
		},
	}
}

func (h *Handler) HandleGetDiagnostics(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	// Detect language
	ext := filepath.Ext(args.FilePath)
	var lang string
	switch ext {
	case ".go":
		lang = "go"
	case ".ts":
		lang = "typescript"
	case ".js":
		lang = "javascript"
	case ".py":
		lang = "python"
	default:
		return nil, fmt.Errorf("unsupported file extension: %s", ext)
	}

	client, err := p.LSP.GetClient(lang)
	if err != nil {
		return nil, fmt.Errorf("failed to get LSP client: %w", err)
	}

	// Ensure file is open/known?
	// For now, just check diagnostics map.
	// Construct URI
	uri := "file://" + args.FilePath
	// Windows fix
	if strings.Contains(args.FilePath, ":\\") || strings.Contains(args.FilePath, ":/") {
		uri = "file:///" + filepath.ToSlash(args.FilePath)
	}

	// Wait briefly if just started?
	// Real implementation should handle didOpen

	// Access diagnostics
	diags := client.GetDiagnostics(uri)

	// If empty, maybe wait a bit?
	if len(diags) == 0 {
		// Attempt to Open file to trigger diagnostics
		// client.Notify("textDocument/didOpen", ...)
		// This is complex for a simple handler.
		// Return "No diagnostics found (yet)"
	}

	out, _ := json.MarshalIndent(diags, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}
