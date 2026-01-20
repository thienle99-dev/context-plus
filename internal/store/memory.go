package store

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/binary"
	"sort"
	"time"
)

// Helpers for vector conversion
func floatsToBlob(floats []float32) ([]byte, error) {
	if len(floats) == 0 {
		return nil, nil
	}
	buf := new(bytes.Buffer)
	if err := binary.Write(buf, binary.LittleEndian, floats); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func blobToFloats(blob []byte) ([]float32, error) {
	if len(blob) == 0 {
		return nil, nil
	}
	floats := make([]float32, len(blob)/4)
	if err := binary.Read(bytes.NewReader(blob), binary.LittleEndian, &floats); err != nil {
		return nil, err
	}
	return floats, nil
}

func (s *Store) SetMemory(ctx context.Context, key, value, category string) error {
	now := time.Now().Unix()
	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO memory_kv (key, value, category, updated_at) VALUES (?, ?, ?, ?)`, key, value, category, now)
	return err
}

func (s *Store) GetMemory(ctx context.Context, key string) (*MemoryEntry, error) {
	row := s.db.QueryRowContext(ctx, `SELECT key, value, category, updated_at FROM memory_kv WHERE key = ?`, key)
	var m MemoryEntry
	err := row.Scan(&m.Key, &m.Value, &m.Category, &m.UpdatedAt)
	return &m, err
}

func (s *Store) SearchMemory(ctx context.Context, query string) ([]MemoryEntry, error) {
	q := "%" + query + "%"
	rows, err := s.db.QueryContext(ctx, `SELECT key, value, category, updated_at FROM memory_kv WHERE key LIKE ? OR value LIKE ? OR category LIKE ?`, q, q, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MemoryEntry
	for rows.Next() {
		var m MemoryEntry
		if err := rows.Scan(&m.Key, &m.Value, &m.Category, &m.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, m)
	}
	return results, nil
}

func (s *Store) LogDecision(ctx context.Context, d DecisionRecord) error {
	if d.Date == 0 {
		d.Date = time.Now().Unix()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO decision_log (title, status, date, context, decision, consequences) VALUES (?, ?, ?, ?, ?, ?)`, d.Title, d.Status, d.Date, d.Context, d.Decision, d.Consequences)
	return err
}

func (s *Store) GetDecisions(ctx context.Context) ([]DecisionRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, title, status, date, context, decision, consequences FROM decision_log ORDER BY date DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []DecisionRecord
	for rows.Next() {
		var d DecisionRecord
		if err := rows.Scan(&d.ID, &d.Title, &d.Status, &d.Date, &d.Context, &d.Decision, &d.Consequences); err != nil {
			return nil, err
		}
		results = append(results, d)
	}
	return results, nil
}

// Session Management

func (s *Store) CreateSession(ctx context.Context, sess MemorySession) error {
	if sess.StartedAt == 0 {
		sess.StartedAt = time.Now().Unix()
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO memory_sessions (id, project_path, session_name, started_at) VALUES (?, ?, ?, ?)`,
		sess.ID, sess.ProjectPath, sess.SessionName, sess.StartedAt)
	return err
}

func (s *Store) GetSession(ctx context.Context, id string) (*MemorySession, error) {
	row := s.db.QueryRowContext(ctx, `SELECT id, project_path, session_name, started_at, ended_at FROM memory_sessions WHERE id = ?`, id)
	var sess MemorySession
	var endedAt sql.NullInt64
	err := row.Scan(&sess.ID, &sess.ProjectPath, &sess.SessionName, &sess.StartedAt, &endedAt)
	if endedAt.Valid {
		sess.EndedAt = endedAt.Int64
	}
	return &sess, err
}

func (s *Store) ListSessions(ctx context.Context, projectPath string) ([]MemorySession, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, project_path, session_name, started_at, ended_at FROM memory_sessions WHERE project_path = ? ORDER BY started_at DESC`, projectPath)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []MemorySession
	for rows.Next() {
		var sess MemorySession
		var endedAt sql.NullInt64
		if err := rows.Scan(&sess.ID, &sess.ProjectPath, &sess.SessionName, &sess.StartedAt, &endedAt); err != nil {
			return nil, err
		}
		if endedAt.Valid {
			sess.EndedAt = endedAt.Int64
		}
		results = append(results, sess)
	}
	return results, nil
}

func (s *Store) EndSession(ctx context.Context, id string) error {
	now := time.Now().Unix()
	_, err := s.db.ExecContext(ctx, `UPDATE memory_sessions SET ended_at = ? WHERE id = ?`, now, id)
	return err
}

// Observation Management

func (s *Store) StoreObservation(ctx context.Context, obs Observation) error {
	if obs.CreatedAt == 0 {
		obs.CreatedAt = time.Now().Unix()
	}

	embeddingBlob, err := floatsToBlob(obs.Embedding)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO memory_observations (
			id, session_id, type, tags, title, narrative, raw_data, embedding, token_count, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		obs.ID, obs.SessionID, obs.Type, obs.Tags, obs.Title, obs.Narrative, obs.RawData, embeddingBlob, obs.TokenCount, obs.CreatedAt)
	return err
}

func (s *Store) GetRecentObservations(ctx context.Context, limit int) ([]Observation, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, session_id, type, tags, title, narrative, raw_data, token_count, created_at
		FROM memory_observations ORDER BY created_at DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Observation
	for rows.Next() {
		var obs Observation
		if err := rows.Scan(&obs.ID, &obs.SessionID, &obs.Type, &obs.Tags, &obs.Title, &obs.Narrative, &obs.RawData, &obs.TokenCount, &obs.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, obs)
	}
	return results, nil
}

func (s *Store) GetObservationsBySession(ctx context.Context, sessionID string) ([]Observation, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, session_id, type, tags, title, narrative, raw_data, token_count, created_at 
		FROM memory_observations WHERE session_id = ? ORDER BY created_at ASC`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Observation
	for rows.Next() {
		var obs Observation
		if err := rows.Scan(&obs.ID, &obs.SessionID, &obs.Type, &obs.Tags, &obs.Title, &obs.Narrative, &obs.RawData, &obs.TokenCount, &obs.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, obs)
	}
	return results, nil
}

// SearchObservations implements MemoryStore interface using keyword search.
// Since interface defines simpler signature (query string), we adapt.
func (s *Store) SearchObservations(ctx context.Context, query string, limit int) ([]Observation, error) {
	// Project path is needed? The interface doesn't have it.
	// For now, we search all or we need to fix interface to include project_id?
	// Assuming single project per store instance? YES.
	// Store is initialized per project in Manager, but Wait
	// Manager.go: s, err := store.NewStore(dbPath)
	// If one DB per project, we don't need project_path in Query!
	// Schema has `memory_sessions.project_path` and `memory_observations` -> `memory_sessions`.
	// But if the DB is local to the project, filtering by project_path is redundant unless we share DB.
	// Let's assume potentially shared DB or just strictly follow schema.
	// But without project path in args, we might return cross-project data if shared DB.
	// However, `SearchObservations` signature in `memory.go` had `projectPath string` before!
	// I should align with interface `SearchObservations(ctx, query, limit)`.
	// I'll drop projectPath for now or assume filtering isn't needed (standalone DBs).
	// Actually typical setup is one DB per project.

	q := "%" + query + "%"
	rows, err := s.db.QueryContext(ctx, `
		SELECT o.id, o.session_id, o.type, o.tags, o.title, o.narrative, o.raw_data, o.token_count, o.created_at
		FROM memory_observations o
		WHERE o.title LIKE ? OR o.narrative LIKE ? OR o.tags LIKE ?
		LIMIT ?`, q, q, q, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []Observation
	for rows.Next() {
		var obs Observation
		if err := rows.Scan(&obs.ID, &obs.SessionID, &obs.Type, &obs.Tags, &obs.Title, &obs.Narrative, &obs.RawData, &obs.TokenCount, &obs.CreatedAt); err != nil {
			return nil, err
		}
		results = append(results, obs)
	}
	return results, nil
}

func (s *Store) SearchSemanticObservations(ctx context.Context, queryVec []float32, limit int) ([]Observation, error) {
	// 1. Fetch all embeddings (expensive, should optimize or use vector DB extension in future)
	rows, err := s.db.QueryContext(ctx, `SELECT id, embedding FROM memory_observations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type item struct {
		id    string
		score float32
	}
	var scored []item

	for rows.Next() {
		var id string
		var blob []byte
		if err := rows.Scan(&id, &blob); err != nil {
			continue
		}
		vec, err := blobToFloats(blob)
		if err != nil || len(vec) != len(queryVec) {
			continue
		}
		var dot float32
		for i, v := range vec {
			dot += v * queryVec[i]
		}
		scored = append(scored, item{id, dot})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	if len(scored) > limit {
		scored = scored[:limit]
	}

	var results []Observation
	for _, it := range scored {
		// N+1 query pattern, optimize later with WHERE id IN (...)
		row := s.db.QueryRowContext(ctx, `SELECT id, session_id, type, tags, title, narrative, raw_data, token_count, created_at FROM memory_observations WHERE id = ?`, it.id)
		var obs Observation
		if err := row.Scan(&obs.ID, &obs.SessionID, &obs.Type, &obs.Tags, &obs.Title, &obs.Narrative, &obs.RawData, &obs.TokenCount, &obs.CreatedAt); err == nil {
			results = append(results, obs)
		}
	}
	return results, nil
}
