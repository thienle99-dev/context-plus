package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/context-plus/server/internal/optimization"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) optimizeContextForQueryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "optimize_context_for_query",
		Description: "Optimize code context for LLM queries by filtering relevant code and reducing tokens",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Query or question about the code",
				},
				"file_paths": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "Optional list of file paths to consider (all files if not provided)",
				},
				"max_tokens": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum token budget (default: 4000)",
					"default":     4000,
				},
				"optimization_level": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"minimal", "moderate", "aggressive"},
					"description": "Compression level (default: moderate)",
					"default":     "moderate",
				},
			},
			"required": []string{"project_id", "query"},
		},
	}
}

func (h *Handler) HandleOptimizeContextForQuery(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID         string   `json:"project_id"`
		Query             string   `json:"query"`
		FilePaths         []string `json:"file_paths"`
		MaxTokens         int      `json:"max_tokens"`
		OptimizationLevel string   `json:"optimization_level"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.MaxTokens == 0 {
		args.MaxTokens = 4000
	}
	if args.OptimizationLevel == "" {
		args.OptimizationLevel = "moderate"
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	optimizer := optimization.NewContextOptimizer(p.Store)
	result, err := optimizer.OptimizeForQuery(args.Query, args.FilePaths, args.MaxTokens, args.OptimizationLevel)
	if err != nil {
		return nil, err
	}

	message := fmt.Sprintf("Optimized context: %d → %d tokens (%.1f%% savings), %d files included, %d excluded",
		result.OriginalTokens, result.OptimizedTokens, result.SavingsPercent,
		len(result.FilesIncluded), len(result.FilesExcluded))

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) summarizeCodebaseTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "summarize_codebase",
		Description: "Generate a hierarchical summary of the codebase structure",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"directory": map[string]interface{}{
					"type":        "string",
					"description": "Optional directory path to summarize (entire project if not provided)",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleSummarizeCodebase(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Directory string `json:"directory"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	summarizer := optimization.NewSummarizer(p.Store)
	summary, err := summarizer.SummarizeCodebase(args.Directory)
	if err != nil {
		return nil, err
	}

	message := fmt.Sprintf("Codebase summary: %d files, %d total lines",
		summary.FileCount, summary.TotalLines)

	out, _ := json.MarshalIndent(summary, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) getRelevantContextTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_relevant_context",
		Description: "Get most relevant code context for a query within token budget",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Query or question about the code",
				},
				"max_tokens": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum token budget (default: 2000)",
					"default":     2000,
				},
			},
			"required": []string{"project_id", "query"},
		},
	}
}

func (h *Handler) HandleGetRelevantContext(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
		MaxTokens int    `json:"max_tokens"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.MaxTokens == 0 {
		args.MaxTokens = 2000
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	optimizer := optimization.NewContextOptimizer(p.Store)
	result, err := optimizer.GetRelevantContext(args.Query, args.MaxTokens)
	if err != nil {
		return nil, err
	}

	message := fmt.Sprintf("Retrieved %d files (%d tokens) most relevant to: %s",
		len(result.FilesIncluded), result.OptimizedTokens, args.Query)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) compressCodeTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "compress_code",
		Description: "Compress code by removing comments and whitespace to reduce tokens",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "File path to compress",
				},
				"compression_level": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"minimal", "moderate", "aggressive"},
					"description": "Compression level (default: moderate)",
					"default":     "moderate",
				},
			},
			"required": []string{"project_id", "file_path"},
		},
	}
}

func (h *Handler) HandleCompressCode(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID        string `json:"project_id"`
		FilePath         string `json:"file_path"`
		CompressionLevel string `json:"compression_level"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.CompressionLevel == "" {
		args.CompressionLevel = "moderate"
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	chunks, err := p.Store.SearchChunks(args.FilePath, 1000)
	if err != nil {
		return nil, err
	}

	var content string
	for _, chunk := range chunks {
		content += chunk.Text + "\n"
	}

	compressor := optimization.NewCompressor(args.CompressionLevel)
	result := compressor.Compress(content)

	savings := (1.0 - result.CompressionRatio) * 100.0
	message := fmt.Sprintf("Compressed %s: %d → %d bytes (%.1f%% savings)",
		args.FilePath, result.OriginalSize, result.CompressedSize, savings)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) estimateTokenCostTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "estimate_token_cost",
		Description: "Estimate token count and cost for code content",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_paths": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "List of file paths to estimate (all files if not provided)",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleEstimateTokenCost(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string   `json:"project_id"`
		FilePaths []string `json:"file_paths"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	if len(args.FilePaths) == 0 {
		files, err := p.Store.ListFiles()
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			args.FilePaths = append(args.FilePaths, f.Path)
		}
	}

	tokenizer := optimization.NewTokenizer("go")
	totalTokens := 0
	totalChars := 0
	totalCost := 0.0

	for _, path := range args.FilePaths {
		chunks, err := p.Store.SearchChunks(path, 1000)
		if err != nil {
			continue
		}

		var content string
		for _, chunk := range chunks {
			content += chunk.Text + "\n"
		}

		estimate := tokenizer.EstimateTokens(content)
		totalTokens += estimate.TokenCount
		totalChars += estimate.CharCount
		totalCost += estimate.EstimatedCost
	}

	result := map[string]interface{}{
		"file_count":     len(args.FilePaths),
		"total_chars":    totalChars,
		"total_tokens":   totalTokens,
		"estimated_cost": fmt.Sprintf("$%.4f", totalCost),
		"cost_per_1k":    "$0.01",
	}

	message := fmt.Sprintf("Token estimate: %s files = %s tokens (~$%s)",
		strconv.Itoa(len(args.FilePaths)),
		strconv.Itoa(totalTokens),
		fmt.Sprintf("%.4f", totalCost))

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}
