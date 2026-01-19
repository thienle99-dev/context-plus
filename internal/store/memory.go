package store

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"sort"
	"time"
)

type MemoryEntry struct {
	Key       string
	Value     string
	Category  string
	UpdatedAt int64
}

type DecisionRecord struct {
	ID           int64
	Title        string
	Status       string
	Date         int64
	Context      string
	Decision     string
	Consequences string
}

type MemorySession struct {
	ID          string `json:"id"`
	ProjectPath string `json:"project_path"`
	SessionName string `json:"session_name"`
	StartedAt   int64  `json:"started_at"`
	EndedAt     int64  `json:"ended_at,omitempty"`
}

type Observation struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id,omitempty"`
	Type       string    `json:"type"` // e.g., 'bugfix', 'decision', 'architecture', 'refactor'
	Tags       string    `json:"tags"` // JSON or comma-separated
	Title      string    `json:"title"`
	Narrative  string    `json:"narrative"`
	RawData    string    `json:"raw_data,omitempty"`
	Embedding  []float32 `json:"-"`
	TokenCount int       `json:"token_count"`
	CreatedAt  int64     `json:"created_at"`
}

type ScoredObservation struct {
	Observation
	Score float32 `json:"score"`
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

	var embeddingBlob []byte
	if len(obs.Embedding) > 0 {
		buf := new(bytes.Buffer)
		if err := binary.Write(buf, binary.LittleEndian, obs.Embedding); err != nil {
			return err
		}
		embeddingBlob = buf.Bytes()
	}

	_, err := s.db.Exec(`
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
		LIMIT ?`, projectPath, q, q, q, limit*2)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []Observation
	for rows.Next() {
		var obs Observation
		var embBlob []byte
		if err := rows.Scan(&obs.ID, &obs.SessionID, &obs.Type, &obs.Tags, &obs.Title, &obs.Narrative, &obs.RawData, &obs.TokenCount, &obs.CreatedAt, &embBlob); err != nil {
			return nil, err
		}

		if len(embBlob) > 0 {
			floats := make([]float32, len(embBlob)/4)
			binary.Read(bytes.NewReader(embBlob), binary.LittleEndian, &floats)
			obs.Embedding = floats
		}
		candidates = append(candidates, obs)
	}

	// 2. Score candidates
	var scored []ScoredObservation
	for _, obs := range candidates {
		score := float32(0.5) // Default for keyword match
		if len(queryVec) > 0 && len(obs.Embedding) == len(queryVec) {
			// Cosine similarity (dot product for normalized input)
			dot := float32(0)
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
