package tools

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"

	"github.com/context-plus/server/internal/optimization"
	"github.com/context-plus/server/internal/store"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// FileDiscoveryResult represents a discovered file with relevance info
type FileDiscoveryResult struct {
	FilePath       string  `json:"file_path"`
	RelevanceScore float64 `json:"relevance_score"`
	Reason         string  `json:"reason"`
	Language       string  `json:"language"`
	LOC            int     `json:"loc"`
	LastModified   int64   `json:"last_modified,omitempty"`
}

// OperationCostEstimate represents the estimated cost of an operation
type OperationCostEstimate struct {
	Tool              string  `json:"tool"`
	EstimatedTokens   int     `json:"estimated_tokens"`
	EstimatedTimeMs   int64   `json:"estimated_time_ms"`
	ComplexityScore   float64 `json:"complexity_score"`
	Recommendation    string  `json:"recommendation"`
	FilesAffected     int     `json:"files_affected,omitempty"`
	SuggestedMaxFiles int     `json:"suggested_max_files,omitempty"`
}

func (h *Handler) smartFileDiscoveryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "smart_file_discovery",
		Description: "Intelligently discover files relevant to a query without reading the entire codebase. Returns ranked files with relevance scores.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"query": map[string]interface{}{
					"type":        "string",
					"description": "Query describing what you're looking for (e.g., 'authentication logic', 'database models')",
				},
				"max_files": map[string]interface{}{
					"type":        "integer",
					"description": "Maximum number of files to return (default: 10)",
					"default":     10,
				},
				"file_types": map[string]interface{}{
					"type":        "array",
					"items":       map[string]interface{}{"type": "string"},
					"description": "Optional filter by file extensions (e.g., ['.go', '.ts'])",
				},
				"include_reasons": map[string]interface{}{
					"type":        "boolean",
					"description": "Include detailed reasons for each file's relevance (default: true)",
					"default":     true,
				},
			},
			"required": []string{"query"},
		},
	}
}

func (h *Handler) HandleSmartFileDiscovery(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID      string   `json:"project_id"`
		Query          string   `json:"query"`
		MaxFiles       int      `json:"max_files"`
		FileTypes      []string `json:"file_types"`
		IncludeReasons bool     `json:"include_reasons"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	if args.MaxFiles == 0 {
		args.MaxFiles = 10
	}
	if args.MaxFiles > 50 {
		args.MaxFiles = 50 // Cap at 50
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	// Get all indexed files
	files, err := p.Store.ListFiles(ctx)
	if err != nil {
		return nil, err
	}

	// Filter by file types if specified
	if len(args.FileTypes) > 0 {
		var filtered []store.FileMeta
		for _, f := range files {
			ext := filepath.Ext(f.Path)
			for _, t := range args.FileTypes {
				if ext == t || "."+f.Language == t {
					filtered = append(filtered, f)
					break
				}
			}
		}
		files = filtered
	}

	// Score files based on relevance
	results := h.scoreFilesForDiscovery(ctx, p.Store, files, args.Query, args.IncludeReasons)

	// Sort by relevance score (descending)
	sort.Slice(results, func(i, j int) bool {
		return results[i].RelevanceScore > results[j].RelevanceScore
	})

	// Limit results
	if len(results) > args.MaxFiles {
		results = results[:args.MaxFiles]
	}

	out, _ := json.MarshalIndent(map[string]interface{}{
		"query":        args.Query,
		"files_found":  len(results),
		"total_files":  len(files),
		"files":        results,
		"search_scope": args.FileTypes,
	}, "", "  ")

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) scoreFilesForDiscovery(ctx context.Context, s *store.Store, files []store.FileMeta, query string, includeReasons bool) []FileDiscoveryResult {
	queryLower := strings.ToLower(query)
	queryTerms := strings.Fields(queryLower)
	var results []FileDiscoveryResult

	// Define common keyword patterns for scoring
	patterns := map[string][]string{
		"authentication": {"auth", "login", "jwt", "token", "session", "password", "credential"},
		"database":       {"db", "store", "model", "repository", "query", "sql", "migration"},
		"api":            {"handler", "route", "endpoint", "controller", "api", "rest", "graphql"},
		"test":           {"test", "spec", "mock", "fixture"},
		"config":         {"config", "settings", "env", "option"},
		"security":       {"security", "scan", "audit", "vulnerability", "secret"},
		"ui":             {"component", "view", "page", "style", "css", "html"},
	}

	for _, f := range files {
		score := 0.0
		var reasons []string
		pathLower := strings.ToLower(f.Path)
		fileName := strings.ToLower(filepath.Base(f.Path))

		// 1. Direct filename match (highest weight)
		for _, term := range queryTerms {
			if strings.Contains(fileName, term) {
				score += 0.4
				if includeReasons {
					reasons = append(reasons, "Filename contains '"+term+"'")
				}
			}
		}

		// 2. Path contains query terms
		for _, term := range queryTerms {
			if strings.Contains(pathLower, term) && !strings.Contains(fileName, term) {
				score += 0.2
				if includeReasons {
					reasons = append(reasons, "Path contains '"+term+"'")
				}
			}
		}

		// 3. Pattern matching
		for category, keywords := range patterns {
			if strings.Contains(queryLower, category) {
				for _, keyword := range keywords {
					if strings.Contains(pathLower, keyword) {
						score += 0.15
						if includeReasons {
							reasons = append(reasons, "Related to "+category+" ("+keyword+")")
						}
						break
					}
				}
			}
		}

		// 4. Language relevance (if query mentions language)
		langMap := map[string]string{
			"go":         "go",
			"golang":     "go",
			"typescript": "ts",
			"javascript": "js",
			"python":     "py",
			"react":      "tsx",
		}
		for queryLang, ext := range langMap {
			if strings.Contains(queryLower, queryLang) && f.Language == ext {
				score += 0.1
				if includeReasons {
					reasons = append(reasons, "Matches language: "+queryLang)
				}
			}
		}

		// 5. File importance heuristics
		importantFiles := []string{"main", "index", "app", "server", "handler", "service", "model", "types"}
		for _, imp := range importantFiles {
			if strings.Contains(fileName, imp) {
				score += 0.05
				if includeReasons && len(reasons) == 0 {
					reasons = append(reasons, "Core file: "+imp)
				}
				break
			}
		}

		// 6. Complexity/size consideration (more code = potentially more relevant)
		if f.LOC > 100 {
			score += 0.05
		}
		if f.LOC > 300 {
			score += 0.05
		}

		// Only include files with some relevance
		if score > 0.1 {
			reason := "General match"
			if len(reasons) > 0 {
				reason = strings.Join(reasons, "; ")
			}
			results = append(results, FileDiscoveryResult{
				FilePath:       f.Path,
				RelevanceScore: score,
				Reason:         reason,
				Language:       f.Language,
				LOC:            f.LOC,
				LastModified:   f.ModTime,
			})
		}
	}

	return results
}

func (h *Handler) estimateOperationCostTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "estimate_operation_cost",
		Description: "Estimate token cost and execution time for an operation before running it. Helps decide whether to proceed or adjust scope.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"tool": map[string]interface{}{
					"type":        "string",
					"description": "Tool name to estimate cost for",
				},
				"args": map[string]interface{}{
					"type":        "object",
					"description": "Arguments that would be passed to the tool",
				},
			},
			"required": []string{"tool"},
		},
	}
}

func (h *Handler) HandleEstimateOperationCost(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string                 `json:"project_id"`
		Tool      string                 `json:"tool"`
		Args      map[string]interface{} `json:"args"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	estimate := h.calculateOperationCost(ctx, p.Store, args.Tool, args.Args)

	out, _ := json.MarshalIndent(estimate, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) calculateOperationCost(ctx context.Context, s *store.Store, tool string, toolArgs map[string]interface{}) OperationCostEstimate {
	// Get codebase stats for estimation
	files, _ := s.ListFiles(ctx)
	totalFiles := len(files)
	totalLOC := 0
	for _, f := range files {
		totalLOC += f.LOC
	}

	tokenizer := optimization.NewTokenizer("go")
	estimate := OperationCostEstimate{
		Tool: tool,
	}

	// Cost estimation based on tool type
	switch tool {
	case "search_code":
		// Search is relatively cheap
		estimate.EstimatedTokens = min(totalLOC/10, 5000)
		estimate.EstimatedTimeMs = int64(totalFiles * 2) // ~2ms per file
		estimate.ComplexityScore = 0.3
		estimate.Recommendation = "Low cost operation. Safe to proceed."

	case "get_relevant_context", "optimize_context_for_query":
		maxTokens := 5000
		if mt, ok := toolArgs["max_tokens"].(float64); ok {
			maxTokens = int(mt)
		}
		estimate.EstimatedTokens = maxTokens
		estimate.EstimatedTimeMs = int64(totalFiles*5 + maxTokens/10)
		estimate.ComplexityScore = 0.5
		estimate.FilesAffected = min(totalFiles, 50)
		estimate.Recommendation = "Moderate cost. Consider setting max_tokens if processing large codebase."

	case "summarize_codebase":
		estimate.EstimatedTokens = min(totalLOC/5, 10000)
		estimate.EstimatedTimeMs = int64(totalFiles * 10)
		estimate.ComplexityScore = 0.7
		estimate.FilesAffected = totalFiles
		if totalFiles > 200 {
			estimate.Recommendation = "High cost for large codebase. Consider using get_architecture_map for overview instead."
			estimate.SuggestedMaxFiles = 100
		} else {
			estimate.Recommendation = "Reasonable cost. Proceed."
		}

	case "find_similar_code", "get_clone_groups":
		// O(n^2) comparison
		estimate.EstimatedTokens = totalLOC / 3
		estimate.EstimatedTimeMs = int64(totalFiles * totalFiles / 10)
		estimate.ComplexityScore = 0.8
		estimate.FilesAffected = totalFiles
		if totalFiles > 100 {
			estimate.Recommendation = "High cost (O(n²) comparison). Consider limiting scope with file_paths parameter."
			estimate.SuggestedMaxFiles = 50
		} else {
			estimate.Recommendation = "Acceptable cost. Proceed."
		}

	case "analyze_git_history":
		estimate.EstimatedTokens = 2000
		estimate.EstimatedTimeMs = 5000 // Git operations are I/O bound
		estimate.ComplexityScore = 0.4
		estimate.Recommendation = "Moderate cost (I/O bound). Safe to proceed."

	case "get_call_graph", "get_import_graph":
		estimate.EstimatedTokens = totalLOC / 4
		estimate.EstimatedTimeMs = int64(totalFiles * 15)
		estimate.ComplexityScore = 0.6
		estimate.FilesAffected = totalFiles
		estimate.Recommendation = "Moderate cost. Output may be large for big codebases."

	case "scan_code", "detect_hardcoded_secrets":
		estimate.EstimatedTokens = totalLOC / 8
		estimate.EstimatedTimeMs = int64(totalFiles * 8)
		estimate.ComplexityScore = 0.5
		estimate.FilesAffected = totalFiles
		estimate.Recommendation = "Moderate cost. Safe to proceed."

	case "read_multiple_files":
		fileCount := 5
		if paths, ok := toolArgs["file_paths"].([]interface{}); ok {
			fileCount = len(paths)
		}
		avgLOC := totalLOC / max(totalFiles, 1)
		estimate.EstimatedTokens = tokenizer.EstimateTokens(strings.Repeat("x", avgLOC*fileCount*50)).TokenCount
		estimate.EstimatedTimeMs = int64(fileCount * 10)
		estimate.ComplexityScore = 0.2
		estimate.FilesAffected = fileCount
		estimate.Recommendation = "Low cost. Safe to proceed."

	case "batch_execute_tools":
		// Depends on contained tools
		estimate.EstimatedTokens = 5000
		estimate.EstimatedTimeMs = 10000
		estimate.ComplexityScore = 0.7
		estimate.Recommendation = "Cost depends on batch contents. Use estimate_operation_cost on individual tools first."

	default:
		// Default estimation
		estimate.EstimatedTokens = 1000
		estimate.EstimatedTimeMs = int64(totalFiles * 5)
		estimate.ComplexityScore = 0.5
		estimate.Recommendation = "Unknown tool. Estimate may be inaccurate."
	}

	return estimate
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// Helper: register discovery tools
func (h *Handler) registerDiscoveryTools(s ToolRegistrar) {
	s.AddTool(h.smartFileDiscoveryTool(), h.HandleSmartFileDiscovery)
	s.AddTool(h.estimateOperationCostTool(), h.HandleEstimateOperationCost)
}
