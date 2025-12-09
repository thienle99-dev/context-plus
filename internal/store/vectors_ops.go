package store

import (
	"bytes"
	"encoding/binary"
)

func (s *Store) GetAllChunkVectors() (map[int64][]float32, error) {
	rows, err := s.db.Query(`SELECT chunk_id, vector FROM vec_code`)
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

		floats := make([]float32, len(blob)/4)
		if err := binary.Read(bytes.NewReader(blob), binary.LittleEndian, &floats); err != nil {
			continue
		}
		results[id] = floats
	}
	return results, nil
}

func (s *Store) GetChunk(id int64) (CodeChunk, error) {
	row := s.db.QueryRow(`SELECT file_path, start_line, end_line, text FROM chunks WHERE id = ?`, id)
	var c CodeChunk
	err := row.Scan(&c.FilePath, &c.StartLine, &c.EndLine, &c.Text)
	return c, err
}
