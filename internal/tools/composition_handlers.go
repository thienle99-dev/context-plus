package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type ChainStep struct {
	Tool     string                 `json:"tool"`
	Args     map[string]interface{} `json:"args"`
	InputArg string                 `json:"input_arg,omitempty"` // Name of argument to inject previous result into
}

func (h *Handler) chainToolResultsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "chain_tool_results",
		Description: "Execute a chain of tools where the output of one steps serves as input to the next.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"steps": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"tool":      map[string]interface{}{"type": "string"},
							"args":      map[string]interface{}{"type": "object"},
							"input_arg": map[string]interface{}{"type": "string", "description": "Argument name to receive previous result (e.g. 'content', 'query')"},
						},
						"required": []string{"tool", "args"},
					},
				},
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"steps"},
		},
	}
}

func (h *Handler) HandleChainToolResults(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Steps     []ChainStep `json:"steps"`
		ProjectID string      `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	var previousResult interface{}
	var finalResult interface{}
	history := make([]map[string]interface{}, 0)

	for i, step := range args.Steps {
		// Prepare args
		toolArgs := step.Args
		if toolArgs == nil {
			toolArgs = make(map[string]interface{})
		}

		// Inject project_id if missing and available
		if toolArgs["project_id"] == nil && args.ProjectID != "" {
			toolArgs["project_id"] = args.ProjectID
		}

		// Inject previous result
		if i > 0 && previousResult != nil {
			targetArg := step.InputArg
			if targetArg == "" {
				// heuristic defaults
				if _, ok := toolArgs["content"]; !ok {
					targetArg = "content"
				} else if _, ok := toolArgs["query"]; !ok {
					targetArg = "query"
				} else if _, ok := toolArgs["context"]; !ok {
					targetArg = "context"
				}
			}

			if targetArg != "" {
				// If previous result is string, inject directly
				// If object, maybe marshal to string?
				if strVal, ok := previousResult.(string); ok {
					toolArgs[targetArg] = strVal
				} else {
					// Marshal to JSON string for safety if tool expects string
					jsonBytes, _ := json.Marshal(previousResult)
					toolArgs[targetArg] = string(jsonBytes)
				}
			}
		}

		// Execute
		argsJSON, _ := json.Marshal(toolArgs)
		toolReq := &mcp.CallToolRequest{}
		toolReq.Params.Arguments = argsJSON

		res, err := h.executeToolByName(ctx, step.Tool, toolReq)
		if err != nil {
			return nil, fmt.Errorf("step %d (%s) failed: %v", i, step.Tool, err)
		}

		// Extract result content
		// executeToolByName returns interface{}, usually string or object
		previousResult = res
		finalResult = res

		history = append(history, map[string]interface{}{
			"step":   i,
			"tool":   step.Tool,
			"result": res,
		})
	}

	out, _ := json.MarshalIndent(map[string]interface{}{
		"result":  finalResult,
		"history": history,
	}, "", "  ")

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) autoRetryWithFallbackTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "auto_retry_with_fallback",
		Description: "Execute a tool with automatic retries and an optional fallback took.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"tool": map[string]interface{}{
					"type":        "string",
					"description": "Primary tool to execute",
				},
				"args": map[string]interface{}{
					"type":        "object",
					"description": "Arguments for the primary tool",
				},
				"max_retries": map[string]interface{}{
					"type":    "integer",
					"default": 3,
				},
				"fallback_tool": map[string]interface{}{
					"type":        "string",
					"description": "Optional fallback tool if retries fail",
				},
				"fallback_args": map[string]interface{}{
					"type":        "object",
					"description": "Arguments for the fallback tool",
				},
			},
			"required": []string{"tool", "args"},
		},
	}
}

func (h *Handler) HandleAutoRetryWithFallback(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Tool         string                 `json:"tool"`
		Args         map[string]interface{} `json:"args"`
		MaxRetries   int                    `json:"max_retries"`
		FallbackTool string                 `json:"fallback_tool"`
		FallbackArgs map[string]interface{} `json:"fallback_args"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.MaxRetries <= 0 {
		args.MaxRetries = 1
	}

	var lastErr error
	var result interface{}

	// Retry loop
	for i := 0; i <= args.MaxRetries; i++ {
		argsJSON, _ := json.Marshal(args.Args)
		toolReq := &mcp.CallToolRequest{}
		toolReq.Params.Arguments = argsJSON

		res, err := h.executeToolByName(ctx, args.Tool, toolReq)
		if err == nil {
			result = res
			break
		}

		lastErr = err
		// Exponential backoff could go here, but keeping it simple for now
		if i < args.MaxRetries {
			time.Sleep(time.Duration(100*(i+1)) * time.Millisecond)
		}
	}

	// Fallback if failed
	if result == nil && lastErr != nil && args.FallbackTool != "" {
		fallbackArgs := args.FallbackArgs
		if fallbackArgs == nil {
			fallbackArgs = args.Args // Use original args if fallback args not specified
		}

		argsJSON, _ := json.Marshal(fallbackArgs)
		toolReq := &mcp.CallToolRequest{}
		toolReq.Params.Arguments = argsJSON

		res, err := h.executeToolByName(ctx, args.FallbackTool, toolReq)
		if err == nil {
			result = res
			lastErr = nil // Fallback succeeded
		} else {
			lastErr = fmt.Errorf("primary failed: %v, fallback failed: %v", lastErr, err)
		}
	}

	if lastErr != nil {
		return nil, lastErr
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}
