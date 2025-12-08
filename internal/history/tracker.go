package history

import (
	"time"

	"github.com/context-plus/server/internal/store"
)

type HistoryTracker struct {
	store *store.Store
}

func NewHistoryTracker(s *store.Store) *HistoryTracker {
	return &HistoryTracker{store: s}
}

type ChangeEntry struct {
	ID        int64
	FilePath  string
	Timestamp int64
	Diff      string
	Author    string
	Action    string
}

// RecordChange logs a file change
func (h *HistoryTracker) RecordChange(filePath, diff, author, action string) error {
	_, err := h.store.InsertHistory(store.HistoryEntry{
		FilePath:  filePath,
		Timestamp: time.Now().Unix(),
		Diff:      diff,
		Author:    author,
		Action:    action,
	})
	return err
}

// GetFileHistory retrieves change history for a specific file
func (h *HistoryTracker) GetFileHistory(filePath string, limit int) ([]ChangeEntry, error) {
	entries, err := h.store.GetFileHistory(filePath, limit)
	if err != nil {
		return nil, err
	}

	result := make([]ChangeEntry, len(entries))
	for i, e := range entries {
		result[i] = ChangeEntry{
			ID:        e.ID,
			FilePath:  e.FilePath,
			Timestamp: e.Timestamp,
			Diff:      e.Diff,
			Author:    e.Author,
			Action:    e.Action,
		}
	}
	return result, nil
}

// GetChangeLog retrieves recent changes across the project
func (h *HistoryTracker) GetChangeLog(limit int) ([]ChangeEntry, error) {
	entries, err := h.store.GetRecentHistory(limit)
	if err != nil {
		return nil, err
	}

	result := make([]ChangeEntry, len(entries))
	for i, e := range entries {
		result[i] = ChangeEntry{
			ID:        e.ID,
			FilePath:  e.FilePath,
			Timestamp: e.Timestamp,
			Diff:      e.Diff,
			Author:    e.Author,
			Action:    e.Action,
		}
	}
	return result, nil
}
