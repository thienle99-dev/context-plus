package api

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/context-plus/server/internal/audit"
	"github.com/context-plus/server/internal/logger"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status": "ok",
		"time":   time.Now().Format(time.RFC3339),
	}, getReqID(r))
}

func (s *Server) handleTools(w http.ResponseWriter, r *http.Request) {
	if s.tools == nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"tools": []interface{}{},
			"count": 0,
		}, getReqID(r))
		return
	}

	tools := s.tools.GetTools()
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

	search := r.URL.Query().Get("q")
	level := r.URL.Query().Get("level")

	logs := logger.GetLogger().GetRecentLogs(limit * 2) // Fetch more to filter

	// Format logs for JSON
	type FormattedLog struct {
		Timestamp string                 `json:"timestamp"`
		Level     string                 `json:"level"`
		Message   string                 `json:"message"`
		Context   map[string]interface{} `json:"context,omitempty"`
	}

	var formatted []FormattedLog
	levelNames := []string{"DEBUG", "INFO", "WARN", "ERROR"}

	for _, log := range logs {
		lvlName := levelNames[log.Level]

		// Filter by Level
		if level != "" && lvlName != level {
			continue
		}

		// Filter by Search Query
		if search != "" {
			match := false
			if strings.Contains(strings.ToLower(log.Message), strings.ToLower(search)) {
				match = true
			}
			// Search in context
			if !match {
				for _, v := range log.Context {
					if str, ok := v.(string); ok && strings.Contains(strings.ToLower(str), strings.ToLower(search)) {
						match = true
						break
					}
				}
			}
			if !match {
				continue
			}
		}

		formatted = append(formatted, FormattedLog{
			Timestamp: log.Timestamp.Format(time.RFC3339),
			Level:     lvlName,
			Message:   log.Message,
			Context:   log.Context,
		})

		if len(formatted) >= limit {
			break
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(formatted),
		"logs":  formatted,
	}, getReqID(r))
}

func (s *Server) handleAuditLogs(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	limit := 100
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil {
			limit = l
		}
	}

	logs, err := audit.ReadLogs(limit)
	if err != nil {
		http.Error(w, "Failed to read audit logs", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(logs),
		"logs":  logs,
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
