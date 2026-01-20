package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/context-plus/server/internal/api"
	"github.com/context-plus/server/internal/audit"
	"github.com/context-plus/server/internal/config"
	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/embeddings"
	"github.com/context-plus/server/internal/logger"
	"github.com/context-plus/server/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	configFlag := flag.Bool("config", false, "Generate MCP configuration for IDEs")
	apiPort := flag.Int("api-port", 8080, "HTTP API server port")
	flag.Parse()

	if *configFlag {
		exe, err := os.Executable()
		if err != nil {
			log.Fatalf("Failed to get executable path: %v", err)
		}

		fmt.Printf(`{
  "mcpServers": {
    "context-plus": {
      "command": "%s",
      "args": []
    }
  }
}
`, exe)
		return
	}

	// Load configuration
	cfg := config.Load()

	log.Println("Starting Context Plus MCP Server...")
	log.Printf("Profile: %s, Version: %s", cfg.Profile, cfg.Version)

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	dbDir := cfg.DBDir
	if dbDir == "" {
		dbDir = filepath.Join(home, ".context-plus", "dbs")
	}

	logDir := cfg.LogDir
	if logDir == "" {
		logDir = filepath.Join(home, ".context-plus", "logs")
	}

	// Initialize logger
	if err := logger.InitLogger(logDir, 1000); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	defer logger.GetLogger().Close()

	// Initialize Audit Logger
	if err := audit.Init(filepath.Join(logDir, "audit.jsonl")); err != nil {
		logger.Error("Failed to init audit logger", map[string]interface{}{"error": err.Error()})
	}

	logger.Info("Starting Context Plus", map[string]interface{}{
		"version":  cfg.Version,
		"profile":  cfg.Profile,
		"api_port": *apiPort,
	})

	manager, err := workspace.NewManager(dbDir)
	if err != nil {
		logger.Error("Failed to init manager", map[string]interface{}{"error": err.Error()})
		log.Fatalf("Failed to init manager: %v", err)
	}

	handler := tools.NewHandler(manager)

	// Global embedder for the handler
	if cfg.EnableEmbeddings {
		apiKey := os.Getenv("OPENAI_API_KEY")
		if apiKey != "" {
			handler.Embedder = embeddings.NewOpenAIEmbedder(apiKey)
		}
	}

	// Start HTTP API server in background (if enabled)
	var apiServer *api.Server
	if cfg.EnableDashboard {
		apiServer = api.NewServer(manager, handler, *apiPort)
		go func() {
			logger.Info("Starting HTTP API server", map[string]interface{}{"port": *apiPort})
			if err := apiServer.Start(); err != nil {
				logger.Error("HTTP API server error", map[string]interface{}{"error": err.Error()})
			}
		}()
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logger.Info("Received shutdown signal", map[string]interface{}{"signal": sig.String()})

		// Trigger graceful shutdown
		cancel()

		// Give processes time to clean up
		time.Sleep(2 * time.Second)

		// Force exit if still running
		os.Exit(0)
	}()

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "context-plus",
			Version: cfg.Version,
		},
		&mcp.ServerOptions{},
	)

	handler.RegisterTools(server)

	logger.Info("Starting MCP server")

	// Run MCP server with context
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		if err != context.Canceled {
			logger.Error("MCP server execution failed", map[string]interface{}{"error": err.Error()})
			fmt.Fprintf(os.Stderr, "MCP Server Error: %v\n", err)
		}
	}

	// Graceful shutdown
	logger.Info("Shutting down gracefully...")

	// Close manager and all projects
	if err := manager.Close(); err != nil {
		logger.Error("Error closing manager", map[string]interface{}{"error": err.Error()})
	}

	logger.Info("Shutdown complete")
}
