package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/context-plus/server/internal/core/workspace"
	"github.com/context-plus/server/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
	configFlag := flag.Bool("config", false, "Generate MCP configuration for IDEs")
	flag.Parse()

	if *configFlag {
		exe, err := os.Executable()
		if err != nil {
			log.Fatalf("Failed to get executable path: %v", err)
		}

		// If running with "go run", the executable might be in a temp dir.
		// Ideally we'd want the user to build it first, but for now we'll just use the executable path.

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

	manager, err := workspace.NewManager(dbDir)
	if err != nil {
		log.Fatalf("Failed to init manager: %v", err)
	}

	handler := tools.NewHandler(manager)

	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "context-plus",
			Version: "0.1.0",
		},
		&mcp.ServerOptions{},
	)

	handler.RegisterTools(server)

	// stdio transport
	if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Printf("Server error: %v", err)
	}
}
