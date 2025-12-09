package api

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/context-plus/server/internal/analysis"
	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/fs"
	"github.com/context-plus/server/internal/logger"
)

type Server struct {
	manager *workspace.Manager
	port    int
	hub     *Hub
}

func NewServer(manager *workspace.Manager, port int) *Server {
	return &Server{
		manager: manager,
		port:    port,
		hub:     NewHub(),
	}
}

func (s *Server) GetPort() int {
	return s.port
}

func (s *Server) Start() error {
	go s.hub.Run()

	mux := http.NewServeMux()

	// Serve dashboard UI
	mux.HandleFunc("/", s.handleDashboard)

	// WebSocket
	mux.HandleFunc("/ws", s.handleWebSocket)

	// Health check
	mux.HandleFunc("/health", s.handleHealth)

	// Projects
	mux.HandleFunc("/api/projects", s.handleProjects)
	mux.HandleFunc("/api/projects/", s.handleProjectDetail)

	// Tools
	mux.HandleFunc("/api/tools", s.handleTools)

	// Data endpoints
	mux.HandleFunc("/api/files", s.handleFiles)
	mux.HandleFunc("/api/symbols", s.handleSymbols)
	mux.HandleFunc("/api/metrics", s.handleMetrics)

	// Logs
	mux.HandleFunc("/api/logs", s.handleLogs)

	// Stats
	mux.HandleFunc("/api/stats", s.handleStats)

	// Graph
	mux.HandleFunc("/api/graph", s.handleGraph)

	// Search
	mux.HandleFunc("/api/search", s.handleSearch)

	// Try to start server, auto-increment port if in use
	maxAttempts := 10
	originalPort := s.port

	for attempt := 0; attempt < maxAttempts; attempt++ {
		addr := fmt.Sprintf(":%d", s.port)
		logger.Info("Attempting to start HTTP API server", map[string]interface{}{
			"port":    s.port,
			"attempt": attempt + 1,
		})

		listener, err := net.Listen("tcp", addr)
		if err != nil {
			// Port is in use, try next port
			logger.Warn("Port already in use, trying next port", map[string]interface{}{
				"port": s.port,
			})
			s.port++
			continue
		}

		// Successfully bound to port
		if s.port != originalPort {
			logger.Info("Using alternate port", map[string]interface{}{
				"original_port": originalPort,
				"actual_port":   s.port,
			})
		}

		logger.Info("HTTP API server started successfully", map[string]interface{}{"port": s.port})

		return http.Serve(listener, corsMiddleware(mux))
	}

	return fmt.Errorf("failed to start server after %d attempts (tried ports %d-%d)", maxAttempts, originalPort, s.port-1)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(dashboardHTML))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	})
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	projects := s.manager.ListProjects()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"projects": projects,
		"count":    len(projects),
	})
}

func (s *Server) handleTools(w http.ResponseWriter, r *http.Request) {
	tools := []map[string]string{
		{"name": "init_index", "description": "Initialize and index a project"},
		{"name": "list_files", "description": "List all indexed files"},
		{"name": "read_file", "description": "Read file content"},
		{"name": "read_file_symbols", "description": "Get symbols in a file"},
		{"name": "search_text", "description": "Search text in code"},
		{"name": "search_semantic", "description": "Semantic code search"},
		{"name": "get_call_graph", "description": "Get function call graph"},
		{"name": "get_reverse_call_graph", "description": "Get reverse call graph"},
		{"name": "get_architecture_map", "description": "Get project architecture"},
		{"name": "get_file_history", "description": "Get file change history"},
		{"name": "get_change_log", "description": "Get project changelog"},
		{"name": "get_code_metrics", "description": "Get code metrics"},
	}
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tools": tools,
		"count": len(tools),
	})
}

func (s *Server) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Path[len("/api/projects/"):]
	if projectID == "" {
		http.Error(w, "Project ID required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"id":   project.ID,
		"path": project.RootPath,
	})
}

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		http.Error(w, "project_id required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	files, err := project.Store.ListFiles()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"project_id": projectID,
		"count":      len(files),
		"files":      files,
	})
}

func (s *Server) handleSymbols(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	filePath := r.URL.Query().Get("file_path")

	if projectID == "" {
		http.Error(w, "project_id required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	if filePath == "" {
		// Return all symbols (could be expensive)
		http.Error(w, "file_path required", http.StatusBadRequest)
		return
	}

	symbols, err := project.Store.GetSymbolsByFile(filePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"project_id": projectID,
		"file_path":  filePath,
		"count":      len(symbols),
		"symbols":    symbols,
	})
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		http.Error(w, "project_id required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	files, err := project.Store.ListFiles()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	totalLOC := 0
	totalComplexity := 0
	languageCount := make(map[string]int)

	for _, file := range files {
		totalLOC += file.LOC
		totalComplexity += file.Complexity
		languageCount[file.Language]++
	}

	avgComplexity := 0.0
	if len(files) > 0 {
		avgComplexity = float64(totalComplexity) / float64(len(files))
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"project_id":         projectID,
		"total_files":        len(files),
		"total_loc":          totalLOC,
		"total_complexity":   totalComplexity,
		"average_complexity": avgComplexity,
		"languages":          languageCount,
	})
}

func (s *Server) handleLogs(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	logs := logger.GetLogger().GetRecentLogs(limit)

	// Format logs for JSON
	type FormattedLog struct {
		Timestamp string                 `json:"timestamp"`
		Level     string                 `json:"level"`
		Message   string                 `json:"message"`
		Context   map[string]interface{} `json:"context,omitempty"`
	}

	formatted := make([]FormattedLog, len(logs))
	levelNames := []string{"DEBUG", "INFO", "WARN", "ERROR"}

	for i, log := range logs {
		formatted[i] = FormattedLog{
			Timestamp: log.Timestamp.Format(time.RFC3339),
			Level:     levelNames[log.Level],
			Message:   log.Message,
			Context:   log.Context,
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"count": len(formatted),
		"logs":  formatted,
	})
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	// Overall system stats
	json.NewEncoder(w).Encode(map[string]interface{}{
		"uptime":  time.Since(time.Now()).String(), // Would need to track actual start time
		"version": "0.1.0",
		"status":  "running",
	})
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	query := r.URL.Query().Get("q")
	mode := r.URL.Query().Get("mode") // "text" or "semantic"

	if projectID == "" || query == "" {
		http.Error(w, "project_id and q required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	var results []map[string]interface{}

	if mode == "semantic" {
		qVec, err := project.Indexer.Embed(query)
		if err != nil {
			http.Error(w, fmt.Sprintf("Embedding failed: %v", err), http.StatusInternalServerError)
			return
		}

		chunkVecs, err := project.Store.GetAllChunkVectors()
		if err != nil {
			http.Error(w, fmt.Sprintf("Failed to fetch vectors: %v", err), http.StatusInternalServerError)
			return
		}

		type sc struct {
			ID    int64
			Score float32
		}
		var scores []sc

		for id, v := range chunkVecs {
			// Cosine similarity (assuming normalized vectors)
			if len(v) != len(qVec) {
				continue
			}
			dot := float32(0)
			for i, val := range v {
				dot += val * qVec[i]
			}
			scores = append(scores, sc{id, dot})
		}

		sort.Slice(scores, func(i, j int) bool {
			return scores[i].Score > scores[j].Score // Descending
		})

		top := scores
		if len(top) > 20 {
			top = top[:20]
		}

		for _, item := range top {
			chunk, err := project.Store.GetChunk(item.ID)
			if err == nil {
				results = append(results, map[string]interface{}{
					"type":       "chunk",
					"file_path":  chunk.FilePath,
					"start_line": chunk.StartLine,
					"end_line":   chunk.EndLine,
					"score":      item.Score,
					"text":       chunk.Text,
				})
			}
		}
	} else {
		// Text search
		files, err := project.Store.ListFiles()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Simple text search through file paths and symbols
		for _, file := range files {
			// Search in file path
			if strings.Contains(strings.ToLower(file.Path), strings.ToLower(query)) {
				results = append(results, map[string]interface{}{
					"type": "file",
					"path": file.Path,
					"loc":  file.LOC,
				})
			}

			// Search in symbols
			symbols, _ := project.Store.GetSymbolsByFile(file.Path)
			for _, sym := range symbols {
				if strings.Contains(strings.ToLower(sym.Name), strings.ToLower(query)) || strings.Contains(strings.ToLower(sym.Signature), strings.ToLower(query)) {
					results = append(results, map[string]interface{}{
						"type":      "symbol",
						"name":      sym.Name,
						"kind":      sym.Kind,
						"file_path": sym.FilePath,
						"line":      sym.StartLine,
					})
				}
			}
		}
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"query":   query,
		"mode":    mode,
		"count":   len(results),
		"results": results,
	})
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	serveWs(s.hub, w, r)
}

func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		http.Error(w, "project_id required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	builder := analysis.NewGraphBuilder(project.Store)
	graph, err := builder.GetImportGraph("")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Transform for D3.js
	type Node struct {
		ID    string `json:"id"`
		Label string `json:"label"`
		Type  string `json:"type"`
		Loc   int    `json:"loc,omitempty"`
	}
	type Link struct {
		Source string `json:"source"`
		Target string `json:"target"`
		Value  int    `json:"value"`
	}

	var nodes []Node
	var links []Link
	seenNodes := make(map[string]bool)

	// Add nodes from graph
	for path := range graph.Nodes {
		label := path
		if idx := strings.LastIndex(path, "/"); idx != -1 {
			label = path[idx+1:]
		} else if idx := strings.LastIndex(path, "\\"); idx != -1 {
			label = path[idx+1:]
		}

		nodes = append(nodes, Node{
			ID:    path,
			Label: label,
			Type:  "file",
		})
		seenNodes[path] = true
	}

	// Add edges
	for _, edge := range graph.Edges {
		// Ensure target node exists (might be an external import)
		if !seenNodes[edge.To] {
			label := edge.To
			if idx := strings.LastIndex(edge.To, "/"); idx != -1 {
				label = edge.To[idx+1:]
			}
			nodes = append(nodes, Node{
				ID:    edge.To,
				Label: label,
				Type:  "external",
			})
			seenNodes[edge.To] = true
		}

		links = append(links, Link{
			Source: edge.From,
			Target: edge.To,
			Value:  1,
		})
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"nodes": nodes,
		"links": links,
	})
}

func (s *Server) handleFileContent(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	filePath := r.URL.Query().Get("path")

	if projectID == "" || filePath == "" {
		http.Error(w, "project_id and path required", http.StatusBadRequest)
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	// Normalize and validate path
	absPath, err := fs.NormalizePath(project.RootPath, filePath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Read file content
	content, err := os.ReadFile(absPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"file_path": filePath,
		"content":   string(content),
	})
}
