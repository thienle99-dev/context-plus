package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/context-plus/server/internal/fs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MultiFileResult represents the result of an operation on a single file
type MultiFileResult struct {
	FilePath string      `json:"file_path"`
	Success  bool        `json:"success"`
	Data     interface{} `json:"data,omitempty"`
	Error    string      `json:"error,omitempty"`
}

// Maximum concurrent file reads
const maxConcurrentFileReads = 10

func (h *Handler) readMultipleFilesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_multiple_files",
		Description: "Read multiple files concurrently with high performance.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_paths": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "List of file paths to read",
				},
				"max_size_kb": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum file size in KB to read (default: 1024)",
					"default":     1024,
				},
			},
			"required": []string{"file_paths"},
		},
	}
}

func (h *Handler) HandleReadMultipleFiles(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string   `json:"project_id"`
		FilePaths []string `json:"file_paths"`
		MaxSizeKB int      `json:"max_size_kb"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	if len(args.FilePaths) == 0 {
		return nil, fmt.Errorf("file_paths cannot be empty")
	}

	if args.MaxSizeKB <= 0 {
		args.MaxSizeKB = 1024 // Default 1MB
	}
	maxSize := int64(args.MaxSizeKB * 1024)

	results := make([]MultiFileResult, len(args.FilePaths))
	var wg sync.WaitGroup

	// Semaphore to limit concurrent file reads
	sem := make(chan struct{}, maxConcurrentFileReads)

	for i, path := range args.FilePaths {
		wg.Add(1)
		go func(idx int, filePath string) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			// Check context cancellation
			select {
			case <-ctx.Done():
				results[idx] = MultiFileResult{
					FilePath: filePath,
					Success:  false,
					Error:    ctx.Err().Error(),
				}
				return
			default:
			}

			// Normalize path
			absPath, err := fs.NormalizePath(p.RootPath, filePath)
			if err != nil {
				results[idx] = MultiFileResult{
					FilePath: filePath,
					Success:  false,
					Error:    err.Error(),
				}
				return
			}

			// Check file size before reading
			info, err := os.Stat(absPath)
			if err != nil {
				results[idx] = MultiFileResult{
					FilePath: filePath,
					Success:  false,
					Error:    err.Error(),
				}
				return
			}

			if info.Size() > maxSize {
				results[idx] = MultiFileResult{
					FilePath: filePath,
					Success:  false,
					Error:    fmt.Sprintf("file too large: %d bytes (max: %d)", info.Size(), maxSize),
				}
				return
			}

			// Read file directly (faster than going through handler)
			content, err := os.ReadFile(absPath)
			if err != nil {
				results[idx] = MultiFileResult{
					FilePath: filePath,
					Success:  false,
					Error:    err.Error(),
				}
				return
			}

			results[idx] = MultiFileResult{
				FilePath: filePath,
				Success:  true,
				Data:     string(content),
			}
		}(i, path)
	}

	wg.Wait()

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}
