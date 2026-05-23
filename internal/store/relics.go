package store

import (
	"database/sql"
	"errors"
	"time"
)

type RunRelic struct {
	ID         int64
	RunID      int64
	RelicID    string
	Source     sql.NullString
	AddedFloor sql.NullInt64
	AddedAt    time.Time
}

func (s *Store) AddRelic(runID int64, relicID, source string, addedFloor *int) (int64, error) {
	var src any
	if source != "" {
		src = source
	}
	var floor any
	if addedFloor != nil {
		floor = *addedFloor
	}
	res, err := s.db.Exec(
		`INSERT INTO run_relics (run_id, relic_id, source, added_floor) VALUES (?, ?, ?, ?)`,
		runID, relicID, src, floor,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) RemoveRelic(runRelicID int64) error {
	res, err := s.db.Exec(`DELETE FROM run_relics WHERE id = ?`, runRelicID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("no such relic")
	}
	return nil
}

func (s *Store) RunRelics(runID int64) ([]RunRelic, error) {
	rows, err := s.db.Query(
		`SELECT id, run_id, relic_id, source, added_floor, added_at
		 FROM run_relics WHERE run_id = ? ORDER BY added_at ASC, id ASC`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunRelic
	for rows.Next() {
		var r RunRelic
		if err := rows.Scan(&r.ID, &r.RunID, &r.RelicID, &r.Source, &r.AddedFloor, &r.AddedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
