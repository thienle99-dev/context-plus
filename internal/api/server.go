package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/context-plus/server/internal/core/workspace"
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

	// Content
	mux.HandleFunc("/api/files/content", s.handleFileContent)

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
