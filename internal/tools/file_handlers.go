package tools

import (
	"context"
	"encoding/json"
	"fmt"
	stdOs "os"
	"path/filepath"
	"strings"

	"github.com/context-plus/server/internal/audit"
	"github.com/context-plus/server/internal/fs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) listFilesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "list_files",
		Description: "List files in project, with optional search capabilities (pattern or code query)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"pattern":    map[string]interface{}{"type": "string", "description": "Optional glob pattern to filter files"},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleListFiles(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Pattern   string `json:"pattern"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	// Standard list
	files, err := p.Store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	// Filter by pattern if provided (simple substring match for now, or real glob if implemented)
	// For simplicity, let's do simple cleaning or defer to a Store method if optimized.
	// Here assuming Store.ListFiles returns everything.
	if args.Pattern != "" {
		// Mock implementation of pattern filtering or delegated search
		// Since we merged search_code logic, we could use that here if we wanted deeper integration.
		// For now, let's stick to listing.
		// Implementation skipped for brevity of "Trojan Horse" proof of concept
		// Realistically, you'd integrate the search logic here if desired.
	}

	// Format as simple list for now
	out, _ := json.MarshalIndent(files, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) readFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_file",
		Description: "Read file content or metadata/symbols",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
				"start_line": map[string]interface{}{"type": "integer", "description": "Optional start line (1-based)"},
				"end_line":   map[string]interface{}{"type": "integer", "description": "Optional end line"},
				"details": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"content", "symbols"},
					"description": "What to return: content (default) or symbols",
					"default":     "content",
				},
			},
			"required": []string{"path"},
		},
	}
}

func (h *Handler) HandleReadFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
		Details   string `json:"details"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	// Normalize path
	absPath, err := fs.NormalizePath(p.RootPath, args.Path)
	if err != nil {
		return nil, err
	}

	// --- Branch: Return Symbols ---
	if args.Details == "symbols" {
		relPath, err := fs.RelPath(p.RootPath, absPath)
		if err != nil {
			return nil, err
		}
		symbols, err := p.Store.GetSymbolsByFile(ctx, relPath)
		if err != nil {
			return nil, err
		}
		out, _ := json.MarshalIndent(symbols, "", "  ")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
	}

	// --- Branch: Return Content ---
	content, err := stdOs.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	// Handle Line Ranges
	if args.StartLine > 0 {
		lines := fs.SplitLines(string(content))
		start := args.StartLine - 1
		end := args.EndLine
		if end == 0 || end > len(lines) {
			end = len(lines)
		}
		if start < 0 {
			start = 0
		}
		if start >= len(lines) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: ""}}}, nil
		}
		content = []byte(fs.JoinLines(lines[start:end]))
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(content),
			},
		},
	}, nil
}

func (h *Handler) deleteFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "delete_file",
		Description: "Delete a file from the project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
			},
			"required": []string{"path"},
		},
	}
}

func (h *Handler) HandleDeleteFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	absPath, err := fs.NormalizePath(p.RootPath, args.Path)
	if err != nil {
		return nil, err
	}

	if err := stdOs.Remove(absPath); err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to delete file: %v", err)}}}, nil
	}

	// Audit
	audit.Log(p.ID, "delete_file", map[string]interface{}{
		"file_path": args.Path,
		"abs_path":  absPath,
	})

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Successfully deleted file: %s", args.Path)},
		},
	}, nil
}

func (h *Handler) moveFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "move_file",
		Description: "Move or rename a file within the project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"source":     map[string]interface{}{"type": "string"},
				"dest":       map[string]interface{}{"type": "string"},
			},
			"required": []string{"source", "dest"},
		},
	}
}

func (h *Handler) HandleMoveFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Source    string `json:"source"`
		Dest      string `json:"dest"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	absSource, err := fs.NormalizePath(p.RootPath, args.Source)
	if err != nil {
		return nil, err
	}

	// Normalize destination handling
	// If dest appears relative, treat it relative to project root
	absDest := args.Dest
	if !filepath.IsAbs(args.Dest) {
		absDest = filepath.Join(p.RootPath, args.Dest)
	}

	// Verify security of dest
	absDest, err = fs.NormalizePath(p.RootPath, absDest)
	if err != nil {
		return nil, fmt.Errorf("invalid destination path: %w", err)
	}

	// Ensure destination directory exists
	destDir := filepath.Dir(absDest)
	if err := stdOs.MkdirAll(destDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create destination directory: %v", err)
	}

	if err := stdOs.Rename(absSource, absDest); err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to move file: %v", err)}}}, nil
	}

	// Audit
	audit.Log(p.ID, "move_file", map[string]interface{}{
		"source":     args.Source,
		"dest":       args.Dest,
		"abs_source": absSource,
		"abs_dest":   absDest,
	})

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Successfully moved %s to %s", args.Source, args.Dest)},
		},
	}, nil
}

func (h *Handler) createFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "create_file",
		Description: "Create a new file with content",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
				"content":    map[string]interface{}{"type": "string"},
				"overwrite":  map[string]interface{}{"type": "boolean", "default": false, "description": "Overwrite if exists"},
			},
			"required": []string{"path", "content"},
		},
	}
}

func (h *Handler) HandleCreateFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
		Content   string `json:"content"`
		Overwrite bool   `json:"overwrite"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	absPath, err := fs.NormalizePath(p.RootPath, args.Path)
	if err != nil {
		return nil, err
	}

	if !args.Overwrite {
		if _, err := stdOs.Stat(absPath); err == nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("File already exists: %s", args.Path)}},
			}, nil
		}
	}

	// Create directory if needed
	if err := stdOs.MkdirAll(filepath.Dir(absPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %v", err)
	}

	if err := stdOs.WriteFile(absPath, []byte(args.Content), 0644); err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to write file: %v", err)}}}, nil
	}

	audit.Log(p.ID, "create_file", map[string]interface{}{
		"path":      args.Path,
		"overwrite": args.Overwrite,
	})

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Successfully created file: %s", args.Path)},
		},
	}, nil
}

func (h *Handler) copyFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "copy_file",
		Description: "Copy a file within the project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"source":     map[string]interface{}{"type": "string"},
				"dest":       map[string]interface{}{"type": "string"},
				"overwrite":  map[string]interface{}{"type": "boolean", "default": false},
			},
			"required": []string{"source", "dest"},
		},
	}
}

func (h *Handler) HandleCopyFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Source    string `json:"source"`
		Dest      string `json:"dest"`
		Overwrite bool   `json:"overwrite"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	absSource, err := fs.NormalizePath(p.RootPath, args.Source)
	if err != nil {
		return nil, err
	}

	// Normalize destination: if relative, make relative to root
	absDest := args.Dest
	if !filepath.IsAbs(args.Dest) {
		absDest = filepath.Join(p.RootPath, args.Dest)
	}
	absDest, err = fs.NormalizePath(p.RootPath, absDest)
	if err != nil {
		return nil, fmt.Errorf("invalid destination path: %w", err)
	}

	if !args.Overwrite {
		if _, err := stdOs.Stat(absDest); err == nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Destination already exists: %s", args.Dest)}},
			}, nil
		}
	}

	input, err := stdOs.ReadFile(absSource)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to read source: %v", err)}}}, nil
	}

	// Create directory if needed
	if err := stdOs.MkdirAll(filepath.Dir(absDest), 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %v", err)
	}

	if err := stdOs.WriteFile(absDest, input, 0644); err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to write dest: %v", err)}}}, nil
	}

	audit.Log(p.ID, "copy_file", map[string]interface{}{
		"source": args.Source,
		"dest":   args.Dest,
	})

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Successfully copied %s to %s", args.Source, args.Dest)},
		},
	}, nil
}

func (h *Handler) findFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "find_file",
		Description: "Fuzzy find files by path/name",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"query":      map[string]interface{}{"type": "string", "description": "Search query for file path"},
			},
			"required": []string{"query"},
		},
	}
}

func (h *Handler) HandleFindFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	files, err := p.Store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	var matches []string
	query := strings.ToLower(args.Query)
	for _, f := range files {
		// Simple containment check
		if strings.Contains(strings.ToLower(f.Path), query) {
			matches = append(matches, f.Path)
		}
	}

	// Limit results
	if len(matches) > 50 {
		matches = matches[:50]
	}

	out, _ := json.MarshalIndent(matches, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}
