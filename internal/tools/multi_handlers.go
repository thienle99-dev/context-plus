package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MultiFileResult represents the result of an operation on a single file
type MultiFileResult struct {
	FilePath string      `json:"file_path"`
	Success  bool        `json:"success"`
	Data     interface{} `json:"data,omitempty"`
	Error    string      `json:"error,omitempty"`
}

func (h *Handler) readMultipleFilesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_multiple_files",
		Description: "Read multiple files concurrently.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_paths": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "List of file paths to read",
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
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	_, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	if len(args.FilePaths) == 0 {
		return nil, fmt.Errorf("file_paths cannot be empty")
	}

	results := make([]MultiFileResult, len(args.FilePaths))
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Limit concurrency to 5
	sem := make(chan struct{}, 5)

	for i, path := range args.FilePaths {
		wg.Add(1)
		go func(idx int, filePath string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var result interface{}
			var err error

			// Construct a read_file request
			readArgs, _ := json.Marshal(map[string]interface{}{
				"project_id": args.ProjectID,
				"path":       filePath,
			})
			res, handlerErr := h.HandleReadFile(ctx, &mcp.CallToolRequest{
				Params: &mcp.CallToolParamsRaw{
					Name:      "read_file",
					Arguments: readArgs,
				},
			})
			if handlerErr != nil {
				err = handlerErr
			} else if len(res.Content) > 0 {
				if textContent, ok := res.Content[0].(*mcp.TextContent); ok {
					result = textContent.Text
				}
			}

			// Fallback if needed, though HandleReadFile covers it
			if err == nil && result == nil {
				content, readErr := os.ReadFile(filePath)
				if readErr != nil {
					err = readErr
				} else {
					result = string(content)
				}
			}

			mu.Lock()
			results[idx] = MultiFileResult{
				FilePath: filePath,
				Success:  err == nil,
				Data:     result,
			}
			if err != nil {
				results[idx].Error = err.Error()
			}
			mu.Unlock()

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
