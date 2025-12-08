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

// Symbol Operations

func (s *Store) InsertSymbol(sym Symbol) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO symbols (file_path, name, kind, start_line, end_line, signature, doc) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sym.FilePath, sym.Name, sym.Kind, sym.StartLine, sym.EndLine, sym.Signature, sym.Doc)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) GetSymbolsByFile(path string) ([]Symbol, error) {
	rows, err := s.db.Query(`SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE file_path = ?`, path)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var symbols []Symbol
	for rows.Next() {
		var sym Symbol
		if err := rows.Scan(&sym.ID, &sym.FilePath, &sym.Name, &sym.Kind, &sym.StartLine, &sym.EndLine, &sym.Signature, &sym.Doc); err != nil {
			return nil, err
		}
		symbols = append(symbols, sym)
	}
	return symbols, nil
}

func (s *Store) DeleteSymbols(filePath string) error {
	// Cascade delete should handle references if configured, but let's be safe or strict.
	// We should probably delete references where this file is the source.
	_, err := s.db.Exec(`DELETE FROM symbols WHERE file_path = ?`, filePath)
	if err != nil {
		return err
	}
	// Also delete references originating from this file
	_, err = s.db.Exec(`DELETE FROM symbol_references WHERE file_path = ?`, filePath)
	return err
}

// Reference Operations

func (s *Store) InsertReference(ref Reference) error {
	_, err := s.db.Exec(`INSERT INTO symbol_references (source_symbol_id, target_symbol_id, file_path, line, kind) VALUES (?, ?, ?, ?, ?)`,
		ref.SourceSymbolID, ref.TargetSymbolID, ref.FilePath, ref.Line, ref.Kind)
	return err
}

func (s *Store) GetReferencesTo(symbolID int64) ([]Reference, error) {
	rows, err := s.db.Query(`SELECT id, source_symbol_id, target_symbol_id, file_path, line, kind FROM symbol_references WHERE target_symbol_id = ?`, symbolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []Reference
	for rows.Next() {
		var ref Reference
		if err := rows.Scan(&ref.ID, &ref.SourceSymbolID, &ref.TargetSymbolID, &ref.FilePath, &ref.Line, &ref.Kind); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func (s *Store) GetReferencesFrom(symbolID int64) ([]Reference, error) {
	rows, err := s.db.Query(`SELECT id, source_symbol_id, target_symbol_id, file_path, line, kind FROM symbol_references WHERE source_symbol_id = ?`, symbolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []Reference
	for rows.Next() {
		var ref Reference
		if err := rows.Scan(&ref.ID, &ref.SourceSymbolID, &ref.TargetSymbolID, &ref.FilePath, &ref.Line, &ref.Kind); err != nil {
			return nil, err
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

func (s *Store) GetSymbolByID(id int64) (*Symbol, error) {
	row := s.db.QueryRow(`SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE id = ?`, id)
	var sym Symbol
	err := row.Scan(&sym.ID, &sym.FilePath, &sym.Name, &sym.Kind, &sym.StartLine, &sym.EndLine, &sym.Signature, &sym.Doc)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("symbol not found")
	}
	if err != nil {
		return nil, err
	}
	return &sym, nil
}

// History Operations

func (s *Store) InsertHistory(entry HistoryEntry) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO history (file_path, timestamp, diff, author, action) VALUES (?, ?, ?, ?, ?)`,
		entry.FilePath, entry.Timestamp, entry.Diff, entry.Author, entry.Action)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) GetFileHistory(filePath string, limit int) ([]HistoryEntry, error) {
	rows, err := s.db.Query(`SELECT id, file_path, timestamp, diff, author, action FROM history WHERE file_path = ? ORDER BY timestamp DESC LIMIT ?`, filePath, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var entry HistoryEntry
		if err := rows.Scan(&entry.ID, &entry.FilePath, &entry.Timestamp, &entry.Diff, &entry.Author, &entry.Action); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (s *Store) GetRecentHistory(limit int) ([]HistoryEntry, error) {
	rows, err := s.db.Query(`SELECT id, file_path, timestamp, diff, author, action FROM history ORDER BY timestamp DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var entry HistoryEntry
		if err := rows.Scan(&entry.ID, &entry.FilePath, &entry.Timestamp, &entry.Diff, &entry.Author, &entry.Action); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}
