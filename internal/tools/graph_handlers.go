package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/analysis"
	"github.com/context-plus/server/internal/fs"
	"github.com/context-plus/server/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) getCallGraphTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_call_graph",
		Description: "Get functions called by a specific function",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":  map[string]interface{}{"type": "string"},
				"symbol_name": map[string]interface{}{"type": "string"},
				"file_path":   map[string]interface{}{"type": "string"},
				"depth":       map[string]interface{}{"type": "integer", "default": 1},
			},
			"required": []string{"symbol_name", "file_path"},
		},
	}
}

func (h *Handler) HandleGetCallGraph(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID  string `json:"project_id"`
		SymbolName string `json:"symbol_name"`
		FilePath   string `json:"file_path"`
		Depth      int    `json:"depth"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Depth == 0 {
		args.Depth = 1
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	relPath, err := fs.RelPath(p.RootPath, args.FilePath)
	if err != nil {
		relPath = args.FilePath // Fallback
	}

	builder := analysis.NewGraphBuilder(p.Store)
	graph, err := builder.GetCallGraph(ctx, args.SymbolName, relPath, args.Depth)
	if err != nil {
		return nil, err
	}

	// Resolve symbol IDs to names
	type CallInfo struct {
		Symbol store.Symbol
		Calls  []string
	}

	callInfo := CallInfo{
		Symbol: graph.Symbol,
		Calls:  []string{},
	}

	for _, callID := range graph.Calls {
		sym, err := builder.GetSymbolByID(ctx, callID)
		if err == nil {
			callInfo.Calls = append(callInfo.Calls, fmt.Sprintf("%s (%s)", sym.Name, sym.FilePath))
		}
	}

	out, _ := json.MarshalIndent(callInfo, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getReverseCallGraphTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_reverse_call_graph",
		Description: "Get functions that call a specific function",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":  map[string]interface{}{"type": "string"},
				"symbol_name": map[string]interface{}{"type": "string"},
				"file_path":   map[string]interface{}{"type": "string"},
			},
			"required": []string{"symbol_name", "file_path"},
		},
	}
}

func (h *Handler) HandleGetReverseCallGraph(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID  string `json:"project_id"`
		SymbolName string `json:"symbol_name"`
		FilePath   string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	relPath, err := fs.RelPath(p.RootPath, args.FilePath)
	if err != nil {
		relPath = args.FilePath // Fallback
	}

	builder := analysis.NewGraphBuilder(p.Store)
	graph, err := builder.GetReverseCallGraph(ctx, args.SymbolName, relPath)
	if err != nil {
		return nil, err
	}

	// Resolve symbol IDs to names
	type CallInfo struct {
		Symbol   store.Symbol
		CalledBy []string
	}

	callInfo := CallInfo{
		Symbol:   graph.Symbol,
		CalledBy: []string{},
	}

	for _, callerID := range graph.CalledBy {
		sym, err := builder.GetSymbolByID(ctx, callerID)
		if err == nil {
			callInfo.CalledBy = append(callInfo.CalledBy, fmt.Sprintf("%s (%s)", sym.Name, sym.FilePath))
		}
	}

	out, _ := json.MarshalIndent(callInfo, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getArchitectureMapTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_architecture_map",
		Description: "Get project architecture overview",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleGetArchitectureMap(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	builder := analysis.NewGraphBuilder(p.Store)
	archMap, err := builder.GetArchitectureMap(ctx, p.RootPath)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(archMap, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}
