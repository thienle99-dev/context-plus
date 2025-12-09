package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/security"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func (h *Handler) analyzeDependencyVulnerabilitiesTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "analyze_dependency_vulnerabilities",
		Description: "Scan dependencies for known CVEs and security vulnerabilities",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleAnalyzeDependencyVulnerabilities(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	scanner := security.NewDependencyScanner(p.Store, p.RootPath)
	vulnerabilities, err := scanner.AnalyzeDependencyVulnerabilities()
	if err != nil {
		return nil, err
	}

	type Result struct {
		VulnerabilityCount int                      `json:"vulnerability_count"`
		HighSeverity       int                      `json:"high_severity"`
		MediumSeverity     int                      `json:"medium_severity"`
		LowSeverity        int                      `json:"low_severity"`
		Vulnerabilities    []security.Vulnerability `json:"vulnerabilities"`
	}

	high, medium, low := 0, 0, 0
	for _, vuln := range vulnerabilities {
		switch vuln.Severity {
		case "high":
			high++
		case "medium":
			medium++
		case "low":
			low++
		}
	}

	result := Result{
		VulnerabilityCount: len(vulnerabilities),
		HighSeverity:       high,
		MediumSeverity:     medium,
		LowSeverity:        low,
		Vulnerabilities:    vulnerabilities,
	}

	message := fmt.Sprintf("Found %d dependency vulnerabilities (%d high, %d medium, %d low)",
		len(vulnerabilities), high, medium, low)

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}

func (h *Handler) checkLicenseComplianceTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "check_license_compliance",
		Description: "Analyze dependency licenses for compliance and compatibility",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Project identifier",
				},
			},
			"required": []string{"project_id"},
		},
	}
}

func (h *Handler) HandleCheckLicenseCompliance(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		ProjectID string `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	p, err := h.Manager.GetProject(args.ProjectID)
	if err != nil {
		return nil, err
	}

	scanner := security.NewDependencyScanner(p.Store, p.RootPath)
	compliance, err := scanner.CheckLicenseCompliance()
	if err != nil {
		return nil, err
	}

	message := fmt.Sprintf("Analyzed %d dependencies: %d licensed, %d unlicensed (%d high risk, %d medium risk, %d low risk)",
		compliance.TotalDependencies, compliance.LicensedCount, compliance.UnlicensedCount,
		compliance.HighRisk, compliance.MediumRisk, compliance.LowRisk)

	out, _ := json.MarshalIndent(compliance, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{
				Text: message + "\n\n" + string(out),
			},
		},
	}, nil
}
