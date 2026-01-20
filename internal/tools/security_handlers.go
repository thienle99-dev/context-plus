package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/security"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) scanCodeTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "scan_code",
		Description: "Scan code for various vulnerabilities and issues",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{"type": "string"},
				"file_path":  map[string]interface{}{"type": "string", "description": "Optional file path to scan"},
				"type": map[string]interface{}{
					"type":        "string",
					"enum":        []string{"security", "secrets", "sql_injection", "dependencies", "licenses"},
					"description": "Type of scan to perform (default: security)",
					"default":     "security",
				},
			},
			"required": []string{},
		},
	}
}

func (h *Handler) HandleScanCode(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
		Type      string `json:"type"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	if args.Type == "" {
		args.Type = "security"
	}

	p, err := h.getProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	var results interface{}
	var message string

	switch args.Type {
	case "secrets":
		scanner := security.NewScanner(p.Store)
		secrets, err := scanner.DetectHardcodedSecrets(ctx, args.FilePath)
		if err != nil {
			return nil, err
		}
		results = secrets
		message = fmt.Sprintf("Found %d potential hardcoded secrets", len(secrets))

	case "sql_injection":
		scanner := security.NewScanner(p.Store)
		risks, err := scanner.CheckSQLInjection(ctx, args.FilePath)
		if err != nil {
			return nil, err
		}
		results = risks
		message = fmt.Sprintf("Found %d potential SQL injection risks", len(risks))

	case "dependencies":
		scanner := security.NewDependencyScanner(p.Store, p.RootPath)
		vulns, err := scanner.AnalyzeDependencyVulnerabilities(ctx)
		if err != nil {
			return nil, err
		}
		results = vulns
		message = fmt.Sprintf("Found %d dependency vulnerabilities", len(vulns))

	case "licenses":
		scanner := security.NewDependencyScanner(p.Store, p.RootPath)
		compliance, err := scanner.CheckLicenseCompliance(ctx)
		if err != nil {
			return nil, err
		}
		results = compliance
		message = fmt.Sprintf("Analyzed %d dependencies for license compliance", compliance.TotalDependencies)

	default: // "security"
		scanner := security.NewScanner(p.Store)
		issues, err := scanner.ScanSecurityIssues(ctx, args.FilePath)
		if err != nil {
			return nil, err
		}
		results = issues
		message = fmt.Sprintf("Found %d general security issues", len(issues))
	}

	out, _ := json.MarshalIndent(results, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: message + "\n\n" + string(out)},
		},
	}, nil
}

func (h *Handler) detectHardcodedSecretsTool() *mcp.Tool {
	t := h.scanCodeTool()
	t.Name = "detect_hardcoded_secrets"
	t.Description = "Detect potential hardcoded secrets"
	return t
}

func (h *Handler) HandleDetectHardcodedSecrets(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.handleSpecificScan(ctx, req, "secrets")
}

func (h *Handler) checkSQLInjectionTool() *mcp.Tool {
	t := h.scanCodeTool()
	t.Name = "check_sql_injection"
	t.Description = "Check for SQL injection vulnerabilities"
	return t
}

func (h *Handler) HandleCheckSQLInjection(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.handleSpecificScan(ctx, req, "sql_injection")
}

func (h *Handler) analyzeDependencyVulnerabilitiesTool() *mcp.Tool {
	t := h.scanCodeTool()
	t.Name = "analyze_dependency_vulnerabilities"
	t.Description = "Analyze dependencies for known vulnerabilities"
	return t
}

func (h *Handler) HandleAnalyzeDependencyVulnerabilities(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.handleSpecificScan(ctx, req, "dependencies")
}

func (h *Handler) checkLicenseComplianceTool() *mcp.Tool {
	t := h.scanCodeTool()
	t.Name = "check_license_compliance"
	t.Description = "Check license compliance of dependencies"
	return t
}

func (h *Handler) HandleCheckLicenseCompliance(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	return h.handleSpecificScan(ctx, req, "licenses")
}

func (h *Handler) handleSpecificScan(ctx context.Context, req *mcp.CallToolRequest, scanType string) (*mcp.CallToolResult, error) {
	// Inject type argument
	var args map[string]interface{}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}
	args["type"] = scanType
	newArgs, _ := json.Marshal(args)
	req.Params.Arguments = newArgs
	return h.HandleScanCode(ctx, req)
}
