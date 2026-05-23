package store

import "strconv"

// SetAct records the run's current act ordinal (stored as text in current_act).
func (s *Store) SetAct(runID int64, act int) error {
	_, err := s.db.Exec(`UPDATE runs SET current_act = ? WHERE id = ?`, strconv.Itoa(act), runID)
	return err
}

// SetFloor records the run's current floor number.
func (s *Store) SetFloor(runID int64, floor int) error {
	_, err := s.db.Exec(`UPDATE runs SET current_floor = ? WHERE id = ?`, floor, runID)
	return err
}

// ActOrdinal parses a run's current_act text into a 1-based ordinal, defaulting
// to 1 when unset or unparseable.
func (r Run) ActOrdinal() int {
	if !r.CurrentAct.Valid {
		return 1
	}
	n, err := strconv.Atoi(r.CurrentAct.String)
	if err != nil || n < 1 {
		return 1
	}
	return n
}
