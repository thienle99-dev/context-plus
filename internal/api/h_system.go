package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/context-plus/server/internal/logger"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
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

func (s *Server) handleDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(dashboardHTML))
}

func (s *Server) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	serveWs(s.hub, w, r)
}
