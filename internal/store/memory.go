package store

import (
	"bytes"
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

func (s *Store) SetMemory(key, value, category string) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(`INSERT OR REPLACE INTO memory_kv (key, value, category, updated_at) VALUES (?, ?, ?, ?)`, key, value, category, now)
	return err
}

func (s *Store) GetMemory(key string) (*MemoryEntry, error) {
	row := s.db.QueryRow(`SELECT key, value, category, updated_at FROM memory_kv WHERE key = ?`, key)
	var m MemoryEntry
	err := row.Scan(&m.Key, &m.Value, &m.Category, &m.UpdatedAt)
	return &m, err
}

func (s *Store) SearchMemory(query string) ([]MemoryEntry, error) {
	q := "%" + query + "%"
	rows, err := s.db.Query(`SELECT key, value, category, updated_at FROM memory_kv WHERE key LIKE ? OR value LIKE ? OR category LIKE ?`, q, q, q)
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

func (s *Store) LogDecision(d DecisionRecord) error {
	if d.Date == 0 {
		d.Date = time.Now().Unix()
	}
	_, err := s.db.Exec(`INSERT INTO decision_log (title, status, date, context, decision, consequences) VALUES (?, ?, ?, ?, ?, ?)`, d.Title, d.Status, d.Date, d.Context, d.Decision, d.Consequences)
	return err
}

func (s *Store) GetDecisions() ([]DecisionRecord, error) {
	rows, err := s.db.Query(`SELECT id, title, status, date, context, decision, consequences FROM decision_log ORDER BY date DESC`)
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

func (s *Store) CreateSession(sess MemorySession) error {
	if sess.StartedAt == 0 {
		sess.StartedAt = time.Now().Unix()
	}
	_, err := s.db.Exec(`INSERT INTO memory_sessions (id, project_path, session_name, started_at) VALUES (?, ?, ?, ?)`,
		sess.ID, sess.ProjectPath, sess.SessionName, sess.StartedAt)
	return err
}

func (s *Store) GetSession(id string) (*MemorySession, error) {
	row := s.db.QueryRow(`SELECT id, project_path, session_name, started_at, ended_at FROM memory_sessions WHERE id = ?`, id)
	var sess MemorySession
	var endedAt sql.NullInt64
	err := row.Scan(&sess.ID, &sess.ProjectPath, &sess.SessionName, &sess.StartedAt, &endedAt)
	if endedAt.Valid {
		sess.EndedAt = endedAt.Int64
	}
	return &sess, err
}

func (s *Store) ListSessions(projectPath string) ([]MemorySession, error) {
	rows, err := s.db.Query(`SELECT id, project_path, session_name, started_at, ended_at FROM memory_sessions WHERE project_path = ? ORDER BY started_at DESC`, projectPath)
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

func (s *Store) EndSession(id string) error {
	now := time.Now().Unix()
	_, err := s.db.Exec(`UPDATE memory_sessions SET ended_at = ? WHERE id = ?`, now, id)
	return err
}

// Observation Management

func (s *Store) InsertObservation(obs Observation) error {
	if obs.CreatedAt == 0 {
		obs.CreatedAt = time.Now().Unix()
	}

	embeddingBlob, err := floatsToBlob(obs.Embedding)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT INTO memory_observations (
			id, session_id, type, tags, title, narrative, raw_data, embedding, token_count, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		obs.ID, obs.SessionID, obs.Type, obs.Tags, obs.Title, obs.Narrative, obs.RawData, embeddingBlob, obs.TokenCount, obs.CreatedAt)
	return err
}

func (s *Store) GetObservationsBySession(sessionID string) ([]Observation, error) {
	rows, err := s.db.Query(`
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

func (s *Store) SearchObservations(projectPath string, query string, queryVec []float32, limit int) ([]ScoredObservation, error) {
	// 1. Keyword search (LIKE)
	q := "%" + query + "%"
	rows, err := s.db.Query(`
		SELECT o.id, o.session_id, o.type, o.tags, o.title, o.narrative, o.raw_data, o.token_count, o.created_at, o.embedding
		FROM memory_observations o
		JOIN memory_sessions s ON o.session_id = s.id
		WHERE s.project_path = ? AND (o.title LIKE ? OR o.narrative LIKE ? OR o.tags LIKE ?)
		LIMIT ?`, projectPath, q, q, q, limit*5) // Fetch more for re-ranking
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var scored []ScoredObservation
	for rows.Next() {
		var obs Observation
		var embBlob []byte
		if err := rows.Scan(&obs.ID, &obs.SessionID, &obs.Type, &obs.Tags, &obs.Title, &obs.Narrative, &obs.RawData, &obs.TokenCount, &obs.CreatedAt, &embBlob); err != nil {
			return nil, err
		}

		obs.Embedding, _ = blobToFloats(embBlob)

		// 2. Score candidate
		score := float32(0.5) // Default for keyword match
		if len(queryVec) > 0 && len(obs.Embedding) == len(queryVec) {
			// Cosine similarity (dot product for normalized input)
			var dot float32
			for i, v := range obs.Embedding {
				dot += v * queryVec[i]
			}
			score = dot
		}
		scored = append(scored, ScoredObservation{Observation: obs, Score: score})
	}

	// 3. Sort and limit
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	if len(scored) > limit {
		scored = scored[:limit]
	}

	return scored, nil
}
