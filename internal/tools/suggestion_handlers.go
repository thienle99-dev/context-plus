package tools

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ToolSuggestion represents a suggested tool with reasoning
type ToolSuggestion struct {
	Tool       string                 `json:"tool"`
	Reason     string                 `json:"reason"`
	Confidence float64                `json:"confidence"`
	Args       map[string]interface{} `json:"suggested_args,omitempty"`
}

func (h *Handler) suggestNextToolsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "suggest_next_tools",
		Description: "Get intelligent suggestions for next tools to use based on current context and query",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Current query or task description",
				},
				"current_context": map[string]interface{}{
					"type":        "string",
					"description": "Optional context about what you're trying to accomplish",
				},
				"recent_tools": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "Optional list of recently used tools",
				},
				"project_id": map[string]interface{}{
					"type": "string",
				},
			},
			"required": []string{"query"},
		},
	}
}

func (h *Handler) HandleSuggestNextTools(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Query          string   `json:"query"`
		CurrentContext string   `json:"current_context"`
		RecentTools    []string `json:"recent_tools"`
		ProjectID      string   `json:"project_id"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	suggestions := h.generateToolSuggestions(args.Query, args.CurrentContext, args.RecentTools, args.ProjectID)

	out, _ := json.MarshalIndent(map[string]interface{}{
		"suggestions": suggestions,
		"count":       len(suggestions),
	}, "", "  ")

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) generateToolSuggestions(query, context string, recentTools []string, projectID string) []ToolSuggestion {
	var suggestions []ToolSuggestion
	queryLower := strings.ToLower(query)
	contextLower := strings.ToLower(context)

	// Pattern-based suggestions
	patterns := []struct {
		keywords   []string
		tool       string
		reason     string
		confidence float64
		args       map[string]interface{}
	}{
		{
			keywords:   []string{"search", "find", "look for", "locate"},
			tool:       "search_code",
			reason:     "Query indicates code search intent",
			confidence: 0.9,
			args:       map[string]interface{}{"query": query, "mode": "keyword"},
		},
		{
			keywords:   []string{"semantic", "similar", "related"},
			tool:       "search_code",
			reason:     "Query suggests semantic search would be helpful",
			confidence: 0.85,
			args:       map[string]interface{}{"query": query, "mode": "semantic"},
		},
		{
			keywords:   []string{"architecture", "structure", "overview", "map"},
			tool:       "get_architecture_map",
			reason:     "Query asks for architectural overview",
			confidence: 0.95,
			args:       map[string]interface{}{"project_id": projectID},
		},
		{
			keywords:   []string{"call", "calls", "caller", "callee", "dependency"},
			tool:       "get_call_graph",
			reason:     "Query involves function call relationships",
			confidence: 0.85,
			args:       map[string]interface{}{"project_id": projectID},
		},
		{
			keywords:   []string{"reference", "references", "usage", "used by"},
			tool:       "get_symbol_references",
			reason:     "Query asks about symbol references or usage",
			confidence: 0.9,
		},
		{
			keywords:   []string{"metrics", "complexity", "statistics", "stats"},
			tool:       "get_code_metrics",
			reason:     "Query requests code metrics or statistics",
			confidence: 0.95,
			args:       map[string]interface{}{"project_id": projectID},
		},
		{
			keywords:   []string{"duplicate", "similar code", "clone"},
			tool:       "find_similar_code",
			reason:     "Query looks for code duplication",
			confidence: 0.9,
			args:       map[string]interface{}{"project_id": projectID},
		},
		{
			keywords:   []string{"history", "changes", "git", "commit"},
			tool:       "analyze_git_history",
			reason:     "Query involves version history or git analysis",
			confidence: 0.85,
			args:       map[string]interface{}{"project_id": projectID},
		},
		{
			keywords:   []string{"test", "coverage", "tested"},
			tool:       "get_test_coverage",
			reason:     "Query relates to test coverage",
			confidence: 0.9,
			args:       map[string]interface{}{"project_id": projectID},
		},
		{
			keywords:   []string{"security", "vulnerability", "vulnerabilities"},
			tool:       "scan_code",
			reason:     "Query asks about security or vulnerabilities",
			confidence: 0.95,
			args:       map[string]interface{}{"project_id": projectID, "scan_type": "security"},
		},
		{
			keywords:   []string{"context", "relevant", "optimize"},
			tool:       "get_relevant_context",
			reason:     "Query needs optimized context for LLM",
			confidence: 0.85,
			args:       map[string]interface{}{"query": query, "project_id": projectID},
		},
		{
			keywords:   []string{"summarize", "summary", "overview"},
			tool:       "summarize_codebase",
			reason:     "Query requests a codebase summary",
			confidence: 0.9,
			args:       map[string]interface{}{"project_id": projectID},
		},
	}

	// Check for pattern matches
	for _, pattern := range patterns {
		matched := false
		for _, keyword := range pattern.keywords {
			if strings.Contains(queryLower, keyword) || strings.Contains(contextLower, keyword) {
				matched = true
				break
			}
		}

		if matched {
			// Reduce confidence if tool was recently used
			confidence := pattern.confidence
			for _, recent := range recentTools {
				if recent == pattern.tool {
					confidence *= 0.7
					break
				}
			}

			suggestions = append(suggestions, ToolSuggestion{
				Tool:       pattern.tool,
				Reason:     pattern.reason,
				Confidence: confidence,
				Args:       pattern.args,
			})
		}
	}

	// If no project initialized, suggest init_index
	if projectID == "" && !containsTool(recentTools, "init_index") {
		suggestions = append([]ToolSuggestion{{
			Tool:       "init_index",
			Reason:     "No project initialized - start by indexing the codebase",
			Confidence: 1.0,
		}}, suggestions...)
	}

	// Sort by confidence (descending)
	for i := 0; i < len(suggestions)-1; i++ {
		for j := i + 1; j < len(suggestions); j++ {
			if suggestions[j].Confidence > suggestions[i].Confidence {
				suggestions[i], suggestions[j] = suggestions[j], suggestions[i]
			}
		}
	}

	// Limit to top 5 suggestions
	if len(suggestions) > 5 {
		suggestions = suggestions[:5]
	}

	return suggestions
}

func containsTool(tools []string, tool string) bool {
	for _, t := range tools {
		if t == tool {
			return true
		}
	}
	return false
}
