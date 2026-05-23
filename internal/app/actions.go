package app

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"spire-deck-manager/internal/analyze"
	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/render"
	"spire-deck-manager/internal/tui"
)

func (m *Model) startPicker(p pending, title string, items []tui.Item) (tea.Model, tea.Cmd) {
	if len(items) == 0 {
		m.status = "nothing to pick"
		return m, nil
	}
	m.pending = p
	m.picker = tui.NewPicker(title, items)
	m.screen = screenPicker
	return m, m.picker.Init()
}

func (m *Model) updatePicker(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.picker, cmd = m.picker.Update(msg)
	if !m.picker.Done() {
		return m, cmd
	}

	sel, ok := m.picker.Selected()
	p := m.pending
	m.pending = pendingNone
	m.screen = screenDashboard
	if !ok {
		m.status = "cancelled"
		return m, nil
	}
	return m.applyPick(p, sel)
}

func (m *Model) applyPick(p pending, sel tui.Item) (tea.Model, tea.Cmd) {
	switch p {
	case pendingAddCard:
		if _, err := m.store.AddCard(m.run.ID, sel.Key, false, "reward", nil); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "added " + sel.Label
		}
	case pendingRemoveCard:
		id, _ := strconv.ParseInt(sel.Key, 10, 64)
		if err := m.store.RemoveCard(id); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "removed " + sel.Label
		}
	case pendingUpgradeCard:
		id, _ := strconv.ParseInt(sel.Key, 10, 64)
		if err := m.store.UpgradeCard(id); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "upgraded " + sel.Label
		}
	case pendingAddRelic:
		if _, err := m.store.AddRelic(m.run.ID, sel.Key, "elite", nil); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "added " + sel.Label
		}
	case pendingRemoveRelic:
		id, _ := strconv.ParseInt(sel.Key, 10, 64)
		if err := m.store.RemoveRelic(id); err != nil {
			m.errMsg = err.Error()
		} else {
			m.status = "removed " + sel.Label
		}
	case pendingLogEncounterPick:
		return m.beginEncounterForm(sel)
	}
	return m, nil
}

func (m *Model) startAddCard() (tea.Model, tea.Cmd) {
	ch := m.codex.Character(m.run.CharacterID)
	if ch == nil {
		m.errMsg = "character not found in codex"
		return m, nil
	}
	cards := m.codex.CardsForCharacter(ch.ID)
	items := make([]tui.Item, 0, len(cards))
	for _, card := range cards {
		items = append(items, tui.Item{Key: card.ID, Label: card.Name, Detail: cardDetail(card)})
	}
	return m.startPicker(pendingAddCard, "Add card", items)
}

func (m *Model) startRemoveCard() (tea.Model, tea.Cmd) {
	deck, err := m.store.DeckCards(m.run.ID)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	items := make([]tui.Item, 0, len(deck))
	for _, rc := range deck {
		card := m.codex.Card(rc.CardID)
		label := rc.CardID
		detail := ""
		if card != nil {
			label = cardDisplay(card.Name, rc.Upgraded)
			detail = cardDetail(card)
		}
		items = append(items, tui.Item{Key: strconv.FormatInt(rc.ID, 10), Label: label, Detail: detail})
	}
	return m.startPicker(pendingRemoveCard, "Remove card", items)
}

func (m *Model) startUpgradeCard() (tea.Model, tea.Cmd) {
	deck, err := m.store.DeckCards(m.run.ID)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	items := make([]tui.Item, 0, len(deck))
	for _, rc := range deck {
		if rc.Upgraded {
			continue
		}
		card := m.codex.Card(rc.CardID)
		label := rc.CardID
		detail := ""
		if card != nil {
			label = card.Name
			detail = cardDetail(card)
		}
		items = append(items, tui.Item{Key: strconv.FormatInt(rc.ID, 10), Label: label, Detail: detail})
	}
	return m.startPicker(pendingUpgradeCard, "Upgrade card", items)
}

func (m *Model) startAddRelic() (tea.Model, tea.Cmd) {
	relics := m.codex.RelicsForCharacter(m.run.CharacterID)
	items := make([]tui.Item, 0, len(relics))
	for _, r := range relics {
		items = append(items, tui.Item{Key: r.ID, Label: r.Name, Detail: relicDetail(r)})
	}
	return m.startPicker(pendingAddRelic, "Add relic", items)
}

func (m *Model) startRemoveRelic() (tea.Model, tea.Cmd) {
	relics, err := m.store.RunRelics(m.run.ID)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	items := make([]tui.Item, 0, len(relics))
	for _, rr := range relics {
		name := rr.RelicID
		if r := m.codex.Relic(rr.RelicID); r != nil {
			name = r.Name
		}
		items = append(items, tui.Item{Key: strconv.FormatInt(rr.ID, 10), Label: name})
	}
	return m.startPicker(pendingRemoveRelic, "Remove relic", items)
}

func (m *Model) startLogEncounter() (tea.Model, tea.Cmd) {
	act := m.run.ActOrdinal()
	encs := m.codex.EncountersForAct(act)
	events := m.codex.EventsForAct(act)

	items := make([]tui.Item, 0, len(encs)+len(events))
	for _, e := range encs {
		kind := encounterKind(e)
		items = append(items, tui.Item{
			Key:    "enc:" + e.ID,
			Label:  e.Name,
			Detail: strings.Join(nonEmpty(kind, monsterRoster(e)), " · "),
		})
	}
	for _, ev := range events {
		items = append(items, tui.Item{
			Key:    "evt:" + ev.ID,
			Label:  ev.Name,
			Detail: "event",
		})
	}
	title := fmt.Sprintf("Log encounter — Act %d (%s)", act, codex.ActName(act))
	return m.startPicker(pendingLogEncounterPick, title, items)
}

func (m *Model) showDeck() (tea.Model, tea.Cmd) {
	deck, err := m.store.DeckCards(m.run.ID)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	m.textBody = render.Deck(deck, m.codex)
	m.screen = screenText
	return m, nil
}

func (m *Model) showStats() (tea.Model, tea.Cmd) {
	deck, err := m.store.DeckCards(m.run.ID)
	if err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	name := m.run.CharacterID
	if ch := m.codex.Character(m.run.CharacterID); ch != nil {
		name = ch.Name
	}
	m.statsProfile = analyze.Analyze(deck, m.codex)
	m.statsName = name
	m.statsYaw = render.DefaultCubeYaw
	m.textBody = render.Stats(m.statsProfile, m.statsName, m.statsYaw)
	m.screen = screenStats
	return m, nil
}

func (m *Model) advanceFloor() (tea.Model, tea.Cmd) {
	next := m.run.CurrentFloor + 1
	if err := m.store.SetFloor(m.run.ID, next); err != nil {
		m.errMsg = err.Error()
		return m, nil
	}
	m.refreshRun()
	m.status = fmt.Sprintf("floor %d", next)
	return m, nil
}

// --- detail helpers (kept local to keep the commands package decoupled) ---

func cardDisplay(name string, upgraded bool) string {
	if upgraded {
		return name + "+"
	}
	return name
}

func cardDetail(card *codex.Card) string {
	parts := []string{strings.ToLower(card.Color), card.Rarity, card.Type}
	if card.Cost != nil {
		parts = append(parts, fmt.Sprintf("cost %d", *card.Cost))
	}
	if card.Damage != nil {
		hits := 1
		if card.HitCount != nil {
			hits = *card.HitCount
		}
		if hits > 1 {
			parts = append(parts, fmt.Sprintf("%d×%d dmg", *card.Damage, hits))
		} else {
			parts = append(parts, fmt.Sprintf("%d dmg", *card.Damage))
		}
	}
	if card.Block != nil {
		parts = append(parts, fmt.Sprintf("%d blk", *card.Block))
	}
	return strings.Join(parts, " · ")
}

func relicDetail(r *codex.Relic) string {
	parts := []string{strings.ToLower(r.Rarity)}
	if r.Pool != "" && strings.ToLower(r.Pool) != "shared" {
		parts = append(parts, strings.ToLower(r.Pool)+"-only")
	}
	return strings.Join(parts, " · ")
}

func encounterKind(e *codex.Encounter) string {
	switch strings.ToLower(e.RoomType) {
	case "elite":
		return "elite"
	case "boss":
		return "boss"
	case "monster":
		if e.IsWeak {
			return "weak"
		}
		return "monster"
	}
	return strings.ToLower(e.RoomType)
}

func monsterRoster(e *codex.Encounter) string {
	if len(e.Monsters) == 0 {
		return ""
	}
	names := make([]string, 0, len(e.Monsters))
	for _, mm := range e.Monsters {
		names = append(names, mm.Name)
	}
	return strings.Join(names, ", ")
}

func nonEmpty(parts ...string) []string {
	out := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}
