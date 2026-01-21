package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// BatchToolRequest represents a single tool execution request in a batch
type BatchToolRequest struct {
	Tool string                 `json:"tool"`
	Args map[string]interface{} `json:"args"`
}

// BatchToolResult represents the result of a single tool execution
type BatchToolResult struct {
	Tool     string      `json:"tool"`
	Result   interface{} `json:"result,omitempty"`
	Error    string      `json:"error,omitempty"`
	Duration int64       `json:"duration_ms,omitempty"`
}

// Batch execution configuration
const (
	// MaxConcurrentTools limits parallel tool executions to prevent resource exhaustion
	MaxConcurrentTools = 8
	// MaxBatchSize limits the number of tools in a single batch request
	MaxBatchSize = 10
)

// Cached tool registry for fast lookups
var (
	toolRegistryCache     map[string]mcp.ToolHandler
	toolRegistryCacheMu   sync.RWMutex
	toolRegistryCacheOnce sync.Once
)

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
	if len(args.Requests) > MaxBatchSize {
		return nil, fmt.Errorf("batch size limited to %d tools, got %d", MaxBatchSize, len(args.Requests))
	}

	// Ensure tool registry is cached
	h.ensureToolRegistryCache()

	results := make([]BatchToolResult, len(args.Requests))
	var wg sync.WaitGroup

	// Semaphore to limit concurrent executions
	sem := make(chan struct{}, MaxConcurrentTools)

	for i, toolReq := range args.Requests {
		wg.Add(1)
		go func(idx int, tr BatchToolRequest) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			start := time.Now()

			// Marshal args back to JSON for the tool call
			argsJSON, err := json.Marshal(tr.Args)
			if err != nil {
				results[idx] = BatchToolResult{
					Tool:     tr.Tool,
					Error:    fmt.Sprintf("failed to marshal args: %v", err),
					Duration: time.Since(start).Milliseconds(),
				}
				return
			}

			// Create a simple request with the arguments
			toolRequest := &mcp.CallToolRequest{}
			toolRequest.Params.Arguments = argsJSON

			// Execute the tool by routing to the appropriate handler
			result, err := h.executeToolByNameCached(ctx, tr.Tool, toolRequest)

			if err != nil {
				results[idx] = BatchToolResult{
					Tool:     tr.Tool,
					Error:    err.Error(),
					Duration: time.Since(start).Milliseconds(),
				}
			} else {
				results[idx] = BatchToolResult{
					Tool:     tr.Tool,
					Result:   result,
					Duration: time.Since(start).Milliseconds(),
				}
			}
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

// ensureToolRegistryCache builds and caches the tool registry once
func (h *Handler) ensureToolRegistryCache() {
	toolRegistryCacheOnce.Do(func() {
		registry := &ToolRegistry{
			Handlers: make(map[string]mcp.ToolHandler),
		}
		h.RegisterTools(registry)

		toolRegistryCacheMu.Lock()
		toolRegistryCache = registry.Handlers
		toolRegistryCacheMu.Unlock()
	})
}

// InvalidateToolRegistryCache clears the cached registry (call if tools are dynamically added)
func InvalidateToolRegistryCache() {
	toolRegistryCacheMu.Lock()
	toolRegistryCache = nil
	toolRegistryCacheMu.Unlock()
	toolRegistryCacheOnce = sync.Once{}
}

// executeToolByNameCached uses the cached registry for fast lookups
func (h *Handler) executeToolByNameCached(ctx context.Context, toolName string, req *mcp.CallToolRequest) (interface{}, error) {
	toolRegistryCacheMu.RLock()
	handler, ok := toolRegistryCache[toolName]
	toolRegistryCacheMu.RUnlock()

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

// executeToolByName routes to the appropriate handler based on tool name (legacy, builds registry each time)
func (h *Handler) executeToolByName(ctx context.Context, toolName string, req *mcp.CallToolRequest) (interface{}, error) {
	h.ensureToolRegistryCache()
	return h.executeToolByNameCached(ctx, toolName, req)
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
