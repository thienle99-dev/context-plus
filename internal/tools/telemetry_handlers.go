package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/context-plus/server/internal/telemetry"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) getAgentMetricsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_agent_metrics",
		Description: "Get telemetry metrics for tool usage, errors, and performance",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"tool_name": map[string]interface{}{
					"type":        "string",
					"description": "Optional: get metrics for a specific tool",
				},
				"format": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"json", "summary"},
					"default":     "json",
					"description": "Output format",
				},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleGetAgentMetrics(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ToolName string `json:"tool_name"`
		Format   string `json:"format"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Format == "" {
		args.Format = "json"
	}

	var result interface{}

	if args.ToolName != "" {
		// Get metrics for specific tool
		metrics := h.Metrics.GetToolMetrics(args.ToolName)
		if metrics == nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{Text: "No metrics found for tool: " + args.ToolName},
				},
			}, nil
		}
		result = metrics
	} else {
		// Get all metrics
		result = h.Metrics.GetMetrics()
	}

	if args.Format == "summary" {
		summary := formatMetricsSummary(result)
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: summary},
			},
		}, nil
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func formatMetricsSummary(data interface{}) string {
	switch v := data.(type) {
	case *telemetry.ToolMetrics:
		return formatSingleToolSummary(v)
	case map[string]*telemetry.ToolMetrics:
		return formatAllToolsSummary(v)
	default:
		return "Unknown metrics format"
	}
}

func formatSingleToolSummary(m *telemetry.ToolMetrics) string {
	errorRate := float64(0)
	if m.CallCount > 0 {
		errorRate = float64(m.ErrorCount) / float64(m.CallCount) * 100
	}

	avgLatency := time.Duration(0)
	if m.CallCount > 0 {
		avgLatency = m.TotalLatency / time.Duration(m.CallCount)
	}

	return fmt.Sprintf(`Tool: %s
  Calls: %d
  Errors: %d (%.2f%%)
  Avg Latency: %s
  P50: %s
  P90: %s
  P99: %s
  Retries: %d
  Token Limits: %d
  Last Called: %s`,
		m.Name,
		m.CallCount,
		m.ErrorCount, errorRate,
		avgLatency,
		m.P50Latency,
		m.P90Latency,
		m.P99Latency,
		m.RetryCount,
		m.TokenLimit,
		m.LastCalled.Format(time.RFC3339))
}

func formatAllToolsSummary(metrics map[string]*telemetry.ToolMetrics) string {
	summary := "=== Agent Metrics Summary ===\n\n"

	totalCalls := int64(0)
	totalErrors := int64(0)

	for _, m := range metrics {
		totalCalls += m.CallCount
		totalErrors += m.ErrorCount
	}

	summary += fmt.Sprintf("Total Tools: %d\n", len(metrics))
	summary += fmt.Sprintf("Total Calls: %d\n", totalCalls)
	summary += fmt.Sprintf("Total Errors: %d\n\n", totalErrors)

	summary += "Per-Tool Metrics:\n"
	for name, m := range metrics {
		errorRate := float64(0)
		if m.CallCount > 0 {
			errorRate = float64(m.ErrorCount) / float64(m.CallCount) * 100
		}
		summary += fmt.Sprintf("  %s: %d calls, %.2f%% errors\n", name, m.CallCount, errorRate)
	}

	return summary
}
