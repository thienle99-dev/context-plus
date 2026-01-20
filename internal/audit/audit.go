package audit

import (
	"encoding/json"
	"os"
	"time"

	"github.com/context-plus/server/internal/logger"
)

type AuditEntry struct {
	Timestamp time.Time   `json:"timestamp"`
	ProjectID string      `json:"project_id"`
	Operation string      `json:"operation"`
	User      string      `json:"user,omitempty"` // Could be machine name or derived
	Details   interface{} `json:"details,omitempty"`
}

var logFile *os.File

func Init(logPath string) error {
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	logFile = f
	return nil
}

func Log(projectID, op string, details interface{}) {
	entry := AuditEntry{
		Timestamp: time.Now(),
		ProjectID: projectID,
		Operation: op,
		// User: os.Getenv("USER"), // Optional
		Details: details,
	}

	// 1. Log to structured logger
	logger.Info("Audit Log", map[string]interface{}{
		"project_id": projectID,
		"operation":  op,
		"details":    details,
	})

	// 2. Log to dedicated audit file (append line)
	if logFile != nil {
		bytes, _ := json.Marshal(entry)
		logFile.Write(bytes)
		logFile.Write([]byte("\n"))
	}
}
