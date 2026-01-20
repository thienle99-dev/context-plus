package store

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"sort"
	"time"
)

func (s *Store) SearchCodeEmbeddings(ctx context.Context, queryVec []float32, limit int) ([]ScoredChunk, error) {
	start := time.Now()
	defer func() {
		s.LogHeavyQuery("SearchCodeEmbeddings", time.Since(start).Milliseconds(), fmt.Sprintf("vec_len=%d limit=%d", len(queryVec), limit))
	}()

	chunkVecs, err := s.GetAllChunkVectors(ctx)
	if err != nil {
		return nil, err
	}

	type scoreItem struct {
		id    int64
		score float32
	}
	var scores []scoreItem

	for id, v := range chunkVecs {
		if len(v) != len(queryVec) {
			continue
		}
		dot := float32(0)
		for i, val := range v {
			dot += val * queryVec[i]
		}
		// Assuming normalized vectors from OpenAI
		scores = append(scores, scoreItem{id, dot})
	}

	sort.Slice(scores, func(i, j int) bool {
		return scores[i].score > scores[j].score
	})

	if len(scores) > limit {
		scores = scores[:limit]
	}

	var results []ScoredChunk
	for _, item := range scores {
		chunk, err := s.GetChunk(ctx, item.id)
		if err == nil {
			results = append(results, ScoredChunk{
				CodeChunk: chunk,
				Score:     item.score,
			})
		}
	}
	return results, nil
}

func (s *Store) GetAllChunkVectors(ctx context.Context) (map[int64][]float32, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT chunk_id, vector FROM vec_code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	results := make(map[int64][]float32)
	for rows.Next() {
		var id int64
		var blob []byte
		if err := rows.Scan(&id, &blob); err != nil {
			return nil, err
		}

		// Try binary decoding
		floats := make([]float32, len(blob)/4)
		if err := binary.Read(bytes.NewReader(blob), binary.LittleEndian, &floats); err != nil {
			continue
		}
		results[id] = floats
	}
	return results, nil
}

func (s *Store) GetChunk(ctx context.Context, id int64) (CodeChunk, error) {
	row := s.db.QueryRowContext(ctx, `SELECT file_path, start_line, end_line, text FROM chunks WHERE id = ?`, id)
	var c CodeChunk
	err := row.Scan(&c.FilePath, &c.StartLine, &c.EndLine, &c.Text)
	return c, err
}
