package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/analysis"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) getSymbolReferencesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_symbol_references",
		Description: "Find all usages of a symbol (function, struct, interface, variable)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":  map[string]interface{}{"type": "string"},
				"symbol_name": map[string]interface{}{"type": "string"},
				"file_path":   map[string]interface{}{"type": "string", "description": "Optional context file path"},
			},
			"required": []string{"symbol_name"},
		},
	}
}

func (h *Handler) HandleGetSymbolReferences(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	builder := analysis.NewGraphBuilder(p.Store)
	result, err := builder.GetSymbolReferences(ctx, args.SymbolName, args.FilePath)
	if err != nil {
		return nil, err
	}

	type Output struct {
		Symbol struct {
			Name      string `json:"name"`
			Kind      string `json:"kind"`
			FilePath  string `json:"file_path"`
			Line      int    `json:"line"`
			Signature string `json:"signature"`
		} `json:"symbol"`
		References []struct {
			FilePath string `json:"file_path"`
			Line     int    `json:"line"`
			Kind     string `json:"kind"`
		} `json:"references"`
		TotalCount int `json:"total_count"`
	}

	output := Output{
		TotalCount: result.TotalCount,
	}
	output.Symbol.Name = result.Symbol.Name
	output.Symbol.Kind = result.Symbol.Kind
	output.Symbol.FilePath = result.Symbol.FilePath
	output.Symbol.Line = result.Symbol.StartLine
	output.Symbol.Signature = result.Symbol.Signature

	for _, ref := range result.References {
		output.References = append(output.References, struct {
			FilePath string `json:"file_path"`
			Line     int    `json:"line"`
			Kind     string `json:"kind"`
		}{
			FilePath: ref.FilePath,
			Line:     ref.Line,
			Kind:     ref.Kind,
		})
	}

	out, _ := json.MarshalIndent(output, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getSymbolDefinitionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_symbol_definition",
		Description: "Find definition by symbol name (Project Index). Use goto_definition_lsp for precise location by cursor.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":        map[string]interface{}{"type": "string"},
				"symbol_name":       map[string]interface{}{"type": "string"},
				"context_file_path": map[string]interface{}{"type": "string", "description": "Optional context file path"},
			},
			"required": []string{"symbol_name"},
		},
	}
}

func (h *Handler) HandleGetSymbolDefinition(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID       string `json:"project_id"`
		SymbolName      string `json:"symbol_name"`
		ContextFilePath string `json:"context_file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	symbol, err := builder.GetSymbolDefinition(ctx, args.SymbolName, args.ContextFilePath)
	if err != nil {
		return nil, err
	}

	type Output struct {
		Name      string `json:"name"`
		Kind      string `json:"kind"`
		FilePath  string `json:"file_path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
		Signature string `json:"signature"`
		Doc       string `json:"doc"`
	}

	output := Output{
		Name:      symbol.Name,
		Kind:      symbol.Kind,
		FilePath:  symbol.FilePath,
		StartLine: symbol.StartLine,
		EndLine:   symbol.EndLine,
		Signature: symbol.Signature,
		Doc:       symbol.Doc,
	}

	out, _ := json.MarshalIndent(output, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getTypeHierarchyTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_type_hierarchy",
		Description: "Show interface implementations and type relationships",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"type_name":  map[string]interface{}{"type": "string"},
			},
			"required": []string{"type_name"},
		},
	}
}

func (h *Handler) HandleGetTypeHierarchy(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		TypeName  string `json:"type_name"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	result, err := builder.GetTypeHierarchy(ctx, args.TypeName)
	if err != nil {
		return nil, err
	}

	type SymbolInfo struct {
		Name     string `json:"name"`
		Kind     string `json:"kind"`
		FilePath string `json:"file_path"`
		Line     int    `json:"line"`
	}

	type Output struct {
		Type            SymbolInfo   `json:"type"`
		Implementations []SymbolInfo `json:"implementations"`
	}

	output := Output{
		Type: SymbolInfo{
			Name:     result.Type.Name,
			Kind:     result.Type.Kind,
			FilePath: result.Type.FilePath,
			Line:     result.Type.StartLine,
		},
		Implementations: []SymbolInfo{},
	}

	for _, impl := range result.Implementations {
		output.Implementations = append(output.Implementations, SymbolInfo{
			Name:     impl.Name,
			Kind:     impl.Kind,
			FilePath: impl.FilePath,
			Line:     impl.StartLine,
		})
	}

	out, _ := json.MarshalIndent(output, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) findImplementationsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "find_implementations",
		Description: "DEPRECATED: Use get_type_hierarchy instead. Find all types implementing an interface",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":     map[string]interface{}{"type": "string"},
				"interface_name": map[string]interface{}{"type": "string"},
			},
			"required": []string{"interface_name"},
		},
	}
}

func (h *Handler) HandleFindImplementations(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID     string `json:"project_id"`
		InterfaceName string `json:"interface_name"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	implementations, err := builder.FindImplementations(ctx, args.InterfaceName)
	if err != nil {
		return nil, err
	}

	type SymbolInfo struct {
		Name     string `json:"name"`
		Kind     string `json:"kind"`
		FilePath string `json:"file_path"`
		Line     int    `json:"line"`
	}

	type Output struct {
		Interface       string       `json:"interface"`
		Implementations []SymbolInfo `json:"implementations"`
		Count           int          `json:"count"`
	}

	output := Output{
		Interface:       args.InterfaceName,
		Implementations: []SymbolInfo{},
		Count:           len(implementations),
	}

	for _, impl := range implementations {
		output.Implementations = append(output.Implementations, SymbolInfo{
			Name:     impl.Name,
			Kind:     impl.Kind,
			FilePath: impl.FilePath,
			Line:     impl.StartLine,
		})
	}

	out, _ := json.MarshalIndent(output, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Found %d implementations of interface %s:\n\n%s", output.Count, args.InterfaceName, string(out)),
			},
		},
	}, nil
}
