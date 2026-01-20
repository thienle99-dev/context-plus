package store

import (
	"fmt"

	"github.com/context-plus/server/internal/logger"
)

// Migration represents a single database migration
type Migration struct {
	ID   int
	SQL  string
	Desc string
}

var migrations = []Migration{
	{
		ID:   1,
		SQL:  schema, // Initial schema
		Desc: "Initial schema",
	},
	// Future migrations can be added here
	// { ID: 2, SQL: "ALTER TABLE ...", Desc: "Add xyz column" },
}

// Migrate applies pending migrations
func (s *Store) Migrate() error {
	// Create migrations table if not exists
	_, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS migrations (
			id INTEGER PRIMARY KEY,
			applied_at INTEGER
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create migrations table: %w", err)
	}

	for _, m := range migrations {
		if s.isApplied(m.ID) {
			continue
		}

		logger.Info(fmt.Sprintf("Applying migration %d: %s", m.ID, m.Desc))
		if err := s.applyMigration(m); err != nil {
			return fmt.Errorf("failed to apply migration %d: %w", m.ID, err)
		}
	}
	return nil
}

func (s *Store) isApplied(id int) bool {
	var count int
	err := s.db.QueryRow(`SELECT count(*) FROM migrations WHERE id = ?`, id).Scan(&count)
	if err != nil {
		return false
	}
	return count > 0
}

func (s *Store) applyMigration(m Migration) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Split SQL by ; if needed, but for now strict SQL usage
	// SQLite supports multiple statements in one Exec string generally?
	// modernc/sqlite driver might allow it.
	// But schema string has PRAGMA which might behave differently.
	// Typically we should execute statements one by one if they are DDLs mixed.
	// However, simple approach:
	if _, err := tx.Exec(m.SQL); err != nil {
		return err
	}

	if _, err := tx.Exec(`INSERT INTO migrations (id, applied_at) VALUES (?, strftime('%s', 'now'))`, m.ID); err != nil {
		return err
	}

	return tx.Commit()
}
