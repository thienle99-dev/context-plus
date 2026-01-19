package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/context-plus/server/internal/analysis"
	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/fs"
	"github.com/context-plus/server/internal/logger"
	"github.com/google/uuid"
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
	mux.HandleFunc("/api/todos", s.handleTodos)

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

		logger.Info("HTTP API server started successfully", map[string]interface{}{"port": s.port})

		return http.Serve(listener, s.loggingMiddleware(corsMiddleware(mux)))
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

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func (s *Server) loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := uuid.New().String()
		ctx := context.WithValue(r.Context(), "request_id", reqID)

		start := time.Now()
		// Only log API requests to avoid noise
		if strings.HasPrefix(r.URL.Path, "/api") {
			logger.Info("Request started", map[string]interface{}{
				"method":     r.Method,
				"path":       r.URL.Path,
				"request_id": reqID,
			})
		}

		ww := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(ww, r.WithContext(ctx))

		if strings.HasPrefix(r.URL.Path, "/api") {
			logger.Info("Request completed", map[string]interface{}{
				"request_id":  reqID,
				"duration_ms": time.Since(start).Milliseconds(),
				"status":      ww.status,
			})
		}
	})
}

func getReqID(r *http.Request) string {
	if v := r.Context().Value("request_id"); v != nil {
		return v.(string)
	}
	return ""
}

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(dashboardHTML))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	}, getReqID(r))
}

func (s *Server) handleProjects(w http.ResponseWriter, r *http.Request) {
	projects := s.manager.ListProjects()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"projects": projects,
		"count":    len(projects),
	}, getReqID(r))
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
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tools": tools,
		"count": len(tools),
	}, getReqID(r))
}

func (s *Server) handleProjectDetail(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Path[len("/api/projects/"):]
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "Project ID required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"id":   project.ID,
		"path": project.RootPath,
	}, getReqID(r))
}

func (s *Server) handleFiles(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	files, err := project.Store.ListFiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"count":      len(files),
		"files":      files,
	}, getReqID(r))
}

func (s *Server) handleSymbols(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	filePath := r.URL.Query().Get("file_path")

	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	if filePath == "" {
		// Return all symbols (could be expensive)
		writeError(w, http.StatusBadRequest, "file_path required", getReqID(r))
		return
	}

	symbols, err := project.Store.GetSymbolsByFile(filePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"file_path":  filePath,
		"count":      len(symbols),
		"symbols":    symbols,
	}, getReqID(r))
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	files, err := project.Store.ListFiles()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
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

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id":         projectID,
		"total_files":        len(files),
		"total_loc":          totalLOC,
		"total_complexity":   totalComplexity,
		"average_complexity": avgComplexity,
		"languages":          languageCount,
	}, getReqID(r))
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

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(formatted),
		"logs":  formatted,
	}, getReqID(r))
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	// Overall system stats
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"uptime":  time.Since(time.Now()).String(), // Would need to track actual start time
		"version": "0.1.0",
		"status":  "running",
	}, getReqID(r))
}

func (s *Server) handleSearch(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	query := r.URL.Query().Get("q")
	mode := r.URL.Query().Get("mode") // "text" or "semantic"

	if projectID == "" || query == "" {
		writeError(w, http.StatusBadRequest, "project_id and q required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	var results []map[string]interface{}

	if mode == "semantic" {
		qVec, err := project.Indexer.Embed(query)
		if err != nil {
			if strings.Contains(err.Error(), "no embedder") || strings.Contains(err.Error(), "not configured") {
				writeError(w, http.StatusBadRequest, "Semantic search requires OPENAI_API_KEY environment variable.", getReqID(r))
			} else {
				writeError(w, http.StatusInternalServerError, fmt.Sprintf("Embedding failed: %v", err), getReqID(r))
			}
			return
		}

		scoredChunks, err := project.Store.SearchCodeEmbeddings(qVec, 20)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Sprintf("Search failed: %v", err), getReqID(r))
			return
		}

		for _, item := range scoredChunks {
			results = append(results, map[string]interface{}{
				"type":       "chunk",
				"file_path":  item.FilePath,
				"start_line": item.StartLine,
				"end_line":   item.EndLine,
				"score":      item.Score,
				"text":       item.Text,
			})
		}
	} else {
		// Text search
		files, err := project.Store.ListFiles()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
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

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"query":   query,
		"mode":    mode,
		"count":   len(results),
		"results": results,
	}, getReqID(r))
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	serveWs(s.hub, w, r)
}

func (s *Server) handleGraph(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	builder := analysis.NewGraphBuilder(project.Store)
	graph, err := builder.GetImportGraph("")
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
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

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"nodes": nodes,
		"links": links,
	}, getReqID(r))
}

func (s *Server) handleFileContent(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	filePath := r.URL.Query().Get("path")

	if projectID == "" || filePath == "" {
		writeError(w, http.StatusBadRequest, "project_id and path required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	// Normalize and validate path
	absPath, err := fs.NormalizePath(project.RootPath, filePath)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error(), getReqID(r))
		return
	}

	// Read file content
	content, err := os.ReadFile(absPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error(), getReqID(r))
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"file_path": filePath,
		"content":   string(content),
	}, getReqID(r))
}

func (s *Server) handleTodos(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project_id required", getReqID(r))
		return
	}

	project, err := s.manager.GetProject(projectID)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error(), getReqID(r))
		return
	}

	var allTodos []map[string]interface{}

	// Helper to search and append
	searchAndAppend := func(term string, typeStr string) {
		chunks, err := project.Store.SearchChunks(term, 1000)
		if err != nil {
			logger.Error("Search chunks failed", map[string]interface{}{"error": err.Error()})
			return
		}

		for _, chunk := range chunks {
			lines := strings.Split(chunk.Text, "\n")
			for i, line := range lines {
				if strings.Contains(strings.ToUpper(line), term) {
					// Clean up line
					cleanLine := strings.TrimSpace(line)
					allTodos = append(allTodos, map[string]interface{}{
						"type":      typeStr,
						"file":      chunk.FilePath,
						"line":      chunk.StartLine + i,
						"content":   cleanLine,
						"file_path": chunk.FilePath, // Redundant but useful for UI
					})
				}
			}
		}
	}

	searchAndAppend("TODO", "TODO")
	searchAndAppend("FIXME", "FIXME")

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"count":      len(allTodos),
		"todos":      allTodos,
	}, getReqID(r))
}
