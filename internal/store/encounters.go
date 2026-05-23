package store

import (
	"database/sql"
	"time"
)

// RunEncounter is one entry in the active run's combat/event log.
type RunEncounter struct {
	ID         int64
	RunID      int64
	Floor      sql.NullInt64
	ActID      sql.NullString
	Kind       sql.NullString // "monster" | "elite" | "boss" | "event" | "weak"
	RefID      sql.NullString // encounter id, event id, or monster id
	Outcome    sql.NullString // "won" | "lost" | "fled" | "completed"
	HPBefore   sql.NullInt64
	HPAfter    sql.NullInt64
	Notes      sql.NullString
	OccurredAt time.Time
}

type LogEncounterInput struct {
	Floor    *int
	ActID    string
	Kind     string
	RefID    string
	Outcome  string
	HPBefore *int
	HPAfter  *int
	Notes    string
}

func (s *Store) LogEncounter(runID int64, in LogEncounterInput) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO run_encounters
		 (run_id, floor, act_id, kind, ref_id, outcome, hp_before, hp_after, notes)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		runID,
		nullableInt(in.Floor),
		nullableString(in.ActID),
		nullableString(in.Kind),
		nullableString(in.RefID),
		nullableString(in.Outcome),
		nullableInt(in.HPBefore),
		nullableInt(in.HPAfter),
		nullableString(in.Notes),
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) ListEncounters(runID int64) ([]RunEncounter, error) {
	rows, err := s.db.Query(
		`SELECT id, run_id, floor, act_id, kind, ref_id, outcome,
		        hp_before, hp_after, notes, occurred_at
		 FROM run_encounters WHERE run_id = ?
		 ORDER BY occurred_at ASC, id ASC`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []RunEncounter
	for rows.Next() {
		var e RunEncounter
		if err := rows.Scan(
			&e.ID, &e.RunID, &e.Floor, &e.ActID, &e.Kind, &e.RefID,
			&e.Outcome, &e.HPBefore, &e.HPAfter, &e.Notes, &e.OccurredAt,
		); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func nullableInt(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
