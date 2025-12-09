package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/analysis"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) getImportGraphTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_import_graph",
		Description: "Visualize package dependencies and import relationships",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleGetImportGraph(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	builder := analysis.NewGraphBuilder(p.Store)
	graph, err := builder.GetImportGraph(p.RootPath)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(graph, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) detectCircularDependenciesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "detect_circular_dependencies",
		Description: "Find circular import dependencies in the project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleDetectCircularDependencies(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	builder := analysis.NewGraphBuilder(p.Store)
	cycles, err := builder.DetectCircularDependencies(p.RootPath)
	if err != nil {
		return nil, err
	}

	type Result struct {
		Found  bool                          `json:"found"`
		Count  int                           `json:"count"`
		Cycles []analysis.CircularDependency `json:"cycles,omitempty"`
	}

	result := Result{
		Found:  len(cycles) > 0,
		Count:  len(cycles),
		Cycles: cycles,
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

func (h *Handler) analyzeUnusedImportsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "analyze_unused_imports",
		Description: "Find unused imports in a file to clean up dead imports",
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

func (h *Handler) HandleAnalyzeUnusedImports(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	builder := analysis.NewGraphBuilder(p.Store)
	unused, err := builder.AnalyzeUnusedImports(args.FilePath)
	if err != nil {
		return nil, err
	}

	type Result struct {
		FilePath      string                  `json:"file_path"`
		UnusedCount   int                     `json:"unused_count"`
		UnusedImports []analysis.UnusedImport `json:"unused_imports,omitempty"`
	}

	result := Result{
		FilePath:      args.FilePath,
		UnusedCount:   len(unused),
		UnusedImports: unused,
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

func (h *Handler) getDependencyImpactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_dependency_impact",
		Description: "Show what would break if a package is removed - analyze dependency impact",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":   map[string]interface{}{"type": "string"},
				"package_path": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "package_path"},
		},
	}
}

func (h *Handler) HandleGetDependencyImpact(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID   string `json:"project_id"`
		PackagePath string `json:"package_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	impact, err := builder.GetDependencyImpact(args.PackagePath)
	if err != nil {
		return nil, err
	}

	type Result struct {
		PackagePath   string                     `json:"package_path"`
		TotalImpact   int                        `json:"total_impact"`
		DirectUsers   int                        `json:"direct_users"`
		IndirectUsers int                        `json:"indirect_users"`
		Details       *analysis.DependencyImpact `json:"details"`
	}

	result := Result{
		PackagePath:   args.PackagePath,
		TotalImpact:   impact.TotalImpact,
		DirectUsers:   len(impact.DirectUsers),
		IndirectUsers: len(impact.IndirectUsers),
		Details:       impact,
	}

	message := fmt.Sprintf("Removing package '%s' would impact %d files (%d direct, %d indirect users)",
		args.PackagePath, impact.TotalImpact, len(impact.DirectUsers), len(impact.IndirectUsers))

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}
