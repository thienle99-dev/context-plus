package store

import "database/sql"

func (s *Store) UpsertCoverage(c FileCoverage) error {
	query := `
		INSERT INTO file_coverage (file_path, percent, uncovered_ranges, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(file_path) DO UPDATE SET
			percent = excluded.percent,
			uncovered_ranges = excluded.uncovered_ranges,
			updated_at = excluded.updated_at
	`
	_, err := s.db.Exec(query, c.FilePath, c.Percent, c.UncoveredRanges, c.UpdatedAt)
	return err
}

func (s *Store) GetCoverage(filePath string) (*FileCoverage, error) {
	query := `SELECT file_path, percent, uncovered_ranges, updated_at FROM file_coverage WHERE file_path = ?`
	row := s.db.QueryRow(query, filePath)

	var c FileCoverage
	if err := row.Scan(&c.FilePath, &c.Percent, &c.UncoveredRanges, &c.UpdatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}
	return &c, nil
}

func (s *Store) ListLowCoverageFiles(threshold float64) ([]FileCoverage, error) {
	query := `SELECT file_path, percent, uncovered_ranges, updated_at FROM file_coverage WHERE percent < ? ORDER BY percent ASC`
	rows, err := s.db.Query(query, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []FileCoverage
	for rows.Next() {
		var c FileCoverage
		if err := rows.Scan(&c.FilePath, &c.Percent, &c.UncoveredRanges, &c.UpdatedAt); err != nil {
			return nil, err
		}
		results = append(results, c)
	}
	return results, nil
}
