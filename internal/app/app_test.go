package app

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
	"spire-deck-manager/internal/tui"
)

func keyMsg(s string) tea.KeyMsg {
	if s == "enter" {
		return tea.KeyMsg{Type: tea.KeyEnter}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func newTestModel(t *testing.T) (*Model, *store.Store) {
	t.Helper()
	dir := t.TempDir()
	s, err := store.Open(dir + "/test.db")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	c, err := codex.Load("../../data")
	if err != nil {
		t.Fatalf("load codex: %v", err)
	}
	return &Model{store: s, codex: c, screen: screenDashboard}, s
}

func seedRun(t *testing.T, m *Model, s *store.Store, characterID string) int64 {
	t.Helper()
	id, err := s.CreateRun(store.Run{CharacterID: characterID, Ascension: 5})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	ch := m.codex.Character(characterID)
	for _, cid := range ch.StartingDeck {
		if _, err := s.AddCard(id, cid, false, "starting", nil); err != nil {
			t.Fatalf("seed card: %v", err)
		}
	}
	if err := s.SetAct(id, 1); err != nil {
		t.Fatalf("set act: %v", err)
	}
	m.refreshRun()
	return id
}

func TestDashboardNoRun(t *testing.T) {
	m, s := newTestModel(t)
	defer s.Close()
	v := m.viewDashboard()
	if !strings.Contains(v, "No active run") {
		t.Fatalf("expected no-run dashboard, got:\n%s", v)
	}
}

func TestDashboardWithRun(t *testing.T) {
	m, s := newTestModel(t)
	defer s.Close()
	seedRun(t, m, s, "REGENT")

	v := m.viewDashboard()
	if !strings.Contains(v, "Run #") {
		t.Fatalf("expected run header, got:\n%s", v)
	}
	if !strings.Contains(v, "Act 1") || !strings.Contains(v, "Overgrowth") {
		t.Fatalf("expected act line, got:\n%s", v)
	}
}

func TestAddCardFlow(t *testing.T) {
	m, s := newTestModel(t)
	defer s.Close()
	id := seedRun(t, m, s, "REGENT")

	before, _ := s.DeckCards(id)

	// press 'a' to open the add-card picker
	nm, _ := m.Update(keyMsg("a"))
	m = nm.(*Model)
	if m.screen != screenPicker || m.pending != pendingAddCard {
		t.Fatalf("expected add-card picker; screen=%d pending=%d", m.screen, m.pending)
	}

	// type "begone" then enter — should resolve to a Regent card (BEGONE!)
	for _, r := range "begone" {
		nm, _ = m.Update(keyMsg(string(r)))
		m = nm.(*Model)
	}
	nm, _ = m.Update(keyMsg("enter"))
	m = nm.(*Model)

	if m.screen != screenDashboard {
		t.Fatalf("expected return to dashboard, got screen=%d", m.screen)
	}
	after, _ := s.DeckCards(id)
	if len(after) != len(before)+1 {
		t.Fatalf("expected deck to grow by 1: before=%d after=%d", len(before), len(after))
	}
	if !strings.HasPrefix(m.status, "added ") {
		t.Fatalf("expected added status, got %q", m.status)
	}
}

func TestBossAdvancesAct(t *testing.T) {
	m, s := newTestModel(t)
	defer s.Close()
	id := seedRun(t, m, s, "REGENT")

	// open log-encounter picker (act 1)
	nm, _ := m.Update(keyMsg("l"))
	m = nm.(*Model)
	if m.screen != screenPicker || m.pending != pendingLogEncounterPick {
		t.Fatalf("expected encounter picker; screen=%d pending=%d", m.screen, m.pending)
	}

	// simulate the picker resolving to an act-1 boss directly
	bossID := firstBoss(t, m, 1)
	m.beginEncounterForm(tui.Item{Key: "enc:" + bossID, Label: m.codex.Encounter(bossID).Name})
	if m.pending != pendingLogEncounterForm {
		t.Fatalf("expected outcome form pending, got %d", m.pending)
	}

	// fill the form bindings as the user would, then finish
	m.fOutcome = "won"
	m.pending = pendingLogEncounterForm
	if _, _ = m.applyForm(); m.run.ActOrdinal() != 2 {
		t.Fatalf("expected act to advance to 2, got %d (status=%q)", m.run.ActOrdinal(), m.status)
	}
	_ = id
}

func firstBoss(t *testing.T, m *Model, act int) string {
	t.Helper()
	for _, e := range m.codex.EncountersForAct(act) {
		if encounterKind(e) == "boss" {
			return e.ID
		}
	}
	t.Fatalf("no boss found for act %d", act)
	return ""
}
