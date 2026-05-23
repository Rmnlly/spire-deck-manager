package app

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
	"spire-deck-manager/internal/tui"
)

func (m *Model) updateForm(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.form == nil {
		m.screen = screenDashboard
		return m, nil
	}
	fm, cmd := m.form.Update(msg)
	if f, ok := fm.(*huh.Form); ok {
		m.form = f
	}
	switch m.form.State {
	case huh.StateCompleted:
		return m.applyForm()
	case huh.StateAborted:
		m.pending = pendingNone
		m.screen = screenDashboard
		m.form = nil
		m.status = "cancelled"
		return m, nil
	}
	return m, cmd
}

func (m *Model) applyForm() (tea.Model, tea.Cmd) {
	p := m.pending
	m.pending = pendingNone
	m.screen = screenDashboard
	m.form = nil
	switch p {
	case pendingNewRun:
		return m.finishNewRun()
	case pendingLogEncounterForm:
		return m.finishLogEncounter()
	}
	return m, nil
}

func (m *Model) startNewRun() (tea.Model, tea.Cmd) {
	if len(m.codex.Characters) == 0 {
		m.errMsg = "no characters loaded — run `spire codex refresh`"
		return m, nil
	}
	opts := make([]huh.Option[string], 0, len(m.codex.Characters))
	for _, ch := range m.codex.Characters {
		label := fmt.Sprintf("%s — HP %d · %d energy", ch.Name, ch.StartingHP, ch.MaxEnergy)
		opts = append(opts, huh.NewOption(label, ch.ID))
	}
	m.fCharacter, m.fBlessing, m.fAscension = "", "", ""

	blessingField := m.blessingField()
	m.form = huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().Title("Character").Options(opts...).Value(&m.fCharacter),
		blessingField,
		huh.NewInput().Title("Ascension").Description("0–20, optional").Validate(validateAscension).Value(&m.fAscension),
	))
	m.pending = pendingNewRun
	m.screen = screenForm
	return m, m.form.Init()
}

// blessingField returns a filterable Select over the curated blessing list, or
// a free-text input when no list is available.
func (m *Model) blessingField() huh.Field {
	if len(m.codex.Blessings) == 0 {
		return huh.NewInput().
			Title("Neow's Blessing").
			Description("free text, optional").
			Value(&m.fBlessing)
	}
	opts := make([]huh.Option[string], 0, len(m.codex.Blessings))
	for _, bl := range m.codex.Blessings {
		opts = append(opts, huh.NewOption(bl.Name, bl.Name))
	}
	return huh.NewSelect[string]().
		Title("Neow's Blessing").
		Description("type / to filter").
		Filtering(true).
		Options(opts...).
		Value(&m.fBlessing)
}

func (m *Model) finishNewRun() (tea.Model, tea.Cmd) {
	if strings.TrimSpace(m.fCharacter) == "" {
		m.errMsg = "no character selected"
		return m, nil
	}
	asc := 0
	if s := strings.TrimSpace(m.fAscension); s != "" {
		asc, _ = strconv.Atoi(s)
	}
	id, err := m.store.CreateRun(store.Run{
		CharacterID:   m.fCharacter,
		NeowsBlessing: m.fBlessing,
		Ascension:     asc,
	})
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	if ch := m.codex.Character(m.fCharacter); ch != nil {
		for _, cid := range ch.StartingDeck {
			if _, err := m.store.AddCard(id, cid, false, "starting", nil); err != nil {
				m.errMsg = err.Error()
				return m, nil
			}
		}
		for _, rid := range ch.StartingRelics {
			if _, err := m.store.AddRelic(id, rid, "starting", nil); err != nil {
				m.errMsg = err.Error()
				return m, nil
			}
		}
	}
	_ = m.store.SetAct(id, 1)
	m.refreshRun()
	m.status = fmt.Sprintf("started run #%d", id)
	return m, nil
}

func (m *Model) beginEncounterForm(sel tui.Item) (tea.Model, tea.Cmd) {
	refID := sel.Key
	kind := "event"
	act := ""
	switch {
	case strings.HasPrefix(sel.Key, "enc:"):
		refID = strings.TrimPrefix(sel.Key, "enc:")
		if e := m.codex.Encounter(refID); e != nil {
			kind = encounterKind(e)
			act = e.Act
		}
	case strings.HasPrefix(sel.Key, "evt:"):
		refID = strings.TrimPrefix(sel.Key, "evt:")
		kind = "event"
		if ev := m.codex.Event(refID); ev != nil {
			act = ev.Act
		}
	}
	m.enc = encScratch{refID: refID, name: sel.Label, kind: kind, act: act}
	m.fOutcome, m.fHPBefore, m.fHPAfter, m.fNotes = "", "", "", ""

	m.form = huh.NewForm(huh.NewGroup(
		huh.NewSelect[string]().Title("Outcome").Options(
			huh.NewOption("Won", "won"),
			huh.NewOption("Lost", "lost"),
			huh.NewOption("Fled", "fled"),
			huh.NewOption("Completed (event)", "completed"),
		).Value(&m.fOutcome),
		huh.NewInput().Title("HP before").Description("optional").Validate(optionalInt).Value(&m.fHPBefore),
		huh.NewInput().Title("HP after").Description("optional").Validate(optionalInt).Value(&m.fHPAfter),
		huh.NewInput().Title("Notes").Description("optional").Value(&m.fNotes),
	))
	m.pending = pendingLogEncounterForm
	m.screen = screenForm
	return m, m.form.Init()
}

func (m *Model) finishLogEncounter() (tea.Model, tea.Cmd) {
	floor := m.run.CurrentFloor + 1
	in := store.LogEncounterInput{
		Floor:   &floor,
		ActID:   m.enc.act,
		Kind:    m.enc.kind,
		RefID:   m.enc.refID,
		Outcome: m.fOutcome,
		Notes:   m.fNotes,
	}
	if n, ok := parseOptionalInt(m.fHPBefore); ok {
		in.HPBefore = &n
	}
	if n, ok := parseOptionalInt(m.fHPAfter); ok {
		in.HPAfter = &n
	}
	if _, err := m.store.LogEncounter(m.run.ID, in); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	_ = m.store.SetFloor(m.run.ID, floor)

	msg := fmt.Sprintf("logged %s (%s)", m.enc.name, m.fOutcome)
	if m.enc.kind == "boss" && m.fOutcome == "won" {
		act := m.run.ActOrdinal()
		if act < codex.ActCount {
			_ = m.store.SetAct(m.run.ID, act+1)
			msg += fmt.Sprintf(" — advanced to Act %d (%s)", act+1, codex.ActName(act+1))
		} else {
			msg += " — final boss down!"
		}
	}
	m.refreshRun()
	m.status = msg
	return m, nil
}

func validateAscension(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return fmt.Errorf("must be a number")
	}
	if n < 0 || n > 20 {
		return fmt.Errorf("must be 0–20")
	}
	return nil
}

func optionalInt(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	if _, err := strconv.Atoi(s); err != nil {
		return fmt.Errorf("must be a number")
	}
	return nil
}

func parseOptionalInt(s string) (int, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, false
	}
	return n, true
}
