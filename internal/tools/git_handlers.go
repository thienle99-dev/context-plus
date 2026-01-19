package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/context-plus/server/internal/fs"
	"github.com/context-plus/server/internal/git"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) analyzeGitHistoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "analyze_git_history",
		Description: "Analyze git history to find code churn and hot spots",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"since_days": map[string]interface{}{
					"type":        "integer",
					"description": "Number of days to look back (default: 90)",
					"default":     90,
				},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleAnalyzeGitHistory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		SinceDays int    `json:"since_days"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.SinceDays == 0 {
		args.SinceDays = 90
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	gitClient := git.NewGitClient(p.RootPath)
	if !gitClient.IsGitRepo() {
		return nil, fmt.Errorf("not a git repository: %s", p.RootPath)
	}

	sinceDate := time.Now().AddDate(0, 0, -args.SinceDays)
	hotspots, err := gitClient.AnalyzeHotSpots(sinceDate)
	if err != nil {
		return nil, err
	}

	type Result struct {
		SinceDays    int           `json:"since_days"`
		HotSpotCount int           `json:"hotspot_count"`
		HotSpots     []git.HotSpot `json:"hotspots"`
	}

	result := Result{
		SinceDays:    args.SinceDays,
		HotSpotCount: len(hotspots),
		HotSpots:     hotspots,
	}

	message := fmt.Sprintf("Found %d hot spots in the last %d days", len(hotspots), args.SinceDays)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) getFileBlameTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_file_blame",
		Description: "Get enhanced git blame information with context for a file",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "File path to get blame for",
				},
			},
			"required": []string{"file_path"},
		},
	}
}

func (h *Handler) HandleGetFileBlame(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	gitClient := git.NewGitClient(p.RootPath)
	if !gitClient.IsGitRepo() {
		return nil, fmt.Errorf("not a git repository: %s", p.RootPath)
	}

	// Normalize and get relative path
	absPath, err := fs.NormalizePath(p.RootPath, args.FilePath)
	if err != nil {
		return nil, err
	}
	relPath, err := fs.RelPath(p.RootPath, absPath)
	if err != nil {
		return nil, err
	}

	blame, err := gitClient.GetBlame(relPath)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(blame, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) getCommitImpactTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_commit_impact",
		Description: "Show files affected by a specific commit",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"commit_hash": map[string]interface{}{
					"type":        "string",
					"description": "Git commit hash",
				},
			},
			"required": []string{"commit_hash"},
		},
	}
}

func (h *Handler) HandleGetCommitImpact(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID  string `json:"project_id"`
		CommitHash string `json:"commit_hash"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	gitClient := git.NewGitClient(p.RootPath)
	if !gitClient.IsGitRepo() {
		return nil, fmt.Errorf("not a git repository: %s", p.RootPath)
	}

	impact, err := gitClient.GetCommitImpact(args.CommitHash)
	if err != nil {
		return nil, err
	}

	shortHash := args.CommitHash
	if len(shortHash) > 8 {
		shortHash = shortHash[:8]
	}

	message := fmt.Sprintf("Commit %s affected %d files (%d insertions, %d deletions)",
		shortHash, len(impact.FilesAffected), impact.Insertions, impact.Deletions)

	out, _ := json.MarshalIndent(impact, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) trackCodeOwnershipTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "track_code_ownership",
		Description: "Identify code owners based on git history",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "File path to analyze ownership",
				},
			},
			"required": []string{"file_path"},
		},
	}
}

func (h *Handler) HandleTrackCodeOwnership(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	gitClient := git.NewGitClient(p.RootPath)
	if !gitClient.IsGitRepo() {
		return nil, fmt.Errorf("not a git repository: %s", p.RootPath)
	}

	// Normalize and get relative path
	absPath, err := fs.NormalizePath(p.RootPath, args.FilePath)
	if err != nil {
		return nil, err
	}
	relPath, err := fs.RelPath(p.RootPath, absPath)
	if err != nil {
		return nil, err
	}

	ownership, err := gitClient.TrackCodeOwnership(relPath)
	if err != nil {
		return nil, err
	}

	message := fmt.Sprintf("Primary owner of '%s': %s (%d/%d lines)",
		args.FilePath, ownership.PrimaryOwner,
		ownership.Owners[ownership.PrimaryOwner], ownership.TotalLines)

	out, _ := json.MarshalIndent(ownership, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}
