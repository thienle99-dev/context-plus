package tools

import (
	"context"
	"encoding/json"
	stdOs "os"

	"github.com/context-plus/server/internal/fs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) listFilesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "list_files",
		Description: "List files in project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleListFiles(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	files, err := p.Store.ListFiles()
	if err != nil {
		return nil, err
	}

	// Format as simple list for now
	out, _ := json.MarshalIndent(files, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) readFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_file",
		Description: "Read file content",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "path"},
		},
	}
}

func (h *Handler) HandleReadFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	absPath, err := fs.NormalizePath(p.RootPath, args.Path)
	if err != nil {
		return nil, err
	}

	content, err := stdOs.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(content),
			},
		},
	}, nil
}

func (h *Handler) readFileSymbolsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_file_symbols",
		Description: "Get symbols defined in a file",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "path"},
		},
	}
}

func (h *Handler) HandleReadFileSymbols(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	relPath, err := fs.RelPath(p.RootPath, args.Path)
	if err != nil {
		// try normalizing if absolute provided, assuming args.Path might be absolute or relative
		// Actually store expects relative path usually if indexed that way.
		// Let's try to normalize it.
		absPath, err2 := fs.NormalizePath(p.RootPath, args.Path)
		if err2 == nil {
			relPath, _ = fs.RelPath(p.RootPath, absPath)
		} else {
			// If normalization failed, maybe it's already relative?
			// But existing fs.RelPath tries to match root.
			return nil, err
		}
	}

	symbols, err := p.Store.GetSymbolsByFile(relPath)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(symbols, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}
