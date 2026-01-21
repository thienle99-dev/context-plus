package main

import (
	"fmt"
	"os"

	"github.com/context-plus/server/internal/tools"
)

func main() {
	fmt.Println("Generating documentation...")

	// Initialize handler with nil dependencies as we only need tool definitions
	h := &tools.Handler{}

	// Get all tools
	allTools := h.GetTools()

	// Generate .cursorrules
	rules := tools.GenerateCursorRules(allTools)
	if err := os.WriteFile(".cursorrules", []byte(rules), 0644); err != nil {
		fmt.Printf("Error writing .cursorrules: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Generated .cursorrules")

	// Generate TOOLS.md
	md := tools.GenerateToolsMarkdown(allTools)
	if err := os.WriteFile("TOOLS.md", []byte(md), 0644); err != nil {
		fmt.Printf("Error writing TOOLS.md: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Generated TOOLS.md")
}
