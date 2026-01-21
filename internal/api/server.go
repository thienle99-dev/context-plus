package api

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/logger"
	"github.com/context-plus/server/internal/tools"
	"github.com/google/uuid"
)

// contextKey is an unexported type for context keys to prevent collisions
type contextKey string

// Context keys used by the API server
const (
	requestIDKey contextKey = "request_id"
)

type Server struct {
	manager *workspace.Manager
	tools   *tools.Handler
	port    int
	hub     *Hub
}

func NewServer(manager *workspace.Manager, toolsHandler *tools.Handler, port int) *Server {
	return &Server{
		manager: manager,
		tools:   toolsHandler,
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
	mux.HandleFunc("/api/audit", s.handleAuditLogs)

	// Stats
	mux.HandleFunc("/api/stats", s.handleStats)

	// Graph
	mux.HandleFunc("/api/graph", s.handleGraph)

	// Search
	mux.HandleFunc("/api/search", s.handleSearch)
	mux.HandleFunc("/api/todos", s.handleTodos)

	// Content
	mux.HandleFunc("/api/files/content", s.handleFileContent)

	// Insights
	mux.HandleFunc("/api/insights/summary", s.handleInsightsSummary)
	mux.HandleFunc("/api/insights/security", s.handleSecurityInsights)
	mux.HandleFunc("/api/insights/duplication", s.handleDuplicationInsights)
	mux.HandleFunc("/api/insights/complexity", s.handleComplexityInsights)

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

		// Middleware chain: Recovery -> Logging -> RateLimit -> CORS -> Security -> Handler
		handler := s.recoveryMiddleware(s.loggingMiddleware(s.rateLimitMiddleware(corsMiddleware(s.securityMiddleware(mux)))))
		return http.Serve(listener, handler)
	}

	return fmt.Errorf("failed to start server after %d attempts (tried ports %d-%d)", maxAttempts, originalPort, s.port-1)
}

// getCORSOrigin returns the allowed origin from environment or default
func getCORSOrigin() string {
	origin := os.Getenv("CONTEXT_PLUS_CORS_ORIGIN")
	if origin == "" {
		// Default to localhost in development, restrict in production
		if os.Getenv("CONTEXT_PLUS_ENV") == "production" {
			return "" // No CORS in production by default (must be explicitly set)
		}
		return "*" // Allow all in development
	}
	return origin
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := getCORSOrigin()
		if origin != "" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")
			w.Header().Set("Access-Control-Max-Age", "86400") // Cache preflight for 24 hours
		}

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")

		// API Key check (optional)
		apiKey := os.Getenv("CONTEXT_PLUS_API_KEY")
		if apiKey != "" && strings.HasPrefix(r.URL.Path, "/api") {
			// Check Authorization header or X-API-Key
			reqKey := r.Header.Get("X-API-Key")
			if reqKey == "" {
				auth := r.Header.Get("Authorization")
				if strings.HasPrefix(auth, "Bearer ") {
					reqKey = strings.TrimPrefix(auth, "Bearer ")
				}
			}

			if reqKey != apiKey {
				logger.Warn("Unauthorized access attempt", map[string]interface{}{
					"path": r.URL.Path,
					"ip":   r.RemoteAddr,
				})
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}

func (s *Server) recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("Panic recovered", map[string]interface{}{
					"error": fmt.Sprintf("%v", err),
					"stack": string(debug.Stack()),
					"path":  r.URL.Path,
				})
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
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
		ctx := context.WithValue(r.Context(), requestIDKey, reqID)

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
	if v := r.Context().Value(requestIDKey); v != nil {
		return v.(string)
	}
	return ""
}
