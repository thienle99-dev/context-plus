package store

import (
	"bytes"
	"database/sql"
	"encoding/binary"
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
	// Enable WAL mode for better concurrency
	if _, err := s.db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		return fmt.Errorf("failed to enable WAL mode: %w", err)
	}
	// continuous check for busy timeout
	if _, err := s.db.Exec(`PRAGMA busy_timeout = 5000;`); err != nil {
		return fmt.Errorf("failed to set busy timeout: %w", err)
	}
	// Enable foreign keys
	if _, err := s.db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}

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

	vecStmt, err := tx.Prepare(`INSERT INTO vec_code (chunk_id, vector) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer vecStmt.Close()

	for _, c := range chunks {
		res, err := stmt.Exec(path, c.StartLine, c.EndLine, c.Text)
		if err != nil {
			return err
		}

		if len(c.Vector) > 0 {
			id, err := res.LastInsertId()
			if err != nil {
				return err
			}

			buf := new(bytes.Buffer)
			if err := binary.Write(buf, binary.LittleEndian, c.Vector); err != nil {
				return err
			}

			if _, err := vecStmt.Exec(id, buf.Bytes()); err != nil {
				return err
			}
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

func (s *Store) FindSymbolByName(name string) ([]Symbol, error) {
	rows, err := s.db.Query(`SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE name = ?`, name)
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

func (s *Store) FindSymbolByNameAndKind(name, kind string) ([]Symbol, error) {
	rows, err := s.db.Query(`SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE name = ? AND kind = ?`, name, kind)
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

func (s *Store) GetSymbolByNameAndFile(name, filePath string) (*Symbol, error) {
	row := s.db.QueryRow(`SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE name = ? AND file_path = ?`, name, filePath)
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

func (s *Store) GetAllReferencesToSymbol(symbolName string) ([]ReferenceWithContext, error) {
	query := `
		SELECT 
			r.id, r.source_symbol_id, r.target_symbol_id, r.file_path, r.line, r.kind,
			s1.id, s1.file_path, s1.name, s1.kind, s1.start_line, s1.end_line, s1.signature, s1.doc,
			s2.id, s2.file_path, s2.name, s2.kind, s2.start_line, s2.end_line, s2.signature, s2.doc
		FROM symbol_references r
		JOIN symbols s1 ON r.source_symbol_id = s1.id
		JOIN symbols s2 ON r.target_symbol_id = s2.id
		WHERE s2.name = ?
	`
	rows, err := s.db.Query(query, symbolName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []ReferenceWithContext
	for rows.Next() {
		var rwc ReferenceWithContext
		err := rows.Scan(
			&rwc.Reference.ID, &rwc.Reference.SourceSymbolID, &rwc.Reference.TargetSymbolID,
			&rwc.Reference.FilePath, &rwc.Reference.Line, &rwc.Reference.Kind,
			&rwc.SourceSymbol.ID, &rwc.SourceSymbol.FilePath, &rwc.SourceSymbol.Name,
			&rwc.SourceSymbol.Kind, &rwc.SourceSymbol.StartLine, &rwc.SourceSymbol.EndLine,
			&rwc.SourceSymbol.Signature, &rwc.SourceSymbol.Doc,
			&rwc.TargetSymbol.ID, &rwc.TargetSymbol.FilePath, &rwc.TargetSymbol.Name,
			&rwc.TargetSymbol.Kind, &rwc.TargetSymbol.StartLine, &rwc.TargetSymbol.EndLine,
			&rwc.TargetSymbol.Signature, &rwc.TargetSymbol.Doc,
		)
		if err != nil {
			return nil, err
		}
		results = append(results, rwc)
	}
	return results, nil
}

func (s *Store) GetInterfaceImplementations(interfaceName string) ([]Symbol, error) {
	query := `
		SELECT DISTINCT s.id, s.file_path, s.name, s.kind, s.start_line, s.end_line, s.signature, s.doc
		FROM symbols s
		JOIN symbol_references r ON s.id = r.source_symbol_id
		JOIN symbols iface ON r.target_symbol_id = iface.id
		WHERE iface.name = ? AND iface.kind = 'interface' AND r.kind = 'interface_impl'
	`
	rows, err := s.db.Query(query, interfaceName)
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
