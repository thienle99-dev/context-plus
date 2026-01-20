package tools

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ExecutionStep struct {
	Tool            string                 `json:"tool"`
	Args            map[string]interface{} `json:"args"`
	EstimatedTokens int                    `json:"estimated_tokens"`
	Reason          string                 `json:"reason"`
}

type QueryPlan struct {
	Steps                []ExecutionStep `json:"steps"`
	TotalEstimatedTokens int             `json:"total_estimated_tokens"`
	Parallelizable       bool            `json:"parallelizable"`
	OriginalQuery        string          `json:"original_query"`
}

func (h *Handler) planQueryExecutionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "plan_query_execution",
		Description: "Analyze a complex query and suggest an optimized execution plan.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "The complex query to plan for",
				},
				"project_id": map[string]interface{}{
					"type": "string",
				},
			},
			"required": []string{"query"},
		},
	}
}

func (h *Handler) HandlePlanQueryExecution(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Query     string `json:"query"`
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	plan := h.generateQueryPlan(args.Query, args.ProjectID)

	out, _ := json.MarshalIndent(plan, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) generateQueryPlan(query string, projectID string) QueryPlan {
	queryLower := strings.ToLower(query)
	var steps []ExecutionStep
	parallelizable := false

	// Heuristics for planning (simplified)

	// Case 1: "Refactor X to use Y" -> Find similar code, get references, suggest refactoring
	if strings.Contains(queryLower, "refactor") || strings.Contains(queryLower, "rewrite") {
		steps = append(steps, ExecutionStep{
			Tool:            "find_similar_code",
			Args:            map[string]interface{}{"project_id": projectID, "file_path": "", "min_similarity": 0.7}, // Path empty implies full scan? Check tool def.
			Reason:          "Identify potential duplication or target code structure",
			EstimatedTokens: 500,
		})
		steps = append(steps, ExecutionStep{
			Tool:            "suggest_refactoring",
			Args:            map[string]interface{}{"project_id": projectID},
			Reason:          "Get automated refactoring suggestions",
			EstimatedTokens: 800,
		})
	} else if strings.Contains(queryLower, "security") || strings.Contains(queryLower, "audit") {
		// Case 2: Security Audit
		steps = append(steps, ExecutionStep{
			Tool:            "scan_code",
			Args:            map[string]interface{}{"project_id": projectID, "type": "security"},
			Reason:          "Scan for general vulnerabilities",
			EstimatedTokens: 1000,
		})
		steps = append(steps, ExecutionStep{
			Tool:            "scan_code",
			Args:            map[string]interface{}{"project_id": projectID, "type": "secrets"},
			Reason:          "Check for hardcoded credentials",
			EstimatedTokens: 500,
		})
		parallelizable = true
	} else {
		// Default: Search -> Read -> Analyze
		steps = append(steps, ExecutionStep{
			Tool:            "search_code",
			Args:            map[string]interface{}{"query": query, "mode": "semantic"},
			Reason:          "Find relevant files using semantic search",
			EstimatedTokens: 200,
		})
		steps = append(steps, ExecutionStep{
			Tool:            "get_relevant_context",
			Args:            map[string]interface{}{"query": query, "project_id": projectID},
			Reason:          "Retrieve optimized context for the answer",
			EstimatedTokens: 2000,
		})
	}

	totalTokens := 0
	for _, s := range steps {
		totalTokens += s.EstimatedTokens
	}

	return QueryPlan{
		Steps:                steps,
		TotalEstimatedTokens: totalTokens,
		Parallelizable:       parallelizable,
		OriginalQuery:        query,
	}
}
