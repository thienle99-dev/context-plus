package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// OperationStatus represents the status of a long-running operation
type OperationStatus struct {
	ID                 string      `json:"id"`
	Type               string      `json:"type"`
	Status             string      `json:"status"` // "running", "completed", "failed"
	Progress           float64     `json:"progress_percent"`
	CurrentStep        string      `json:"current_step"`
	EstimatedRemaining string      `json:"estimated_time_remaining,omitempty"`
	StartTime          time.Time   `json:"start_time"`
	CompletedTime      *time.Time  `json:"completed_time,omitempty"`
	Error              string      `json:"error,omitempty"`
	Result             interface{} `json:"result,omitempty"`
}

// Global operation tracker
var (
	operationsMu sync.RWMutex
	operations   = make(map[string]*OperationStatus)
)

func (h *Handler) getToolStatusTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_tool_status",
		Description: "Track progress of long-running operations like indexing, searches, or batch operations",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"operation_id": map[string]interface{}{
					"type":        "string",
					"description": "ID of the operation to check",
				},
				"project_id": map[string]interface{}{
					"type":        "string",
					"description": "Optional: get all operations for a project",
				},
			},
		},
	}
}

func (h *Handler) HandleGetToolStatus(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	var args struct {
		OperationID string `json:"operation_id"`
		ProjectID   string `json:"project_id"`
	}
	if err := requireArgs(req, &args); err != nil {
		return nil, err
	}

	operationsMu.RLock()
	defer operationsMu.RUnlock()

	if args.OperationID != "" {
		// Get specific operation
		op, ok := operations[args.OperationID]
		if !ok {
			return nil, fmt.Errorf("operation not found: %s", args.OperationID)
		}

		out, _ := json.MarshalIndent(op, "", "  ")
		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(out)},
			},
		}, nil
	}

	// Get all operations (optionally filtered by project)
	var results []*OperationStatus
	for _, op := range operations {
		if args.ProjectID == "" || op.Type == args.ProjectID {
			results = append(results, op)
		}
	}

	out, _ := json.MarshalIndent(map[string]interface{}{
		"operations": results,
		"count":      len(results),
	}, "", "  ")

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

// RegisterOperation creates a new operation tracker
func RegisterOperation(opType string) string {
	id := uuid.New().String()

	operationsMu.Lock()
	defer operationsMu.Unlock()

	operations[id] = &OperationStatus{
		ID:          id,
		Type:        opType,
		Status:      "running",
		Progress:    0,
		CurrentStep: "Initializing",
		StartTime:   time.Now(),
	}

	return id
}

// UpdateOperation updates the status of an operation
func UpdateOperation(id string, progress float64, step string) {
	operationsMu.Lock()
	defer operationsMu.Unlock()

	if op, ok := operations[id]; ok {
		op.Progress = progress
		op.CurrentStep = step

		// Estimate remaining time based on progress
		if progress > 0 && progress < 100 {
			elapsed := time.Since(op.StartTime)
			totalEstimated := time.Duration(float64(elapsed) / (progress / 100))
			remaining := totalEstimated - elapsed
			op.EstimatedRemaining = remaining.Round(time.Second).String()
		}
	}
}

// CompleteOperation marks an operation as completed
func CompleteOperation(id string, result interface{}, err error) {
	operationsMu.Lock()
	defer operationsMu.Unlock()

	if op, ok := operations[id]; ok {
		now := time.Now()
		op.CompletedTime = &now
		op.Progress = 100

		if err != nil {
			op.Status = "failed"
			op.Error = err.Error()
		} else {
			op.Status = "completed"
			op.Result = result
		}
	}
}

// CleanupOldOperations removes completed operations older than the specified duration
func CleanupOldOperations(maxAge time.Duration) {
	operationsMu.Lock()
	defer operationsMu.Unlock()

	cutoff := time.Now().Add(-maxAge)
	for id, op := range operations {
		if op.CompletedTime != nil && op.CompletedTime.Before(cutoff) {
			delete(operations, id)
		}
	}
}
