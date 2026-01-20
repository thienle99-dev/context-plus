package audit

import (
	"encoding/json"
	"os"
	"sync"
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

var (
	logFile *os.File
	logPath string
	mu      sync.Mutex
)

func Init(path string) error {
	mu.Lock()
	defer mu.Unlock()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	logFile = f
	logPath = path
	return nil
}

func ReadLogs(limit int) ([]AuditEntry, error) {
	mu.Lock()
	path := logPath
	mu.Unlock()

	if path == "" {
		return nil, nil
	}

	f, err := os.Open(path)
	// ... keeping the rest same, just need to make sure Log uses mutex

	if err != nil {
		if os.IsNotExist(err) {
			return []AuditEntry{}, nil
		}
		return nil, err
	}
	defer f.Close()

	// Read backwards or just read all and take last N?
	// For simplicity, read all and take last N.
	// In production, we'd want to read from end.
	var entries []AuditEntry
	decoder := json.NewDecoder(f)
	for decoder.More() {
		var entry AuditEntry
		if err := decoder.Decode(&entry); err != nil {
			continue // Skip malformed lines
		}
		entries = append(entries, entry)
	}

	if limit > 0 && len(entries) > limit {
		entries = entries[len(entries)-limit:]
	}

	// Reverse to show newest first
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}

	return entries, nil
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
	mu.Lock()
	defer mu.Unlock()
	if logFile != nil {
		bytes, _ := json.Marshal(entry)
		logFile.Write(bytes)
		logFile.Write([]byte("\n"))
	}
}
