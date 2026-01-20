package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type WorkflowStep struct {
	ID        string                 `json:"id"`
	Tool      string                 `json:"tool"`
	Args      map[string]interface{} `json:"args"`
	DependsOn []string               `json:"depends_on,omitempty"` // IDs of steps that must complete first
}

type WorkflowResult struct {
	WorkflowID string                 `json:"workflow_id"`
	Status     string                 `json:"status"`
	Results    map[string]interface{} `json:"results"` // Map of StepID -> Result
	Errors     map[string]string      `json:"errors,omitempty"`
	DurationMs int64                  `json:"duration_ms"`
}

func (h *Handler) executeWorkflowTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "execute_workflow",
		Description: "Execute a defined workflow of tool calls with dependencies.",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"steps": map[string]interface{}{
					"type": "array",
					"items": map[string]interface{}{
						"type": "object",
						"properties": map[string]interface{}{
							"id":         map[string]interface{}{"type": "string"},
							"tool":       map[string]interface{}{"type": "string"},
							"args":       map[string]interface{}{"type": "object"},
							"depends_on": map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}},
						},
						"required": []string{"id", "tool", "args"},
					},
				},
				"project_id": map[string]interface{}{"type": "string"},
			},
			"required": []string{"steps"},
		},
	}
}

func (h *Handler) HandleExecuteWorkflow(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		Steps     []WorkflowStep `json:"steps"`
		ProjectID string         `json:"project_id"`
	}
	if err := json.Unmarshal(req.Params.Arguments, &args); err != nil {
		return nil, err
	}

	start := time.Now()
	results := make(map[string]interface{})
	errorsMap := make(map[string]string)

	// Simple sequential execution for MVP (ignoring parallelization complexity for now)
	// Ideally traverse DAG. Here we just execute in order if dependencies met, or fail.
	// Actually, simplified approach: Assume steps are ordered or topological sort if needed.
	// User prompt said: "Workflow Orchestration... with steps and dependencies".

	// Topological sort not implemented for brevity, assuming user provides ordered list or we iterate until done.
	completed := make(map[string]bool)
	remaining := make([]WorkflowStep, len(args.Steps))
	copy(remaining, args.Steps)

	// Max iterations to avoid infinite loop on circular dep or unresolvable
	limit := len(args.Steps) * 2
	iter := 0

	for len(remaining) > 0 && iter < limit {
		iter++
		var nextRound []WorkflowStep
		progressMade := false

		for _, step := range remaining {
			// Check deps
			canRun := true
			for _, depID := range step.DependsOn {
				if !completed[depID] {
					canRun = false
					break
				}
			}

			if canRun {
				// Execute
				// Need to marshal args back to json for callTool (reusing dispatcher logic)
				// Might need `executeToolByName` from batch_handlers.go - exported? No.
				// Refactor: executeToolByName in batch_handlers is unexported but receiving usage here.
				// I should duplicate logic or export it. It's concise enough to duplicate or better yet make a shared helper.
				// For now, I'll assume I can copy the dispatch logic or if batch_handlers.go is in the same package (tools), I can access it if I lowercase it!
				// Wait, `executeToolByName` is `func (h *Handler) executeToolByName(...)`. It is unexported (starts with lowercase).
				// But it's in the same package `tools`. So I CAN access it.

				// Inject project_id if missing in args
				if step.Args["project_id"] == nil && args.ProjectID != "" {
					step.Args["project_id"] = args.ProjectID
				}

				argsJSON, _ := json.Marshal(step.Args)
				toolReq := &mcp.CallToolRequest{}
				toolReq.Params.Arguments = argsJSON

				res, err := h.executeToolByName(ctx, step.Tool, toolReq)
				if err != nil {
					errorsMap[step.ID] = err.Error()
					// Fail fast? Or continue independent? Workflow implies strict success usually.
					// Let's mark as error but continue others? No, deps will block.
				} else {
					results[step.ID] = res
					completed[step.ID] = true
					progressMade = true
				}
			} else {
				nextRound = append(nextRound, step)
			}
		}
		remaining = nextRound
		if !progressMade && len(remaining) > 0 {
			// Cycle or missing dep
			for _, s := range remaining {
				errorsMap[s.ID] = "Dependency not met or cycle detected"
			}
			break
		}
	}

	status := "success"
	if len(errorsMap) > 0 {
		status = "partial_failure"
	}

	result := WorkflowResult{
		WorkflowID: "wf-" + fmt.Sprint(start.Unix()),
		Status:     status,
		Results:    results,
		Errors:     errorsMap,
		DurationMs: time.Since(start).Milliseconds(),
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}
