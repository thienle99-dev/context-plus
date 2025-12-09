package store

import "time"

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
