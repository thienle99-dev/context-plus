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
			"required": []string{"file_path"},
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

	p, err := h.getProject(args.ProjectID)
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

	// Construct URI
	uri := "file://" + args.FilePath
	// Windows fix
	if strings.Contains(args.FilePath, ":\\") || strings.Contains(args.FilePath, ":/") {
		uri = "file:///" + filepath.ToSlash(args.FilePath)
	}

	// Access diagnostics
	diags := client.GetDiagnostics(uri)

	out, _ := json.MarshalIndent(diags, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getHoverInfoTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_hover_info",
		Description: "Get hover information (types, docs) from LSP",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
				"line":       map[string]interface{}{"type": "integer"},
				"character":  map[string]interface{}{"type": "integer"},
			},
			"required": []string{"file_path", "line", "character"},
		},
	}
}

func (h *Handler) HandleGetHoverInfo(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
		Line      int    `json:"line"`
		Character int    `json:"character"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	lang, err := getCodeLanguage(args.FilePath)
	if err != nil {
		return nil, err
	}

	client, err := p.LSP.GetClient(lang)
	if err != nil {
		return nil, err
	}

	res, err := client.Hover(ctx, fileToURI(args.FilePath), args.Line, args.Character)
	if err != nil {
		return nil, err
	}

	if res == nil {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "No info"}}}, nil
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) gotoDefinitionLSPTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "goto_definition_lsp",
		Description: "Go to definition using LSP",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
				"line":       map[string]interface{}{"type": "integer"},
				"character":  map[string]interface{}{"type": "integer"},
			},
			"required": []string{"file_path", "line", "character"},
		},
	}
}

func (h *Handler) HandleGotoDefinitionLSP(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
		Line      int    `json:"line"`
		Character int    `json:"character"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	lang, err := getCodeLanguage(args.FilePath)
	if err != nil {
		return nil, err
	}
	client, err := p.LSP.GetClient(lang)
	if err != nil {
		return nil, err
	}

	res, err := client.Definition(ctx, fileToURI(args.FilePath), args.Line, args.Character)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) getCompletionsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_completions",
		Description: "Get code completions",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
				"line":       map[string]interface{}{"type": "integer"},
				"character":  map[string]interface{}{"type": "integer"},
			},
			"required": []string{"file_path", "line", "character"},
		},
	}
}

func (h *Handler) HandleGetCompletions(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
		Line      int    `json:"line"`
		Character int    `json:"character"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	lang, err := getCodeLanguage(args.FilePath)
	if err != nil {
		return nil, err
	}
	client, err := p.LSP.GetClient(lang)
	if err != nil {
		return nil, err
	}

	res, err := client.Completion(ctx, fileToURI(args.FilePath), args.Line, args.Character)
	if err != nil {
		return nil, err
	}

	// Limit items to avoid flooding context
	if len(res.Items) > 50 {
		res.Items = res.Items[:50]
		res.IsIncomplete = true
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) renameSymbolTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "rename_symbol",
		Description: "Rename a symbol using LSP",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
				"line":       map[string]interface{}{"type": "integer"},
				"character":  map[string]interface{}{"type": "integer"},
				"new_name":   map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "line", "character", "new_name"},
		},
	}
}

func (h *Handler) HandleRenameSymbol(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
		Line      int    `json:"line"`
		Character int    `json:"character"`
		NewName   string `json:"new_name"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	lang, err := getCodeLanguage(args.FilePath)
	if err != nil {
		return nil, err
	}
	client, err := p.LSP.GetClient(lang)
	if err != nil {
		return nil, err
	}

	edit, err := client.Rename(ctx, fileToURI(args.FilePath), args.Line, args.Character, args.NewName)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(edit, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func getCodeLanguage(path string) (string, error) {
	ext := filepath.Ext(path)
	switch ext {
	case ".go":
		return "go", nil
	case ".ts":
		return "typescript", nil
	case ".js":
		return "javascript", nil
	case ".py":
		return "python", nil
	default:
		return "", fmt.Errorf("unsupported file extension: %s", ext)
	}
}

func fileToURI(path string) string {
	uri := "file://" + path
	if strings.Contains(path, ":\\") || strings.Contains(path, ":/") {
		uri = "file:///" + filepath.ToSlash(path)
	}
	return uri
}
