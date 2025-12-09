package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/context-plus/server/internal/fs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// --- Tool Definitions ---

func (h *Handler) replaceLinesCodeTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "replace_lines_code",
		Description: "Replace a range of lines in a file with new code.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path":  map[string]interface{}{"type": "string"},
				"start_line": map[string]interface{}{"type": "integer", "minimum": 1},
				"end_line":   map[string]interface{}{"type": "integer", "minimum": 1},
				"new_code":   map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "start_line", "end_line", "new_code"},
		},
	}
}

func (h *Handler) insertLinesBeforeTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "insert_lines_before",
		Description: "Insert lines before a specific line number.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{"type": "string"},
				"line":      map[string]interface{}{"type": "integer", "minimum": 1},
				"lines":     map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "line", "lines"},
		},
	}
}

func (h *Handler) insertLinesAfterTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "insert_lines_after",
		Description: "Insert lines after a specific line number.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{"type": "string"},
				"line":      map[string]interface{}{"type": "integer", "minimum": 1},
				"lines":     map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "line", "lines"},
		},
	}
}

func (h *Handler) deleteLinesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "delete_lines",
		Description: "Delete a range of lines from a file.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path":  map[string]interface{}{"type": "string"},
				"start_line": map[string]interface{}{"type": "integer", "minimum": 1},
				"end_line":   map[string]interface{}{"type": "integer", "minimum": 1},
			},
			"required": []string{"file_path", "start_line", "end_line"},
		},
	}
}

func (h *Handler) replaceLineMatchingPatternTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "replace_line_matching_pattern",
		Description: "Replace matches of a regex pattern with a replacement string.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path":   map[string]interface{}{"type": "string"},
				"pattern":     map[string]interface{}{"type": "string"},
				"replacement": map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "pattern", "replacement"},
		},
	}
}

func (h *Handler) deleteLinesMatchingPatternTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "delete_lines_matching_pattern",
		Description: "Delete lines that match a regex pattern.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{"type": "string"},
				"pattern":   map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "pattern"},
		},
	}
}

func (h *Handler) appendLinesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "append_lines",
		Description: "Append lines to the end of a file.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{"type": "string"},
				"lines":     map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "lines"},
		},
	}
}

func (h *Handler) prependLinesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "prepend_lines",
		Description: "Prepend lines to the start of a file.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path": map[string]interface{}{"type": "string"},
				"lines":     map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "lines"},
		},
	}
}

func (h *Handler) surroundLinesWithBlockTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "surround_lines_with_block",
		Description: "Surround a range of lines with code blocks (before and after).",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"file_path":  map[string]interface{}{"type": "string"},
				"start_line": map[string]interface{}{"type": "integer", "minimum": 1},
				"end_line":   map[string]interface{}{"type": "integer", "minimum": 1},
				"before":     map[string]interface{}{"type": "string"},
				"after":      map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "start_line", "end_line", "before", "after"},
		},
	}
}

// --- Handlers ---

func (h *Handler) HandleReplaceLinesCode(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath  string `json:"file_path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
		NewCode   string `json:"new_code"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		if args.StartLine < 1 || args.EndLine > len(lines) || args.StartLine > args.EndLine {
			return nil, fmt.Errorf("invalid line range: %d-%d (file has %d lines)", args.StartLine, args.EndLine, len(lines))
		}

		newLines := strings.Split(args.NewCode, "\n")
		// Join up to start, insert new, join after end
		result := append([]string{}, lines[:args.StartLine-1]...)
		result = append(result, newLines...)

		if args.EndLine < len(lines) {
			result = append(result, lines[args.EndLine:]...)
		}
		return result, nil
	})
}

func (h *Handler) HandleInsertLinesBefore(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
		Line     int    `json:"line"`
		Lines    string `json:"lines"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		if args.Line < 1 || args.Line > len(lines)+1 {
			return nil, fmt.Errorf("invalid line number: %d", args.Line)
		}

		insertLines := strings.Split(args.Lines, "\n")
		idx := args.Line - 1

		result := append([]string{}, lines[:idx]...)
		result = append(result, insertLines...)
		result = append(result, lines[idx:]...)
		return result, nil
	})
}

func (h *Handler) HandleInsertLinesAfter(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
		Line     int    `json:"line"`
		Lines    string `json:"lines"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		if args.Line < 0 || args.Line > len(lines) {
			return nil, fmt.Errorf("invalid line number: %d", args.Line)
		}

		insertLines := strings.Split(args.Lines, "\n")
		idx := args.Line

		if idx > len(lines) {
			idx = len(lines)
		}

		result := append([]string{}, lines[:idx]...)
		result = append(result, insertLines...)
		if idx < len(lines) {
			result = append(result, lines[idx:]...)
		}
		return result, nil
	})
}

func (h *Handler) HandleDeleteLines(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath  string `json:"file_path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		if args.StartLine < 1 || args.EndLine > len(lines) || args.StartLine > args.EndLine {
			return nil, fmt.Errorf("invalid line range")
		}

		result := append([]string{}, lines[:args.StartLine-1]...)
		if args.EndLine < len(lines) {
			result = append(result, lines[args.EndLine:]...)
		}
		return result, nil
	})
}

func (h *Handler) HandleReplaceLineMatchingPattern(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath    string `json:"file_path"`
		Pattern     string `json:"pattern"`
		Replacement string `json:"replacement"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	re, err := regexp.Compile(args.Pattern)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Invalid regex: %v", err)}}}, nil
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		var result []string
		for _, line := range lines {
			result = append(result, re.ReplaceAllString(line, args.Replacement))
		}
		return result, nil
	})
}

func (h *Handler) HandleDeleteLinesMatchingPattern(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
		Pattern  string `json:"pattern"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	re, err := regexp.Compile(args.Pattern)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Invalid regex: %v", err)}}}, nil
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		var result []string
		for _, line := range lines {
			if !re.MatchString(line) {
				result = append(result, line)
			}
		}
		return result, nil
	})
}

func (h *Handler) HandleAppendLines(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
		Lines    string `json:"lines"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		newLines := strings.Split(args.Lines, "\n")
		return append(lines, newLines...), nil
	})
}

func (h *Handler) HandlePrependLines(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath string `json:"file_path"`
		Lines    string `json:"lines"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		newLines := strings.Split(args.Lines, "\n")
		return append(newLines, lines...), nil
	})
}

func (h *Handler) HandleSurroundLinesWithBlock(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath  string `json:"file_path"`
		StartLine int    `json:"start_line"`
		EndLine   int    `json:"end_line"`
		Before    string `json:"before"`
		After     string `json:"after"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
		if args.StartLine < 1 || args.EndLine > len(lines) || args.StartLine > args.EndLine {
			return nil, fmt.Errorf("invalid line range")
		}

		beforeLines := strings.Split(args.Before, "\n")
		afterLines := strings.Split(args.After, "\n")

		idxStart := args.StartLine - 1

		result := append([]string{}, lines[:idxStart]...)
		result = append(result, beforeLines...)
		result = append(result, lines[idxStart:args.EndLine]...)
		result = append(result, afterLines...)
		if args.EndLine < len(lines) {
			result = append(result, lines[args.EndLine:]...)
		}
		return result, nil
	})
}

// Helper
func (h *Handler) modifyFileLines(filePath string, modifier func([]string) ([]string, error)) (*mcp.CallToolResult, error) {
	projects := h.Manager.ListProjects()
	var projectRoot string
	for _, id := range projects {
		p, _ := h.Manager.GetProject(id)
		if strings.HasPrefix(filePath, p.RootPath) {
			projectRoot = p.RootPath
			break
		}
	}

	if projectRoot == "" {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "File code edit is only allowed within active workspaces."}}}, nil
	}

	absPath, err := fs.NormalizePath(projectRoot, filePath)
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
				"file_path":     map[string]interface{}{"type": "string"},
				"patch_content": map[string]interface{}{"type": "string"},
			},
			"required": []string{"file_path", "patch_content"},
		},
	}
}

func (h *Handler) HandleApplyPatch(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		FilePath     string `json:"file_path"`
		PatchContent string `json:"patch_content"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	return h.modifyFileLines(args.FilePath, func(lines []string) ([]string, error) {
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
		FilePath     string `json:"file_path"`
		PatchContent string `json:"patch_content"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	// Read file (duplicated logic from modifyFileLines roughly)
	projects := h.Manager.ListProjects()
	var absPath string
	for _, id := range projects {
		p, _ := h.Manager.GetProject(id)
		if strings.HasPrefix(args.FilePath, p.RootPath) {
			path, err := fs.NormalizePath(p.RootPath, args.FilePath)
			if err == nil {
				absPath = path
				break
			}
		}
	}

	if absPath == "" {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "File not found in active workspaces"}}}, nil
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
			// Not a valid hunk header, maybe just a line starting with @@?
			// Unified diffs require the format.
			// Return error or skip? Better strict.
			return "", fmt.Errorf("invalid hunk header at patch line %d: %s", i+1, line)
		}

		oldStart, _ := strconv.Atoi(matches[1])
		// 1-based start converted to 0-based index
		copyEnd := oldStart - 1

		if copyEnd < srcIdx {
			return "", fmt.Errorf("patch hunks out of order or overlapping at line %d (current %d)", oldStart, srcIdx+1)
		}

		// If copyEnd is beyond EOF, it might be an append? lines length is count.
		// lines[0..len] are indices 0 to len-1.
		// if oldStart = len+1, copyEnd = len. valid.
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

			// If we hit another header-like thing that is not @@ (e.g. diff --git), we stop?
			// But we rely on @@ check above.

			if op == ' ' {
				if srcIdx < len(lines) {
					// We verify match? Strict patching would.
					// Fuzzy: we trust the line number mostly.
					// Let's blindly trust line number for now to avoid "whitespace mismatch" blockers,
					// but still increment srcIdx.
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
			// If char is something else (maybe part of header?), we ignore or error.
			// We treat it as context if space, else ignore?
			// Standard diffs only have ' ', '+', '-', '\'

			i++
		}
	}

	if srcIdx < len(lines) {
		result = append(result, lines[srcIdx:]...)
	}

	return strings.Join(result, "\n"), nil
}
