package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) generateRulesFromToolsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "generate_rules_from_tools",
		Description: "Generate .cursorrules and documentation from available tools",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project ID",
				},
				"output_path": map[string]interface{}{
					"type":        "string",
					"description": "Path to write .cursorrules file (default: project root)",
				},
				"format": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"cursorrules", "markdown", "both"},
					"default":     "both",
					"description": "Output format",
				},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleGenerateRulesFromTools(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID  string `json:"project_id"`
		OutputPath string `json:"output_path"`
		Format     string `json:"format"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Format == "" {
		args.Format = "both"
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	outputPath := args.OutputPath
	if outputPath == "" {
		outputPath = p.RootPath
	}

	// Get all available tools
	tools := h.GetTools()

	var results []string

	// Generate .cursorrules
	if args.Format == "cursorrules" || args.Format == "both" {
		cursorRules := generateCursorRules(tools)
		cursorPath := filepath.Join(outputPath, ".cursorrules")

		if err := os.WriteFile(cursorPath, []byte(cursorRules), 0644); err != nil {
			return nil, ErrInternal(err)
		}
		results = append(results, "Generated: "+cursorPath)
	}

	// Generate markdown documentation
	if args.Format == "markdown" || args.Format == "both" {
		markdown := generateToolsMarkdown(tools)
		mdPath := filepath.Join(outputPath, "TOOLS.md")

		if err := os.WriteFile(mdPath, []byte(markdown), 0644); err != nil {
			return nil, ErrInternal(err)
		}
		results = append(results, "Generated: "+mdPath)
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: strings.Join(results, "\n")},
		},
	}, nil
}

func generateCursorRules(tools []*mcp.Tool) string {
	var sb strings.Builder

	sb.WriteString("# Context Plus MCP Server Rules\n\n")
	sb.WriteString("## Available Tools\n\n")
	sb.WriteString("This project uses Context Plus MCP Server with the following tools:\n\n")

	// Group tools by category
	categories := map[string][]*mcp.Tool{
		"Core":       {},
		"Analysis":   {},
		"Security":   {},
		"Memory":     {},
		"Efficiency": {},
		"LSP":        {},
		"Git":        {},
		"Metrics":    {},
		"Telemetry":  {},
	}

	for _, tool := range tools {
		category := categorizeToolByName(tool.Name)
		categories[category] = append(categories[category], tool)
	}

	for category, categoryTools := range categories {
		if len(categoryTools) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("### %s Tools\n\n", category))
		for _, tool := range categoryTools {
			sb.WriteString(fmt.Sprintf("- **%s**: %s\n", tool.Name, tool.Description))
		}
		sb.WriteString("\n")
	}

	sb.WriteString("## Best Practices\n\n")
	sb.WriteString("1. Always run `init_index` before using other tools\n")
	sb.WriteString("2. Use `get_relevant_context` for focused context retrieval\n")
	sb.WriteString("3. Use `batch_execute_tools` for multiple sequential operations\n")
	sb.WriteString("4. Use `multi_file_operation` for concurrent file operations\n")
	sb.WriteString("5. Check `get_agent_metrics` to monitor tool usage\n\n")

	sb.WriteString("## Common Workflows\n\n")
	sb.WriteString("See docs/E2E_WORKFLOWS.md for detailed workflow examples.\n")

	return sb.String()
}

func generateToolsMarkdown(tools []*mcp.Tool) string {
	var sb strings.Builder

	sb.WriteString("# Context Plus Tools Reference\n\n")
	sb.WriteString("Auto-generated documentation of all available tools.\n\n")
	sb.WriteString("## Table of Contents\n\n")

	// Group tools by category
	categories := map[string][]*mcp.Tool{
		"Core":       {},
		"Analysis":   {},
		"Security":   {},
		"Memory":     {},
		"Efficiency": {},
		"LSP":        {},
		"Git":        {},
		"Metrics":    {},
		"Telemetry":  {},
	}

	for _, tool := range tools {
		category := categorizeToolByName(tool.Name)
		categories[category] = append(categories[category], tool)
	}

	// Table of contents
	for category, categoryTools := range categories {
		if len(categoryTools) == 0 {
			continue
		}
		sb.WriteString(fmt.Sprintf("- [%s Tools](#%s-tools)\n", category, strings.ToLower(category)))
	}
	sb.WriteString("\n")

	// Detailed documentation
	for category, categoryTools := range categories {
		if len(categoryTools) == 0 {
			continue
		}

		sb.WriteString(fmt.Sprintf("## %s Tools\n\n", category))
		for _, tool := range categoryTools {
			sb.WriteString(fmt.Sprintf("### `%s`\n\n", tool.Name))
			sb.WriteString(fmt.Sprintf("**Description**: %s\n\n", tool.Description))

			// Add input schema if available
			if tool.InputSchema != nil {
				sb.WriteString("**Parameters**:\n\n")
				// Type assert InputSchema to map
				if schema, ok := tool.InputSchema.(map[string]interface{}); ok {
					if props, ok := schema["properties"].(map[string]interface{}); ok {
						for name, prop := range props {
							if propMap, ok := prop.(map[string]interface{}); ok {
								propType := propMap["type"]
								propDesc := propMap["description"]
								sb.WriteString(fmt.Sprintf("- `%s` (%v): %v\n", name, propType, propDesc))
							}
						}
					}
				}
				sb.WriteString("\n")
			}
		}
	}

	return sb.String()
}

func categorizeToolByName(name string) string {
	switch {
	case strings.Contains(name, "init") || strings.Contains(name, "read") || strings.Contains(name, "list") || strings.Contains(name, "search_text"):
		return "Core"
	case strings.Contains(name, "security") || strings.Contains(name, "scan") || strings.Contains(name, "secret") || strings.Contains(name, "sql") || strings.Contains(name, "vulnerability") || strings.Contains(name, "license"):
		return "Security"
	case strings.Contains(name, "memory") || strings.Contains(name, "checkpoint") || strings.Contains(name, "decision") || strings.Contains(name, "timeline"):
		return "Memory"
	case strings.Contains(name, "batch") || strings.Contains(name, "workflow") || strings.Contains(name, "multi") || strings.Contains(name, "parallel") || strings.Contains(name, "cache") || strings.Contains(name, "chain"):
		return "Efficiency"
	case strings.Contains(name, "lsp") || strings.Contains(name, "diagnostic") || strings.Contains(name, "hover") || strings.Contains(name, "completion") || strings.Contains(name, "definition"):
		return "LSP"
	case strings.Contains(name, "git") || strings.Contains(name, "blame") || strings.Contains(name, "history") || strings.Contains(name, "commit"):
		return "Git"
	case strings.Contains(name, "metric") || strings.Contains(name, "complexity") || strings.Contains(name, "coverage"):
		return "Metrics"
	case strings.Contains(name, "agent_metrics") || strings.Contains(name, "telemetry"):
		return "Telemetry"
	default:
		return "Analysis"
	}
}
