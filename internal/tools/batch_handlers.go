package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// BatchToolRequest represents a single tool execution request in a batch
type BatchToolRequest struct {
	Tool string                 `json:"tool"`
	Args map[string]interface{} `json:"args"`
}

// BatchToolResult represents the result of a single tool execution
type BatchToolResult struct {
	Tool   string      `json:"tool"`
	Result interface{} `json:"result,omitempty"`
	Error  string      `json:"error,omitempty"`
}

func (h *Handler) batchExecuteToolsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "batch_execute_tools",
		Description: "Execute multiple tools in parallel to reduce round-trips and improve agent efficiency",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"requests": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"tool": map[string]interface{}{"type": "string", "description": "Tool name to execute"},
							"args": map[string]interface{}{"type": "object", "description": "Arguments for the tool"},
						},
						"required": []string{"tool", "args"},
					},
					"description": "Array of tool requests to execute in parallel",
				},
			},
			"required": []string{"requests"},
		},
	}
}

func (h *Handler) HandleBatchExecuteTools(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Requests []BatchToolRequest `json:"requests"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	if len(args.Requests) == 0 {
		return nil, fmt.Errorf("at least one tool request is required")
	}

	// Limit batch size to prevent abuse
	if len(args.Requests) > 10 {
		return nil, fmt.Errorf("batch size limited to 10 tools, got %d", len(args.Requests))
	}

	results := make([]BatchToolResult, len(args.Requests))
	var wg sync.WaitGroup
	var mu sync.Mutex

	for i, toolReq := range args.Requests {
		wg.Add(1)
		go func(idx int, tr BatchToolRequest) {
			defer wg.Done()

			// Marshal args back to JSON for the tool call
			argsJSON, err := json.Marshal(tr.Args)
			if err != nil {
				mu.Lock()
				results[idx] = BatchToolResult{
					Tool:  tr.Tool,
					Error: fmt.Sprintf("failed to marshal args: %v", err),
				}
				mu.Unlock()
				return
			}

			// Create a simple request with the arguments
			toolRequest := &mcp.CallToolRequest{}
			toolRequest.Params.Arguments = argsJSON

			// Execute the tool by routing to the appropriate handler
			result, err := h.executeToolByName(ctx, tr.Tool, toolRequest)

			mu.Lock()
			if err != nil {
				results[idx] = BatchToolResult{
					Tool:  tr.Tool,
					Error: err.Error(),
				}
			} else {
				results[idx] = BatchToolResult{
					Tool:   tr.Tool,
					Result: result,
				}
			}
			mu.Unlock()
		}(i, toolReq)
	}

	wg.Wait()

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

// executeToolByName routes to the appropriate handler based on tool name
func (h *Handler) executeToolByName(ctx context.Context, toolName string, req *mcp.CallToolRequest) (interface{}, error) {
	// Dynamically build the map from registered tools
	// In a real optimized scenario, we might cache this map in the Handler struct.
	// For now, we rebuild it or use a method to get it if possible.
	// Since Handler registers tools to a Registrar, let's create a temporary collector that maps names to handlers.

	registry := &ToolRegistry{}
	h.RegisterTools(registry) // This populates the registry with all available tools

	handler, ok := registry.Handlers[toolName]
	if !ok {
		return nil, fmt.Errorf("tool '%s' not found", toolName)
	}

	result, err := handler(ctx, req)
	if err != nil {
		return nil, err
	}

	// Extract text content from result for simpler JSON output if possible
	if len(result.Content) > 0 {
		if textContent, ok := result.Content[0].(*mcp.TextContent); ok {
			// Try to unmarshal if it looks like JSON, otherwise return text
			var jsonObj interface{}
			if json.Unmarshal([]byte(textContent.Text), &jsonObj) == nil {
				return jsonObj, nil
			}
			return textContent.Text, nil
		}
	}

	return result, nil
}

// ToolRegistry implements ToolRegistrar to collect handlers map
type ToolRegistry struct {
	Handlers map[string]mcp.ToolHandler
}

func (tr *ToolRegistry) AddTool(tool *mcp.Tool, handler mcp.ToolHandler) {
	if tr.Handlers == nil {
		tr.Handlers = make(map[string]mcp.ToolHandler)
	}
	tr.Handlers[tool.Name] = handler
}
