package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/analysis"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) findSimilarCodeTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "find_similar_code",
		Description: "Detect code duplication by finding similar code blocks in the project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "File path to check for duplicates",
				},
				"min_similarity": map[string]interface{}{
					"type":        "number",
					"description": "Minimum similarity threshold (0.0-1.0, default: 0.8)",
					"default":     0.8,
				},
			},
			"required": []string{"project_id", "file_path"},
		},
	}
}

func (h *Handler) HandleFindSimilarCode(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID     string  `json:"project_id"`
		FilePath      string  `json:"file_path"`
		MinSimilarity float64 `json:"min_similarity"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.MinSimilarity == 0 {
		args.MinSimilarity = 0.8
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	similar, err := builder.FindSimilarCode(args.FilePath, args.MinSimilarity)
	if err != nil {
		return nil, err
	}

	type Result struct {
		FilePath       string                 `json:"file_path"`
		DuplicateCount int                    `json:"duplicate_count"`
		MinSimilarity  float64                `json:"min_similarity"`
		Duplicates     []analysis.SimilarCode `json:"duplicates,omitempty"`
	}

	result := Result{
		FilePath:       args.FilePath,
		DuplicateCount: len(similar),
		MinSimilarity:  args.MinSimilarity,
		Duplicates:     similar,
	}

	message := fmt.Sprintf("Found %d similar code blocks in '%s' (similarity >= %.0f%%)",
		len(similar), args.FilePath, args.MinSimilarity*100)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) getCloneGroupsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_clone_groups",
		Description: "Group similar code blocks across the project to identify duplication patterns",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"min_clone_size": map[string]interface{}{
					"type":        "integer",
					"description": "Minimum number of lines for a code block to be considered (default: 5)",
					"default":     5,
				},
				"min_similarity": map[string]interface{}{
					"type":        "number",
					"description": "Minimum similarity threshold (0.0-1.0, default: 0.9)",
					"default":     0.9,
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleGetCloneGroups(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID     string  `json:"project_id"`
		MinCloneSize  int     `json:"min_clone_size"`
		MinSimilarity float64 `json:"min_similarity"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.MinCloneSize == 0 {
		args.MinCloneSize = 5
	}
	if args.MinSimilarity == 0 {
		args.MinSimilarity = 0.9
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	groups, err := builder.GetCloneGroups(args.MinCloneSize, args.MinSimilarity)
	if err != nil {
		return nil, err
	}

	type Result struct {
		GroupCount      int                   `json:"group_count"`
		MinCloneSize    int                   `json:"min_clone_size"`
		MinSimilarity   float64               `json:"min_similarity"`
		TotalDuplicates int                   `json:"total_duplicates"`
		CloneGroups     []analysis.CloneGroup `json:"clone_groups,omitempty"`
	}

	totalDuplicates := 0
	for _, group := range groups {
		totalDuplicates += group.CloneCount
	}

	result := Result{
		GroupCount:      len(groups),
		MinCloneSize:    args.MinCloneSize,
		MinSimilarity:   args.MinSimilarity,
		TotalDuplicates: totalDuplicates,
		CloneGroups:     groups,
	}

	message := fmt.Sprintf("Found %d clone groups with %d total duplicates (min %d lines, %.0f%% similarity)",
		len(groups), totalDuplicates, args.MinCloneSize, args.MinSimilarity*100)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) suggestRefactoringTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "suggest_refactoring",
		Description: "Recommend refactoring opportunities based on code duplication analysis",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"min_clone_size": map[string]interface{}{
					"type":        "integer",
					"description": "Minimum number of lines for a code block (default: 5)",
					"default":     5,
				},
				"min_similarity": map[string]interface{}{
					"type":        "number",
					"description": "Minimum similarity threshold (0.0-1.0, default: 0.9)",
					"default":     0.9,
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleSuggestRefactoring(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID     string  `json:"project_id"`
		MinCloneSize  int     `json:"min_clone_size"`
		MinSimilarity float64 `json:"min_similarity"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.MinCloneSize == 0 {
		args.MinCloneSize = 5
	}
	if args.MinSimilarity == 0 {
		args.MinSimilarity = 0.9
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	builder := analysis.NewGraphBuilder(p.Store)
	opportunities, err := builder.SuggestRefactoring(args.MinCloneSize, args.MinSimilarity)
	if err != nil {
		return nil, err
	}

	type Result struct {
		OpportunityCount int                               `json:"opportunity_count"`
		TotalSaving      int                               `json:"total_saving_lines"`
		HighPriority     int                               `json:"high_priority_count"`
		Opportunities    []analysis.RefactoringOpportunity `json:"opportunities,omitempty"`
	}

	totalSaving := 0
	highPriority := 0
	for _, opp := range opportunities {
		totalSaving += opp.EstimatedSaving
		if opp.Priority == "high" {
			highPriority++
		}
	}

	result := Result{
		OpportunityCount: len(opportunities),
		TotalSaving:      totalSaving,
		HighPriority:     highPriority,
		Opportunities:    opportunities,
	}

	message := fmt.Sprintf("Found %d refactoring opportunities (potential saving: %d lines, %d high priority)",
		len(opportunities), totalSaving, highPriority)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}
