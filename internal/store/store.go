package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

// Database connection pool configuration
const (
	DefaultMaxOpenConns    = 25               // Maximum open connections
	DefaultMaxIdleConns    = 5                // Maximum idle connections
	DefaultConnMaxLifetime = 5 * time.Minute  // Connection max lifetime
	DefaultConnMaxIdleTime = 10 * time.Minute // Idle connection timeout
	DefaultBusyTimeout     = 10000            // SQLite busy timeout in ms
	DefaultMaxRetries      = 3                // Max retries for busy errors
	HeavyQueryThresholdMs  = 100              // Log queries slower than this
)

// Store manages the SQLite database for the workspace.
type Store struct {
	db *sql.DB

	// Prepared statements cache for frequently used queries
	stmtMu    sync.RWMutex
	stmtCache map[string]*sql.Stmt
}

var _ CoreStore = (*Store)(nil)

// NewStore creates a new Store instance backed by SQLite.
func NewStore(dbPath string) (*Store, error) {
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create db directory: %w", err)
	}

	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	// Configure connection pool for better concurrency handling
	db.SetMaxOpenConns(DefaultMaxOpenConns)
	db.SetMaxIdleConns(DefaultMaxIdleConns)
	db.SetConnMaxLifetime(DefaultConnMaxLifetime)
	db.SetConnMaxIdleTime(DefaultConnMaxIdleTime)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	s := &Store{
		db:        db,
		stmtCache: make(map[string]*sql.Stmt),
	}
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
	// Increase busy timeout for better handling of concurrent access
	if _, err := s.db.Exec(fmt.Sprintf(`PRAGMA busy_timeout = %d;`, DefaultBusyTimeout)); err != nil {
		return fmt.Errorf("failed to set busy timeout: %w", err)
	}
	// Enable foreign keys
	if _, err := s.db.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		return fmt.Errorf("failed to enable foreign keys: %w", err)
	}
	// Optimize for concurrent reads (NORMAL is faster than FULL, safe with WAL)
	if _, err := s.db.Exec(`PRAGMA synchronous = NORMAL;`); err != nil {
		return fmt.Errorf("failed to set synchronous mode: %w", err)
	}

	if err := s.Migrate(); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	return nil
}

// isBusyError checks if an error is a SQLite busy error
func isBusyError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return strings.Contains(errStr, "database is locked") ||
		strings.Contains(errStr, "database table is locked") ||
		strings.Contains(errStr, "SQLITE_BUSY") ||
		strings.Contains(errStr, "busy")
}

// retryOnBusy retries a database operation if it encounters a busy error
func (s *Store) retryOnBusy(ctx context.Context, maxRetries int, operation func() error) error {
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		err := operation()
		if err == nil {
			return nil
		}

		if !isBusyError(err) {
			return err
		}

		lastErr = err
		// Exponential backoff: 50ms, 100ms, 200ms, 400ms
		backoff := time.Duration(50*(1<<uint(i))) * time.Millisecond

		// Log busy error
		fmt.Fprintf(os.Stderr, "[Store WARN] Database busy, retrying in %v (attempt %d/%d)\n", backoff, i+1, maxRetries)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
			// Continue retry
		}
	}
	return fmt.Errorf("database busy after %d retries: %w", maxRetries, lastErr)
}

// LogHeavyQuery logs slow queries that exceed HeavyQueryThresholdMs
func (s *Store) LogHeavyQuery(queryType string, duration int64, extra string) {
	if duration > HeavyQueryThresholdMs {
		fmt.Fprintf(os.Stderr, "[Store WARN] Heavy query %s took %dms (threshold: %dms). %s\n",
			queryType, duration, HeavyQueryThresholdMs, extra)
	}
}

func (s *Store) Close() error {
	// Close all prepared statements
	s.stmtMu.Lock()
	for _, stmt := range s.stmtCache {
		stmt.Close()
	}
	s.stmtCache = nil
	s.stmtMu.Unlock()

	return s.db.Close()
}

// getOrPrepare returns a cached prepared statement or creates a new one
func (s *Store) getOrPrepare(ctx context.Context, query string) (*sql.Stmt, error) {
	s.stmtMu.RLock()
	if stmt, ok := s.stmtCache[query]; ok {
		s.stmtMu.RUnlock()
		return stmt, nil
	}
	s.stmtMu.RUnlock()

	s.stmtMu.Lock()
	defer s.stmtMu.Unlock()

	// Double-check after acquiring write lock
	if stmt, ok := s.stmtCache[query]; ok {
		return stmt, nil
	}

	stmt, err := s.db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}
	s.stmtCache[query] = stmt
	return stmt, nil
}

func (s *Store) UpsertFile(ctx context.Context, meta FileMeta) error {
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
	return s.retryOnBusy(ctx, 3, func() error {
		_, err := s.db.ExecContext(ctx, query,
			meta.Path, meta.Hash, meta.Size, meta.ModTime, meta.Language,
			meta.LOC, meta.Complexity, meta.LastSummaryHash,
		)
		return err
	})
}

func (s *Store) GetFile(ctx context.Context, path string) (FileMeta, bool, error) {
	row := s.db.QueryRowContext(ctx, `SELECT path, hash, size, mod_time, language, loc, complexity, last_summary_hash FROM files WHERE path = ?`, path)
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

func (s *Store) ListFiles(ctx context.Context) ([]FileMeta, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT path, hash, size, mod_time, language, loc, complexity, last_summary_hash FROM files`)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []FileMeta
	for rows.Next() {
		var m FileMeta
		var lastSummaryHash sql.NullString
		if err := rows.Scan(&m.Path, &m.Hash, &m.Size, &m.ModTime, &m.Language, &m.LOC, &m.Complexity, &lastSummaryHash); err != nil {
			return nil, fmt.Errorf("failed to scan file row: %w", err)
		}
		if lastSummaryHash.Valid {
			m.LastSummaryHash = lastSummaryHash.String
		}
		files = append(files, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating file rows: %w", err)
	}
	return files, nil
}

func (s *Store) DeleteFile(ctx context.Context, path string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM files WHERE path = ?`, path)
	return err
}

func (s *Store) ReplaceChunks(ctx context.Context, path string, chunks []CodeChunk) error {
	return s.retryOnBusy(ctx, 3, func() error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		if _, err := tx.ExecContext(ctx, `DELETE FROM chunks WHERE file_path = ?`, path); err != nil {
			return err
		}

		stmt, err := tx.PrepareContext(ctx, `INSERT INTO chunks (file_path, start_line, end_line, text) VALUES (?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		vecStmt, err := tx.PrepareContext(ctx, `INSERT INTO vec_code (chunk_id, vector) VALUES (?, ?)`)
		if err != nil {
			return err
		}
		defer vecStmt.Close()

		for _, c := range chunks {
			res, err := stmt.ExecContext(ctx, path, c.StartLine, c.EndLine, c.Text)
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

				if _, err := vecStmt.ExecContext(ctx, id, buf.Bytes()); err != nil {
					return err
				}
			}
		}

		return tx.Commit()
	})
}

// SearchChunks performs a simple text search (LIKE)
func (s *Store) SearchChunks(ctx context.Context, query string, limit int) ([]CodeChunk, error) {
	start := time.Now()
	defer func() {
		s.LogHeavyQuery("SearchChunks", time.Since(start).Milliseconds(), "q="+query)
	}()

	rows, err := s.db.QueryContext(ctx, `SELECT file_path, start_line, end_line, text FROM chunks WHERE text LIKE ? LIMIT ?`, "%"+query+"%", limit)
	if err != nil {
		return nil, fmt.Errorf("failed to search chunks: %w", err)
	}
	defer rows.Close()

	var results []CodeChunk
	for rows.Next() {
		var c CodeChunk
		if err := rows.Scan(&c.FilePath, &c.StartLine, &c.EndLine, &c.Text); err != nil {
			return nil, fmt.Errorf("failed to scan chunk row: %w", err)
		}
		results = append(results, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating chunk rows: %w", err)
	}
	return results, nil
}

// GetChunksByFile retrieves all chunks for a specific file path efficiently
func (s *Store) GetChunksByFile(ctx context.Context, filePath string) ([]CodeChunk, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT file_path, start_line, end_line, text FROM chunks WHERE file_path = ? ORDER BY start_line`,
		filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to get chunks for file %s: %w", filePath, err)
	}
	defer rows.Close()

	var chunks []CodeChunk
	for rows.Next() {
		var c CodeChunk
		if err := rows.Scan(&c.FilePath, &c.StartLine, &c.EndLine, &c.Text); err != nil {
			return nil, fmt.Errorf("failed to scan chunk row: %w", err)
		}
		chunks = append(chunks, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating chunk rows: %w", err)
	}
	return chunks, nil
}

// Symbol Operations

func (s *Store) InsertSymbol(ctx context.Context, sym Symbol) (int64, error) {
	query := `INSERT INTO symbols (file_path, name, kind, start_line, end_line, signature, doc) VALUES (?, ?, ?, ?, ?, ?, ?)`
	stmt, err := s.getOrPrepare(ctx, query)
	if err != nil {
		res, err := s.db.ExecContext(ctx, query,
			sym.FilePath, sym.Name, sym.Kind, sym.StartLine, sym.EndLine, sym.Signature, sym.Doc)
		if err != nil {
			return 0, err
		}
		return res.LastInsertId()
	}

	res, err := stmt.ExecContext(ctx, sym.FilePath, sym.Name, sym.Kind, sym.StartLine, sym.EndLine, sym.Signature, sym.Doc)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// BatchInsertSymbols inserts multiple symbols in a single transaction for better performance
func (s *Store) BatchInsertSymbols(ctx context.Context, symbols []Symbol) (map[string]int64, error) {
	if len(symbols) == 0 {
		return make(map[string]int64), nil
	}

	symbolMap := make(map[string]int64, len(symbols))

	return symbolMap, s.retryOnBusy(ctx, 3, func() error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		stmt, err := tx.PrepareContext(ctx, `INSERT INTO symbols (file_path, name, kind, start_line, end_line, signature, doc) VALUES (?, ?, ?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		for _, sym := range symbols {
			res, err := stmt.ExecContext(ctx, sym.FilePath, sym.Name, sym.Kind, sym.StartLine, sym.EndLine, sym.Signature, sym.Doc)
			if err != nil {
				return err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return err
			}
			symbolMap[sym.Name] = id
		}

		return tx.Commit()
	})
}

// BatchInsertReferences inserts multiple references in a single transaction.
// Individual insert errors are logged but don't fail the entire batch.
func (s *Store) BatchInsertReferences(ctx context.Context, refs []Reference) error {
	if len(refs) == 0 {
		return nil
	}

	var skippedCount int
	err := s.retryOnBusy(ctx, DefaultMaxRetries, func() error {
		tx, err := s.db.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		defer tx.Rollback()

		stmt, err := tx.PrepareContext(ctx, `INSERT INTO symbol_references (source_symbol_id, target_symbol_id, file_path, line, kind) VALUES (?, ?, ?, ?, ?)`)
		if err != nil {
			return err
		}
		defer stmt.Close()

		for _, ref := range refs {
			if _, err := stmt.ExecContext(ctx, ref.SourceSymbolID, ref.TargetSymbolID, ref.FilePath, ref.Line, ref.Kind); err != nil {
				// Log individual errors but continue with other references
				skippedCount++
				continue
			}
		}

		return tx.Commit()
	})

	if skippedCount > 0 {
		fmt.Fprintf(os.Stderr, "[Store WARN] BatchInsertReferences: skipped %d/%d references due to errors\n", skippedCount, len(refs))
	}

	return err
}

func (s *Store) GetSymbolsByFile(ctx context.Context, path string) ([]Symbol, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE file_path = ?`, path)
	if err != nil {
		return nil, fmt.Errorf("failed to query symbols for file %s: %w", path, err)
	}
	defer rows.Close()

	var symbols []Symbol
	for rows.Next() {
		var sym Symbol
		if err := rows.Scan(&sym.ID, &sym.FilePath, &sym.Name, &sym.Kind, &sym.StartLine, &sym.EndLine, &sym.Signature, &sym.Doc); err != nil {
			return nil, fmt.Errorf("failed to scan symbol row: %w", err)
		}
		symbols = append(symbols, sym)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating symbol rows: %w", err)
	}
	return symbols, nil
}

func (s *Store) DeleteSymbols(ctx context.Context, filePath string) error {
	// Cascade delete should handle references if configured, but let's be safe or strict.
	// We should probably delete references where this file is the source.
	_, err := s.db.ExecContext(ctx, `DELETE FROM symbols WHERE file_path = ?`, filePath)
	if err != nil {
		return err
	}
	// Also delete references originating from this file
	_, err = s.db.ExecContext(ctx, `DELETE FROM symbol_references WHERE file_path = ?`, filePath)
	return err
}

// Reference Operations

func (s *Store) InsertReference(ctx context.Context, ref Reference) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO symbol_references (source_symbol_id, target_symbol_id, file_path, line, kind) VALUES (?, ?, ?, ?, ?)`,
		ref.SourceSymbolID, ref.TargetSymbolID, ref.FilePath, ref.Line, ref.Kind)
	return err
}

func (s *Store) GetReferencesTo(ctx context.Context, symbolID int64) ([]Reference, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, source_symbol_id, target_symbol_id, file_path, line, kind FROM symbol_references WHERE target_symbol_id = ?`, symbolID)
	if err != nil {
		return nil, fmt.Errorf("failed to query references to symbol %d: %w", symbolID, err)
	}
	defer rows.Close()

	var refs []Reference
	for rows.Next() {
		var ref Reference
		if err := rows.Scan(&ref.ID, &ref.SourceSymbolID, &ref.TargetSymbolID, &ref.FilePath, &ref.Line, &ref.Kind); err != nil {
			return nil, fmt.Errorf("failed to scan reference row: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating reference rows: %w", err)
	}
	return refs, nil
}

func (s *Store) GetReferencesFrom(ctx context.Context, symbolID int64) ([]Reference, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, source_symbol_id, target_symbol_id, file_path, line, kind FROM symbol_references WHERE source_symbol_id = ?`, symbolID)
	if err != nil {
		return nil, fmt.Errorf("failed to query references from symbol %d: %w", symbolID, err)
	}
	defer rows.Close()

	var refs []Reference
	for rows.Next() {
		var ref Reference
		if err := rows.Scan(&ref.ID, &ref.SourceSymbolID, &ref.TargetSymbolID, &ref.FilePath, &ref.Line, &ref.Kind); err != nil {
			return nil, fmt.Errorf("failed to scan reference row: %w", err)
		}
		refs = append(refs, ref)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating reference rows: %w", err)
	}
	return refs, nil
}

func (s *Store) GetSymbolByID(ctx context.Context, id int64) (*Symbol, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE id = ?`, id)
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

func (s *Store) InsertHistory(ctx context.Context, entry HistoryEntry) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO history (file_path, timestamp, diff, author, action) VALUES (?, ?, ?, ?, ?)`,
		entry.FilePath, entry.Timestamp, entry.Diff, entry.Author, entry.Action)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) GetFileHistory(ctx context.Context, filePath string, limit int) ([]HistoryEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path, timestamp, diff, author, action FROM history WHERE file_path = ? ORDER BY timestamp DESC LIMIT ?`, filePath, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query history for file %s: %w", filePath, err)
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var entry HistoryEntry
		if err := rows.Scan(&entry.ID, &entry.FilePath, &entry.Timestamp, &entry.Diff, &entry.Author, &entry.Action); err != nil {
			return nil, fmt.Errorf("failed to scan history row: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating history rows: %w", err)
	}
	return entries, nil
}

func (s *Store) GetRecentHistory(ctx context.Context, limit int) ([]HistoryEntry, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path, timestamp, diff, author, action FROM history ORDER BY timestamp DESC LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query recent history: %w", err)
	}
	defer rows.Close()

	var entries []HistoryEntry
	for rows.Next() {
		var entry HistoryEntry
		if err := rows.Scan(&entry.ID, &entry.FilePath, &entry.Timestamp, &entry.Diff, &entry.Author, &entry.Action); err != nil {
			return nil, fmt.Errorf("failed to scan history row: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating history rows: %w", err)
	}
	return entries, nil
}

func (s *Store) FindSymbolByName(ctx context.Context, name string) ([]Symbol, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE name = ?`, name)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating symbols: %w", err)
	}
	return symbols, nil
}

func (s *Store) FindSymbolByNameAndKind(ctx context.Context, name, kind string) ([]Symbol, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE name = ? AND kind = ?`, name, kind)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating symbols: %w", err)
	}
	return symbols, nil
}

func (s *Store) GetSymbolByNameAndFile(ctx context.Context, name, filePath string) (*Symbol, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, file_path, name, kind, start_line, end_line, signature, doc FROM symbols WHERE name = ? AND file_path = ?`, name, filePath)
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

func (s *Store) GetAllReferencesToSymbol(ctx context.Context, symbolName string) ([]ReferenceWithContext, error) {
	start := time.Now()
	defer func() {
		s.LogHeavyQuery("GetAllReferencesToSymbol", time.Since(start).Milliseconds(), "sym="+symbolName)
	}()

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
	rows, err := s.db.QueryContext(ctx, query, symbolName)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating references: %w", err)
	}
	return results, nil
}

func (s *Store) GetInterfaceImplementations(ctx context.Context, interfaceName string) ([]Symbol, error) {
	query := `
		SELECT DISTINCT s.id, s.file_path, s.name, s.kind, s.start_line, s.end_line, s.signature, s.doc
		FROM symbols s
		JOIN symbol_references r ON s.id = r.source_symbol_id
		JOIN symbols iface ON r.target_symbol_id = iface.id
		WHERE iface.name = ? AND iface.kind = 'interface' AND r.kind = 'interface_impl'
	`
	rows, err := s.db.QueryContext(ctx, query, interfaceName)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating implementations: %w", err)
	}
	return symbols, nil
}
