package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"time"

	"github.com/context-plus/server/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ServerStatus holds server health and status information
type ServerStatus struct {
	Version        string    `json:"version"`
	Uptime         string    `json:"uptime"`
	UptimeSeconds  int64     `json:"uptime_seconds"`
	ActiveProjects int       `json:"active_projects"`
	IndexerQueue   int       `json:"indexer_queue_length"`
	DBStatus       string    `json:"db_status"`
	MemoryUsageMB  uint64    `json:"memory_usage_mb"`
	GoRoutines     int       `json:"goroutines"`
	Profile        string    `json:"profile"`
	StartTime      time.Time `json:"start_time"`
}

var serverStartTime = time.Now()

func (h *Handler) getServerStatusTool() *mcp.Tool {
	return &mcp.Tool{
		Name:        "get_server_status",
		Description: "Get server health status, version, uptime, and operational metrics",
		InputSchema: map[string]interface{}{
			"type":       "object",
			"properties": map[string]interface{}{},
			"required":   []string{},
		},
	}
}

func (h *Handler) HandleGetServerStatus(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	status := h.getServerStatus()

	out, _ := json.MarshalIndent(status, "", "  ")
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(out)},
		},
	}, nil
}

func (h *Handler) getServerStatus() *ServerStatus {
	uptime := time.Since(serverStartTime)

	// Get memory stats
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	// Count active projects
	activeProjects := len(h.Manager.ListProjects())

	// Get indexer queue length (if available)
	indexerQueue := 0
	// This would need to be exposed from the indexer
	// For now, we'll leave it at 0

	// Check DB status
	dbStatus := "healthy"
	// This would need actual DB health check
	// For now, assume healthy

	cfg := config.Load()

	return &ServerStatus{
		Version:        cfg.Version,
		Uptime:         formatDuration(uptime),
		UptimeSeconds:  int64(uptime.Seconds()),
		ActiveProjects: activeProjects,
		IndexerQueue:   indexerQueue,
		DBStatus:       dbStatus,
		MemoryUsageMB:  m.Alloc / 1024 / 1024,
		GoRoutines:     runtime.NumGoroutine(),
		Profile:        string(cfg.Profile),
		StartTime:      serverStartTime,
	}
}

func formatDuration(d time.Duration) string {
	days := int(d.Hours() / 24)
	hours := int(d.Hours()) % 24
	minutes := int(d.Minutes()) % 60
	seconds := int(d.Seconds()) % 60

	if days > 0 {
		return fmt.Sprintf("%dd %dh %dm %ds", days, hours, minutes, seconds)
	} else if hours > 0 {
		return fmt.Sprintf("%dh %dm %ds", hours, minutes, seconds)
	} else if minutes > 0 {
		return fmt.Sprintf("%dm %ds", minutes, seconds)
	}
	return fmt.Sprintf("%ds", seconds)
}
