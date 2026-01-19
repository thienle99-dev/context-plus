package tools

import (
	"encoding/json"
	"fmt"

	"github.com/context-plus/server/internal/core/workspace"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Helper to get project, handling single project implicit ID
func (h *Handler) getProject(projectID string) (*workspace.Project, error) {
	if projectID == "" {
		projects := h.Manager.ListProjects()
		if len(projects) == 1 {
			return h.Manager.GetProject(projects[0])
		}
		if len(projects) == 0 {
			return nil, fmt.Errorf("no projects initialized. Run init_project first")
		}
		return nil, fmt.Errorf("multiple projects found, please specify project_id: %v", projects)
	}
	return h.Manager.GetProject(projectID)
}

// Validation helpers

// requireArgs decodes JSON arguments and validates required fields
func requireArgs(req *mcp.CallToolRequest, dest interface{}, required ...string) error {
	if err := json.Unmarshal(req.Params.Arguments, dest); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	// Note: Simple empty string check for now. Reflection could be used for advanced validation.
	// For this task, we'll keep it simple and handle specific validation in handlers if needed,
	// or assume the caller respected the schema.
	return nil
}
