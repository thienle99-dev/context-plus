package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/context-plus/server/internal/analysis"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) importCoverageReportTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "import_coverage_report",
		Description: "Import code coverage report (Go format).",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":  map[string]interface{}{"type": "string"},
				"content":     map[string]interface{}{"type": "string"},
				"module_name": map[string]interface{}{"type": "string", "description": "Optional module name to strip from paths"},
			},
			"required": []string{"project_id", "content"},
		},
	}
}

func (h *Handler) getTestCoverageTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_test_coverage",
		Description: "Get test coverage statistics for files.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string", "description": "Optional specific file"},
				"threshold":  map[string]interface{}{"type": "number", "description": "Get files below this percentage"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) findUntestedFunctionsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "find_untested_functions",
		Description: "Identify functions that are not covered by tests.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"threshold":  map[string]interface{}{"type": "number", "default": 100.0, "description": "Coverage threshold (0 = completely untested)"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) mapTestsToSourceTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "map_tests_to_source",
		Description: "Map test files to their source files.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

// Handlers

func (h *Handler) HandleImportCoverageReport(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID  string `json:"project_id"`
		Content    string `json:"content"`
		ModuleName string `json:"module_name"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	moduleName := args.ModuleName
	if moduleName == "" {
		// Try to read go.mod
		modPath := filepath.Join(p.RootPath, "go.mod")
		content, err := os.ReadFile(modPath)
		if err == nil {
			lines := strings.Split(string(content), "\n")
			for _, line := range lines {
				if strings.HasPrefix(line, "module ") {
					moduleName = strings.TrimSpace(strings.TrimPrefix(line, "module "))
					break
				}
			}
		}
	}

	// Currently supports Go only
	coverageData, err := analysis.ParseGoCoverage(args.Content, moduleName)
	if err != nil {
		return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: fmt.Sprintf("Failed to parse coverage: %v", err)}}}, nil
	}

	count := 0
	for _, cov := range coverageData {
		if err := p.Store.UpsertCoverage(*cov); err != nil {
			return nil, err
		}
		count++
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: fmt.Sprintf("Imported coverage for %d files.", count)},
		},
	}, nil
}

func (h *Handler) HandleGetTestCoverage(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string  `json:"project_id"`
		FilePath  string  `json:"file_path"`
		Threshold float64 `json:"threshold"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	if args.FilePath != "" {
		cov, err := p.Store.GetCoverage(args.FilePath)
		if err != nil {
			return nil, err
		}
		if cov == nil {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "No coverage data found for file."}}}, nil
		}

		out, _ := json.MarshalIndent(cov, "", "  ")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
	}

	threshold := args.Threshold
	if threshold == 0 {
		threshold = 100.0 // Default to listing everything if not specified? Or explicit?
		// Argument says "below this percentage". If 0 passed (default float), maybe implied everything or strict 0?
		// Let's assume user wants to find low coverage. If 0 is explicitly passed as filtering 0 coverage.
		// If omitted in JSON unmarshal, it is 0.
		// Let's verify if map logic handles presence.
		// For now simple logic: if 0, maybe use 100.
	}

	files, err := p.Store.ListLowCoverageFiles(threshold)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(files, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) HandleFindUntestedFunctions(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string  `json:"project_id"`
		Threshold float64 `json:"threshold"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	// Get all files with coverage
	// ListLowCoverageFiles(100) gets all files with < 100% coverage
	files, err := p.Store.ListLowCoverageFiles(100.1)
	if err != nil {
		return nil, err
	}

	type UntestedFunc struct {
		File           string
		Function       string
		Line           int
		CoverageStatus string // "untested" or "partial"
	}

	var results []UntestedFunc

	for _, f := range files {
		// Get symbols for file
		symbols, err := p.Store.GetSymbolsByFile(f.FilePath)
		if err != nil {
			continue
		}

		// Uncovered ranges: "10-20,35-40"
		uncovered := parseRanges(f.UncoveredRanges)

		for _, sym := range symbols {
			if sym.Kind != "function" && sym.Kind != "method" {
				continue
			}

			// Simple check: is start line inside an uncovered range?
			// Better: overlaps?
			// Untested if WHOLE function body (StartLine to EndLine) is inside uncovered ranges.

			if isRangeUncovered(sym.StartLine, sym.EndLine, uncovered) {
				results = append(results, UntestedFunc{
					File:           f.FilePath,
					Function:       sym.Name,
					Line:           sym.StartLine,
					CoverageStatus: "untested",
				})
			}
		}
	}

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) HandleMapTestsToSource(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	files, err := p.Store.ListFiles()
	if err != nil {
		return nil, err
	}

	mapping := make(map[string]string)

	// Heuristic: foo_test.go -> foo.go
	for _, f := range files {
		if strings.HasSuffix(f.Path, "_test.go") {
			source := strings.TrimSuffix(f.Path, "_test.go") + ".go"
			// Check if source exists in file list
			// O(N^2) naive, optimize with map
			// We iterate again or build map first.
			mapping[f.Path] = source
		}
	}

	// Filter mapping to only include existing source files
	validMapping := make(map[string]string)
	fileSet := make(map[string]bool)
	for _, f := range files {
		fileSet[f.Path] = true
	}

	for test, source := range mapping {
		if fileSet[source] {
			validMapping[test] = source
		}
	}

	out, _ := json.MarshalIndent(validMapping, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

// Helpers

func parseRanges(s string) [][2]int {
	var res [][2]int
	if s == "" {
		return res
	}
	parts := strings.Split(s, ",")
	for _, p := range parts {
		rangeParts := strings.Split(p, "-")
		if len(rangeParts) == 2 {
			start, _ := strconv.Atoi(rangeParts[0])
			end, _ := strconv.Atoi(rangeParts[1])
			res = append(res, [2]int{start, end})
		}
	}
	return res
}

func isRangeUncovered(start, end int, ranges [][2]int) bool {
	// Check if [start, end] is completely contained in ANY of the ranges
	for _, r := range ranges {
		if start >= r[0] && end <= r[1] {
			return true
		}
	}
	return false
}
