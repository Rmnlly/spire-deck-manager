package store

import (
	"database/sql"
	"errors"
	"time"
)

// Run is a single attempt at the Spire — one character, one Neow's blessing,
// played from start to either victory, defeat, or abandonment.
type Run struct {
	ID            int64
	CharacterID   string
	NeowsBlessing string
	Ascension     int
	StartedAt     time.Time
	EndedAt       sql.NullTime
	Outcome       sql.NullString // "won" | "lost" | "abandoned"
	CurrentAct    sql.NullString
	CurrentFloor  int
	IsActive      bool
	Notes         sql.NullString
}

// CreateRun inserts a new run and marks it active, clearing any previously
// active run in the same transaction.
func (s *Store) CreateRun(r Run) (int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`UPDATE runs SET is_active = 0 WHERE is_active = 1`); err != nil {
		return 0, err
	}

	res, err := tx.Exec(
		`INSERT INTO runs (character_id, neows_blessing, ascension, is_active)
		 VALUES (?, ?, ?, 1)`,
		r.CharacterID, nullableString(r.NeowsBlessing), r.Ascension,
	)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, tx.Commit()
}

// ActiveRun returns the currently-active run or (nil, nil) if none.
func (s *Store) ActiveRun() (*Run, error) {
	row := s.db.QueryRow(`SELECT id, character_id, neows_blessing, ascension,
	    started_at, ended_at, outcome, current_act, current_floor, is_active, notes
	    FROM runs WHERE is_active = 1 LIMIT 1`)
	return scanRun(row)
}

// GetRun fetches a single run by id.
func (s *Store) GetRun(id int64) (*Run, error) {
	row := s.db.QueryRow(`SELECT id, character_id, neows_blessing, ascension,
	    started_at, ended_at, outcome, current_act, current_floor, is_active, notes
	    FROM runs WHERE id = ?`, id)
	return scanRun(row)
}

// ListRuns returns all runs, newest first.
func (s *Store) ListRuns() ([]Run, error) {
	rows, err := s.db.Query(`SELECT id, character_id, neows_blessing, ascension,
	    started_at, ended_at, outcome, current_act, current_floor, is_active, notes
	    FROM runs ORDER BY started_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Run
	for rows.Next() {
		r, err := scanRun(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

// SetActive marks the given run as the active one and deactivates the rest.
func (s *Store) SetActive(id int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE runs SET is_active = 0 WHERE is_active = 1`); err != nil {
		return err
	}
	res, err := tx.Exec(`UPDATE runs SET is_active = 1 WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("no such run")
	}
	return tx.Commit()
}

// EndRun records an outcome and deactivates the run.
func (s *Store) EndRun(id int64, outcome string) error {
	_, err := s.db.Exec(
		`UPDATE runs SET outcome = ?, ended_at = CURRENT_TIMESTAMP, is_active = 0 WHERE id = ?`,
		outcome, id,
	)
	return err
}

type scanner interface {
	Scan(dest ...any) error
}

func scanRun(s scanner) (*Run, error) {
	var r Run
	err := s.Scan(
		&r.ID, &r.CharacterID, nullableScan(&r.NeowsBlessing), &r.Ascension,
		&r.StartedAt, &r.EndedAt, &r.Outcome, &r.CurrentAct, &r.CurrentFloor,
		&r.IsActive, &r.Notes,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func nullableScan(dst *string) any {
	return &nullStringTarget{dst: dst}
}

type nullStringTarget struct{ dst *string }

func (n *nullStringTarget) Scan(src any) error {
	if src == nil {
		*n.dst = ""
		return nil
	}
	switch v := src.(type) {
	case string:
		*n.dst = v
	case []byte:
		*n.dst = string(v)
	}
	return nil
}
