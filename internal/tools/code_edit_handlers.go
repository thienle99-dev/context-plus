package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/context-plus/server/internal/audit"
	"github.com/context-plus/server/internal/fs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// --- Tool Definitions ---

func (h *Handler) editFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "edit_file",
		Description: "Perform line-based edits on a file (replace, insert, delete, etc.)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string"},
				"action": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"replace", "insert_before", "insert_after", "delete", "append", "prepend"},
					"description": "The type of edit to perform",
				},
				"start_line":  map[string]interface{}{"type": "integer", "description": "Starting line for replace/delete"},
				"end_line":    map[string]interface{}{"type": "integer", "description": "Ending line for replace/delete"},
				"target_line": map[string]interface{}{"type": "integer", "description": "Target line for insert actions"},
				"content":     map[string]interface{}{"type": "string", "description": "New content for replace/insert/append/prepend"},
			},
			"required": []string{"file_path", "action"},
		},
	}
}

func (h *Handler) HandleEditFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID  string `json:"project_id"`
		FilePath   string `json:"file_path"`
		Action     string `json:"action"`
		StartLine  int    `json:"start_line"`
		EndLine    int    `json:"end_line"`
		TargetLine int    `json:"target_line"`
		Content    string `json:"content"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.ProjectID, args.FilePath, func(lines []string) ([]string, error) {
		switch args.Action {
		case "replace":
			if args.StartLine < 1 || args.EndLine > len(lines) || args.StartLine > args.EndLine {
				return nil, fmt.Errorf("invalid line range: %d-%d", args.StartLine, args.EndLine)
			}
			newLines := strings.Split(args.Content, "\n")
			result := append([]string{}, lines[:args.StartLine-1]...)
			result = append(result, newLines...)
			if args.EndLine < len(lines) {
				result = append(result, lines[args.EndLine:]...)
			}
			return result, nil

		case "insert_before":
			if args.TargetLine < 1 || args.TargetLine > len(lines)+1 {
				return nil, fmt.Errorf("invalid target line: %d", args.TargetLine)
			}
			newLines := strings.Split(args.Content, "\n")
			result := append([]string{}, lines[:args.TargetLine-1]...)
			result = append(result, newLines...)
			result = append(result, lines[args.TargetLine-1:]...)
			return result, nil

		case "insert_after":
			if args.TargetLine < 0 || args.TargetLine > len(lines) {
				return nil, fmt.Errorf("invalid target line: %d", args.TargetLine)
			}
			newLines := strings.Split(args.Content, "\n")
			result := append([]string{}, lines[:args.TargetLine]...)
			result = append(result, newLines...)
			if args.TargetLine < len(lines) {
				result = append(result, lines[args.TargetLine:]...)
			}
			return result, nil

		case "delete":
			if args.StartLine < 1 || args.EndLine > len(lines) || args.StartLine > args.EndLine {
				return nil, fmt.Errorf("invalid line range: %d-%d", args.StartLine, args.EndLine)
			}
			result := append([]string{}, lines[:args.StartLine-1]...)
			if args.EndLine < len(lines) {
				result = append(result, lines[args.EndLine:]...)
			}
			return result, nil

		case "append":
			newLines := strings.Split(args.Content, "\n")
			return append(lines, newLines...), nil

		case "prepend":
			newLines := strings.Split(args.Content, "\n")
			return append(newLines, lines...), nil

		default:
			return nil, fmt.Errorf("unsupported action: %s", args.Action)
		}
	})
}

// Helper
func (h *Handler) modifyFileLines(projectID string, filePath string, modifier func([]string) ([]string, error)) (*mcp.CallToolResult, error) {
	p, err := h.getProject(projectID)
	if err != nil {
		// Fallback for absolute paths if project not found
		if strings.Contains(filePath, ":") || strings.HasPrefix(filePath, "/") {
			projects := h.Manager.ListProjects()
			for _, id := range projects {
				proj, _ := h.Manager.GetProject(id)
				if strings.HasPrefix(filePath, proj.RootPath) {
					p = proj
					break
				}
			}
		}
		if p == nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "Project not found and file path is not within any active workspace."}}}, nil
		}
	}

	absPath, err := fs.NormalizePath(p.RootPath, filePath)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to read file: %v", err)}}}, nil
	}

	lines := strings.Split(string(content), "\n")
	newLines, err := modifier(lines)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
	}

	newContent := strings.Join(newLines, "\n")
	if err := os.WriteFile(absPath, []byte(newContent), 0644); err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to write file: %v", err)}}}, nil
	}

	audit.Log(p.ID, "modify_file", map[string]interface{}{
		"file_path": filePath,
		"abs_path":  absPath,
	})

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: "Successfully modified file."},
		},
	}, nil
}

func (h *Handler) applyPatchTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "apply_patch",
		Description: "Apply a unified diff patch to a file.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":    map[string]interface{}{"type": "string"},
				"file_path":     map[string]interface{}{"type": "string"},
				"patch_content": map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "patch_content"},
		},
	}
}

func (h *Handler) previewPatchTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "preview_patch",
		Description: "Preview the effect of a patch without applying it.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":    map[string]interface{}{"type": "string"},
				"file_path":     map[string]interface{}{"type": "string"},
				"patch_content": map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "patch_content"},
		},
	}
}

func (h *Handler) HandleApplyPatch(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID    string `json:"project_id"`
		FilePath     string `json:"file_path"`
		PatchContent string `json:"patch_content"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.ProjectID, args.FilePath, func(lines []string) ([]string, error) {
		original := strings.Join(lines, "\n")
		patched, err := h.simpleApplyPatch(original, args.PatchContent)
		if err != nil {
			return nil, err
		}
		return strings.Split(patched, "\n"), nil
	})
}

func (h *Handler) HandlePreviewPatch(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID    string `json:"project_id"`
		FilePath     string `json:"file_path"`
		PatchContent string `json:"patch_content"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		// Fallback for preview
		if strings.Contains(args.FilePath, ":") || strings.HasPrefix(args.FilePath, "/") {
			projects := h.Manager.ListProjects()
			for _, id := range projects {
				proj, _ := h.Manager.GetProject(id)
				if strings.HasPrefix(args.FilePath, proj.RootPath) {
					p = proj
					break
				}
			}
		}
		if p == nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "Project not found"}}}, nil
		}
	}

	absPath, err := fs.NormalizePath(p.RootPath, args.FilePath)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil
	}

	content, err := os.ReadFile(absPath)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to read file: %v", err)}}}, nil
	}

	patched, err := h.simpleApplyPatch(string(content), args.PatchContent)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Patch failed: %v", err)}}}, nil
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: patched},
		},
	}, nil
}

func (h *Handler) simpleApplyPatch(original string, patch string) (string, error) {
	lines := strings.Split(original, "\n")
	patchLines := strings.Split(patch, "\n")

	var result []string
	srcIdx := 0

	// Regex for: @@ -1,3 +1,4 @@
	hunkHeaderReq := regexp.MustCompile(`^@@ \-(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

	i := 0
	for i < len(patchLines) {
		line := patchLines[i]

		if !strings.HasPrefix(line, "@@") {
			i++
			continue
		}

		matches := hunkHeaderReq.FindStringSubmatch(line)
		if matches == nil {
			return "", fmt.Errorf("invalid hunk header at patch line %d: %s", i+1, line)
		}

		oldStart, _ := strconv.Atoi(matches[1])
		// 1-based start converted to 0-based index
		copyEnd := oldStart - 1

		if copyEnd < srcIdx {
			return "", fmt.Errorf("patch hunks out of order or overlapping at line %d (current %d)", oldStart, srcIdx+1)
		}

		if copyEnd > len(lines) {
			return "", fmt.Errorf("patch refers to line %d past EOF (%d)", oldStart, len(lines))
		}

		// Copy unmodified lines before hunk
		if srcIdx < copyEnd {
			result = append(result, lines[srcIdx:copyEnd]...)
		}
		srcIdx = copyEnd

		i++ // consume header

		// Process hunk
		for i < len(patchLines) {
			pl := patchLines[i]
			if strings.HasPrefix(pl, "@@") {
				break
			}
			if len(pl) == 0 {
				i++
				continue
			}

			op := pl[0]
			content := pl[1:]

			if op == '\\' { // No newline at end of file
				i++
				continue
			}

			if op == ' ' {
				if srcIdx < len(lines) {
					result = append(result, lines[srcIdx])
					srcIdx++
				}
			} else if op == '-' {
				if srcIdx < len(lines) {
					srcIdx++
				}
			} else if op == '+' {
				result = append(result, content)
			}

			i++
		}
	}

	if srcIdx < len(lines) {
		result = append(result, lines[srcIdx:]...)
	}

	return strings.Join(result, "\n"), nil
}
