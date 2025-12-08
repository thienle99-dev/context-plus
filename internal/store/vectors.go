package store

import (
	"encoding/json"
	"math"
	"sort"
)

func (s *Store) SaveCodeEmbedding(chunkID int64, vector []float32) error {
	data, err := json.Marshal(vector)
	if err != nil {
		return err
	}
	// Use INSERT OR REPLACE
	_, err = s.db.Exec(`INSERT OR REPLACE INTO vec_code (chunk_id, vector) VALUES (?, ?)`, chunkID, data)
	return err
}

type VectorResult struct {
	ChunkID int64
	Score   float32
}

func (s *Store) SearchCodeEmbeddings(queryVec []float32, limit int) ([]VectorResult, error) {
	rows, err := s.db.Query(`SELECT chunk_id, vector FROM vec_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var candidates []VectorResult

	for rows.Next() {
		var id int64
		var data []byte
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		var vec []float32
		if err := json.Unmarshal(data, &vec); err != nil {
			continue
		}

		score := cosineSimilarity(queryVec, vec)
		candidates = append(candidates, VectorResult{ChunkID: id, Score: score})
	}

	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	if len(candidates) > limit {
		return candidates[:limit], nil
	}
	return candidates, nil
}

func cosineSimilarity(a, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}
	var dot, magA, magB float32
	for i := 0; i < len(a); i++ {
		dot += a[i] * b[i]
		magA += a[i] * a[i]
		magB += b[i] * b[i]
	}
	if magA == 0 || magB == 0 {
		return 0
	}
	return dot / (float32(math.Sqrt(float64(magA))) * float32(math.Sqrt(float64(magB))))
}
