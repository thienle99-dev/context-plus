package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/security"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) scanSecurityIssuesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "scan_security_issues",
		Description: "Detect common security vulnerabilities in code",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "Optional file path to scan (scans all files if not provided)",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleScanSecurityIssues(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	scanner := security.NewScanner(p.Store)
	issues, err := scanner.ScanSecurityIssues(args.FilePath)
	if err != nil {
		return nil, err
	}

	type Result struct {
		IssueCount     int                      `json:"issue_count"`
		HighSeverity   int                      `json:"high_severity"`
		MediumSeverity int                      `json:"medium_severity"`
		LowSeverity    int                      `json:"low_severity"`
		Issues         []security.SecurityIssue `json:"issues"`
	}

	high, medium, low := 0, 0, 0
	for _, issue := range issues {
		switch issue.Severity {
		case "high":
			high++
		case "medium":
			medium++
		case "low":
			low++
		}
	}

	result := Result{
		IssueCount:     len(issues),
		HighSeverity:   high,
		MediumSeverity: medium,
		LowSeverity:    low,
		Issues:         issues,
	}

	message := fmt.Sprintf("Found %d security issues (%d high, %d medium, %d low)",
		len(issues), high, medium, low)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) detectHardcodedSecretsTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "detect_hardcoded_secrets",
		Description: "Find hardcoded API keys, passwords, and other secrets in code",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "Optional file path to scan (scans all files if not provided)",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleDetectHardcodedSecrets(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	scanner := security.NewScanner(p.Store)
	secrets, err := scanner.DetectHardcodedSecrets(args.FilePath)
	if err != nil {
		return nil, err
	}

	type Result struct {
		SecretCount    int                    `json:"secret_count"`
		HighConfidence int                    `json:"high_confidence"`
		Secrets        []security.SecretMatch `json:"secrets"`
	}

	highConf := 0
	for _, secret := range secrets {
		if secret.Confidence == "high" {
			highConf++
		}
	}

	result := Result{
		SecretCount:    len(secrets),
		HighConfidence: highConf,
		Secrets:        secrets,
	}

	message := fmt.Sprintf("Found %d potential hardcoded secrets (%d high confidence)",
		len(secrets), highConf)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) checkSQLInjectionTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "check_sql_injection",
		Description: "Identify potential SQL injection vulnerabilities",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
				"file_path": map[string]interface{}{
					"type":        "string",
					"description": "Optional file path to scan (scans all files if not provided)",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleCheckSQLInjection(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
		FilePath  string `json:"file_path"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	scanner := security.NewScanner(p.Store)
	risks, err := scanner.CheckSQLInjection(args.FilePath)
	if err != nil {
		return nil, err
	}

	type Result struct {
		RiskCount int                         `json:"risk_count"`
		HighRisk  int                         `json:"high_risk"`
		Risks     []security.SQLInjectionRisk `json:"risks"`
	}

	highRisk := 0
	for _, risk := range risks {
		if risk.RiskLevel == "high" {
			highRisk++
		}
	}

	result := Result{
		RiskCount: len(risks),
		HighRisk:  highRisk,
		Risks:     risks,
	}

	message := fmt.Sprintf("Found %d potential SQL injection risks (%d high risk)",
		len(risks), highRisk)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}
