package render

import "spire-deck-manager/internal/codex"

// EncounterName resolves a logged encounter's ref id to a display name,
// checking encounters, then events, then individual monsters. Falls back to
// the raw id.
func EncounterName(c *codex.Codex, refID string) string {
	if enc := c.Encounter(refID); enc != nil {
		return enc.Name
	}
	if ev := c.Event(refID); ev != nil {
		return ev.Name
	}
	if mon := c.Monster(refID); mon != nil {
		return mon.Name
	}
	return refID
}
