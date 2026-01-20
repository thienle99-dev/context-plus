package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/context-plus/server/internal/api"
	"github.com/context-plus/server/internal/audit"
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

	log.Println("Starting Context Plus MCP Server...")

	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	dbDir := filepath.Join(home, ".context-plus", "dbs")
	logDir := filepath.Join(home, ".context-plus", "logs")

	// Initialize logger
	if err := logger.InitLogger(logDir, 1000); err != nil {
		log.Fatalf("Failed to init logger: %v", err)
	}
	defer logger.GetLogger().Close()

	// Initialize Audit Logger
	if err := audit.Init(filepath.Join(logDir, "audit.jsonl")); err != nil {
		logger.Error("Failed to init audit logger", map[string]interface{}{"error": err.Error()})
		// Non-fatal, but worth warning
	}

	logger.Info("Starting Context Plus", map[string]interface{}{
		"version":  "0.1.0",
		"api_port": *apiPort,
	})

	manager, err := workspace.NewManager(dbDir)
	if err != nil {
		logger.Error("Failed to init manager", map[string]interface{}{"error": err.Error()})
		log.Fatalf("Failed to init manager: %v", err)
	}

	handler := tools.NewHandler(manager)

	// Global embedder for the handler
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey != "" {
		handler.Embedder = embeddings.NewOpenAIEmbedder(apiKey)
	}

	// Start HTTP API server in background
	apiServer := api.NewServer(manager, handler, *apiPort)
	go func() {
		logger.Info("Starting HTTP API server", map[string]interface{}{"port": *apiPort})
		if err := apiServer.Start(); err != nil {
			logger.Error("HTTP API server error", map[string]interface{}{"error": err.Error()})
			log.Printf("HTTP API server error: %v", err)
		}
	}()

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "context-plus",
			Version: "0.1.0",
		},
		&mcp.ServerOptions{},
	)

	handler.RegisterTools(server)

	logger.Info("Starting MCP server")
	// stdio transport
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		logger.Error("MCP server execution failed", map[string]interface{}{"error": err.Error()})
		fmt.Fprintf(os.Stderr, "MCP Server Error: %v\n", err)
	}
}
