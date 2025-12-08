package store

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func NewStore(dbPath string) (*Store, error) {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	s := &Store{db: db}
	if err := s.init(); err != nil {
		db.Close()
		return nil, err
	}

	return s, nil
}

func (s *Store) init() error {
	_, err := s.db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to init schema: %w", err)
	}
	return nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

type FileMeta struct {
	Path            string
	Hash            string
	Size            int64
	ModTime         int64
	Language        string
	LOC             int
	Complexity      int
	LastSummaryHash string
}

type CodeChunk struct {
	FilePath  string
	StartLine int
	EndLine   int
	Text      string
}

func (s *Store) UpsertFile(meta FileMeta) error {
	query := `
	INSERT INTO files (path, hash, size, mod_time, language, loc, complexity, last_summary_hash)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(path) DO UPDATE SET
		hash=excluded.hash,
		size=excluded.size,
		mod_time=excluded.mod_time,
		language=excluded.language,
		loc=excluded.loc,
		complexity=excluded.complexity,
		last_summary_hash=excluded.last_summary_hash;
	`
	_, err := s.db.Exec(query,
		meta.Path, meta.Hash, meta.Size, meta.ModTime, meta.Language,
		meta.LOC, meta.Complexity, meta.LastSummaryHash,
	)
	return err
}

func (s *Store) GetFile(path string) (FileMeta, bool, error) {
	row := s.db.QueryRow(`SELECT path, hash, size, mod_time, language, loc, complexity, last_summary_hash FROM files WHERE path = ?`, path)
	var m FileMeta
	var lastSummaryHash sql.NullString
	err := row.Scan(&m.Path, &m.Hash, &m.Size, &m.ModTime, &m.Language, &m.LOC, &m.Complexity, &lastSummaryHash)
	if err == sql.ErrNoRows {
		return FileMeta{}, false, nil
	}
	if err != nil {
		return FileMeta{}, false, err
	}
	if lastSummaryHash.Valid {
		m.LastSummaryHash = lastSummaryHash.String
	}
	return m, true, nil
}

func (s *Store) ListFiles() ([]FileMeta, error) {
	rows, err := s.db.Query(`SELECT path, hash, size, mod_time, language, loc, complexity, last_summary_hash FROM files`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []FileMeta
	for rows.Next() {
		var m FileMeta
		var lastSummaryHash sql.NullString
		if err := rows.Scan(&m.Path, &m.Hash, &m.Size, &m.ModTime, &m.Language, &m.LOC, &m.Complexity, &lastSummaryHash); err != nil {
			return nil, err
		}
		if lastSummaryHash.Valid {
			m.LastSummaryHash = lastSummaryHash.String
		}
		files = append(files, m)
	}
	return files, nil
}

func (s *Store) DeleteFile(path string) error {
	_, err := s.db.Exec(`DELETE FROM files WHERE path = ?`, path)
	return err
}

func (s *Store) ReplaceChunks(path string, chunks []CodeChunk) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM chunks WHERE file_path = ?`, path); err != nil {
		return err
	}

	stmt, err := tx.Prepare(`INSERT INTO chunks (file_path, start_line, end_line, text) VALUES (?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, c := range chunks {
		if _, err := stmt.Exec(path, c.StartLine, c.EndLine, c.Text); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// SearchChunks performs a simple text search (LIKE)
func (s *Store) SearchChunks(query string, limit int) ([]CodeChunk, error) {
	rows, err := s.db.Query(`SELECT file_path, start_line, end_line, text FROM chunks WHERE text LIKE ? LIMIT ?`, "%"+query+"%", limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []CodeChunk
	for rows.Next() {
		var c CodeChunk
		if err := rows.Scan(&c.FilePath, &c.StartLine, &c.EndLine, &c.Text); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	return results, nil
}
