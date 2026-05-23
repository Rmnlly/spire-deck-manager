package store

import (
	"database/sql"
	"errors"
	"time"
)

// RunCard is a single card instance in a run's deck. removed_at is non-null
// when a card has been transformed, exhausted-out, or otherwise lost — we
// soft-delete to preserve deck history.
type RunCard struct {
	ID         int64
	RunID      int64
	CardID     string
	Upgraded   bool
	Source     sql.NullString
	AddedFloor sql.NullInt64
	AddedAt    time.Time
	RemovedAt  sql.NullTime
}

func (s *Store) AddCard(runID int64, cardID string, upgraded bool, source string, addedFloor *int) (int64, error) {
	var src any
	if source != "" {
		src = source
	}
	var floor any
	if addedFloor != nil {
		floor = *addedFloor
	}
	res, err := s.db.Exec(
		`INSERT INTO run_cards (run_id, card_id, upgraded, source, added_floor)
		 VALUES (?, ?, ?, ?, ?)`,
		runID, cardID, boolInt(upgraded), src, floor,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// RemoveCard soft-deletes a row in run_cards.
func (s *Store) RemoveCard(runCardID int64) error {
	res, err := s.db.Exec(
		`UPDATE run_cards SET removed_at = CURRENT_TIMESTAMP
		 WHERE id = ? AND removed_at IS NULL`,
		runCardID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("card not in deck (already removed?)")
	}
	return nil
}

func (s *Store) UpgradeCard(runCardID int64) error {
	res, err := s.db.Exec(
		`UPDATE run_cards SET upgraded = 1
		 WHERE id = ? AND removed_at IS NULL AND upgraded = 0`,
		runCardID,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return errors.New("nothing to upgrade (already upgraded or removed)")
	}
	return nil
}

// DeckCards returns every active (non-removed) card in the run's deck,
// ordered by when it was added.
func (s *Store) DeckCards(runID int64) ([]RunCard, error) {
	rows, err := s.db.Query(
		`SELECT id, run_id, card_id, upgraded, source, added_floor, added_at, removed_at
		 FROM run_cards
		 WHERE run_id = ? AND removed_at IS NULL
		 ORDER BY added_at ASC, id ASC`,
		runID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RunCard
	for rows.Next() {
		var rc RunCard
		var upgInt int
		if err := rows.Scan(
			&rc.ID, &rc.RunID, &rc.CardID, &upgInt, &rc.Source,
			&rc.AddedFloor, &rc.AddedAt, &rc.RemovedAt,
		); err != nil {
			return nil, err
		}
		rc.Upgraded = upgInt != 0
		out = append(out, rc)
	}
	return out, rows.Err()
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
