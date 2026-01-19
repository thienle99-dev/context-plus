package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/git"
	"github.com/context-plus/server/internal/memory"
	"github.com/context-plus/server/internal/store"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) storeMemoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "store_memory",
		Description: "Store a key-value memory",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"key":        map[string]interface{}{"type": "string"},
				"value":      map[string]interface{}{"type": "string"},
				"category":   map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "key", "value"},
		},
	}
}

func (h *Handler) HandleStoreMemory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Key       string `json:"key"`
		Value     string `json:"value"`
		Category  string `json:"category"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	if err := p.Store.SetMemory(args.Key, args.Value, args.Category); err != nil {
		return nil, err
	}

	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Memory stored."}}}, nil
}

func (h *Handler) retrieveMemoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "retrieve_memory",
		Description: "Retrieve a memory by key",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"key":        map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "key"},
		},
	}
}

func (h *Handler) HandleRetrieveMemory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Key       string `json:"key"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	m, err := p.Store.GetMemory(args.Key)
	if err != nil {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Memory not found."}}}, nil
	}

	out, _ := json.MarshalIndent(m, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) searchMemoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_memory",
		Description: "Search memories",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"query":      map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "query"},
		},
	}
}

func (h *Handler) HandleSearchMemory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	res, err := p.Store.SearchMemory(args.Query)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) logDecisionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "log_decision",
		Description: "Log an Architectural Decision Record (ADR)",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id":   map[string]interface{}{"type": "string"},
				"title":        map[string]interface{}{"type": "string"},
				"status":       map[string]interface{}{"type": "string", "description": "Proposed, Accepted, Rejected"},
				"context":      map[string]interface{}{"type": "string"},
				"decision":     map[string]interface{}{"type": "string"},
				"consequences": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "title", "status", "decision"},
		},
	}
}

func (h *Handler) HandleLogDecision(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID    string `json:"project_id"`
		Title        string `json:"title"`
		Status       string `json:"status"`
		Context      string `json:"context"`
		Decision     string `json:"decision"`
		Consequences string `json:"consequences"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	rec := store.DecisionRecord{
		Title:        args.Title,
		Status:       args.Status,
		Context:      args.Context,
		Decision:     args.Decision,
		Consequences: args.Consequences,
		Date:         time.Now().Unix(),
	}

	if err := p.Store.LogDecision(rec); err != nil {
		return nil, err
	}

	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Decision logged."}}}, nil
}

func (h *Handler) getDecisionLogTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_decision_log",
		Description: "Get list of all ADRs",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleGetDecisionLog(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	res, err := p.Store.GetDecisions()
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) searchAdvancedMemoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_advanced_memory",
		Description: "Search advanced agent observations using hybrid (vector + keyword) search",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"query":      map[string]interface{}{"type": "string"},
				"limit":      map[string]interface{}{"type": "integer", "default": 5},
			},
			"required": []string{"project_id", "query"},
		},
	}
}

func (h *Handler) HandleSearchAdvancedMemory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
		Limit     int    `json:"limit"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Limit == 0 {
		args.Limit = 5
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	var queryVec []float32
	if h.Embedder != nil {
		queryVec, _ = h.Embedder.Embed(args.Query)
	}

	res, err := p.Store.SearchObservations(p.RootPath, args.Query, queryVec, args.Limit)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) getProjectTimelineTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_project_timeline",
		Description: "Get the chronological history of agent observations for a session",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"session_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "session_id"},
		},
	}
}

func (h *Handler) HandleGetProjectTimeline(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	res, err := p.Store.GetObservationsBySession(args.SessionID)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(res, "", "  ")
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(out)}}}, nil
}

func (h *Handler) checkpointMemoryTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "checkpoint_memory",
		Description: "Trigger automated ingestion and processing of recent dev activity",
		InputSchema: map[string]interface{}{
			"type": "object",
		},
	}
}

func (h *Handler) HandleCheckpointMemory(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Limit     int    `json:"limit"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Limit == 0 {
		args.Limit = 5
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	gitClient := git.NewGitClient(p.RootPath)
	ingestor := memory.NewIngestor(p.Store, gitClient)

	ai, ok := h.Embedder.(*embeddings.OpenAIEmbedder)
	if !ok {
		return nil, fmt.Errorf("advanced memory requires OpenAI embedder")
	}
	processor := memory.NewProcessor(p.Store, ai)

	commits, err := ingestor.IngestNewCommits(args.ProjectID, args.Limit)
	if err != nil {
		return nil, err
	}

	if len(commits) == 0 {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Everything is up to date."}}}, nil
	}

	sessionID := uuid.New().String()
	p.Store.CreateSession(store.MemorySession{
		ID:          sessionID,
		ProjectPath: p.RootPath,
		SessionName: "Auto-Checkpoint",
	})

	var saved []store.Observation
	for _, commit := range commits {
		diff, _ := ingestor.GetRawCommitMemory(commit.Hash)
		obs, err := p.Store.GetSession(commit.Hash) // Just checking if it exists
		if err == nil && obs != nil {
			continue
		}

		processed, err := processor.ProcessCommit(sessionID, commit, diff)
		if err == nil {
			saved = append(saved, *processed)
		}
	}

	processor.SyncProjectHistory(p.RootPath, saved)

	if len(commits) > 0 {
		p.Store.SetMemory("last_indexed_commit_"+args.ProjectID, commits[0].Hash, "system")
	}

	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "Checkpoint finished."}}}, nil
}
