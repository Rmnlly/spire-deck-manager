package analyze

import (
	"testing"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
)

// Heavenly Drill stores its X threshold ("Double X if it's 4 or more") in
// energy_gain, but doesn't actually gain energy — it must be excluded, while a
// genuine gainer (Alignment, +2) still counts.
func TestEnergyGainExcludesThresholdCards(t *testing.T) {
	c, err := codex.Load("../../data")
	if err != nil {
		t.Fatalf("load codex: %v", err)
	}
	deck := []store.RunCard{
		{CardID: "HEAVENLY_DRILL"},
		{CardID: "ALIGNMENT"},
	}
	if got := Analyze(deck, c).EnergyGen; got != 2 {
		t.Fatalf("EnergyGen = %d, want 2 (Alignment only; Heavenly Drill excluded)", got)
	}
}
