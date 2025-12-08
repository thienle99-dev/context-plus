package tools

import (
	"context"
	"encoding/json"
	"fmt"
	stdOs "os"

	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/fs"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type Handler struct {
	Manager  *workspace.Manager
	Embedder embeddings.Embedder
}

func NewHandler(m *workspace.Manager) *Handler {
	return &Handler{Manager: m}
}

// RegisterTools registers all tools with the server
func (h *Handler) RegisterTools(s *mcp.Server) {
	s.AddTool(h.initIndexTool(), h.HandleInitIndex)
	s.AddTool(h.listFilesTool(), h.HandleListFiles)
	s.AddTool(h.readFileTool(), h.HandleReadFile)
	s.AddTool(h.searchTextTool(), h.HandleSearchText)
	s.AddTool(h.readFileSymbolsTool(), h.HandleReadFileSymbols)
	s.AddTool(h.searchSemanticTool(), h.HandleSearchSemantic)
	// Add others...
}

// Schemas & Handlers

func (h *Handler) initIndexTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "init_index",
		Description: "Initialize project index",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"root_path":  map[string]interface{}{"type": "string"},
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"root_path"},
		},
	}
}

func (h *Handler) HandleInitIndex(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		RootPath  string `json:"root_path"`
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.InitProject(args.RootPath, args.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("init failed: %v", err)
	}

	count, dur, err := p.Indexer.InitIndex(false)
	if err != nil {
		return nil, fmt.Errorf("indexing failed: %v", err)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: fmt.Sprintf("Initialized project %s. Indexed %d files in %d ms", p.ID, count, dur),
			},
		},
	}, nil
}

func (h *Handler) listFilesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "list_files",
		Description: "List files in project",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleListFiles(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	// Format as simple list for now
	out, _ := json.MarshalIndent(files, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) readFileTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_file",
		Description: "Read file content",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "path"},
		},
	}
}

func (h *Handler) HandleReadFile(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	absPath, err := fs.NormalizePath(p.RootPath, args.Path)
	if err != nil {
		return nil, err
	}

	content, err := stdOs.ReadFile(absPath)
	if err != nil {
		return nil, err
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(content),
			},
		},
	}, nil
}

func (h *Handler) searchTextTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_text",
		Description: "Search text chunks",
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

func (h *Handler) HandleSearchText(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	chunks, err := p.Store.SearchChunks(args.Query, 50)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(chunks, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) readFileSymbolsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "read_file_symbols",
		Description: "Get symbols defined in a file",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"path":       map[string]interface{}{"type": "string"},
			},
			"required": []string{"project_id", "path"},
		},
	}
}

func (h *Handler) HandleReadFileSymbols(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Path      string `json:"path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	relPath, err := fs.RelPath(p.RootPath, args.Path)
	if err != nil {
		// try normalizing if absolute provided, assuming args.Path might be absolute or relative
		// Actually store expects relative path usually if indexed that way.
		// Let's try to normalize it.
		absPath, err2 := fs.NormalizePath(p.RootPath, args.Path)
		if err2 == nil {
			relPath, _ = fs.RelPath(p.RootPath, absPath)
		} else {
			// If normalization failed, maybe it's already relative?
			// But existing fs.RelPath tries to match root.
			return nil, err
		}
	}

	// Ensure relPath matches what is in store (no leading slash?)
	// fs.RelPath typically returns cleaned relative path.

	symbols, err := p.Store.GetSymbolsByFile(relPath)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(symbols, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}

func (h *Handler) searchSemanticTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "search_semantic",
		Description: "Search code semantically using embeddings",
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

func (h *Handler) HandleSearchSemantic(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		Query     string `json:"query"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if h.Embedder == nil {
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: "Semantic search is not enabled (no embedder configured).",
				},
			},
			IsError: true,
		}, nil
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	queryVec, err := h.Embedder.Embed(args.Query)
	if err != nil {
		return nil, fmt.Errorf("embedding failed: %v", err)
	}

	results, err := p.Store.SearchCodeEmbeddings(queryVec, 20)
	if err != nil {
		return nil, err
	}

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: string(out),
			},
		},
	}, nil
}
