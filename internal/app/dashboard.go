package app

import (
	"fmt"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"spire-deck-manager/internal/analyze"
	"spire-deck-manager/internal/art"
	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/render"
	"spire-deck-manager/internal/store"
)

var (
	dashTitleStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("213"))
	headerStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	labelStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("250"))
	subtleStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	keyStyle       = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("154"))
	okStyle        = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	errStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("203"))
	attackStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("203"))
	blockStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("75"))
	actStyle       = lipgloss.NewStyle().Foreground(lipgloss.Color("220"))
)

const (
	artWidth = 20
	maxWidth = 96
)

func hint(s string) string { return subtleStyle.Italic(true).Render(s) }

// accentColor maps a character's theme color to a lipgloss color used for the
// dashboard border and run header.
func accentColor(theme string) lipgloss.Color {
	switch strings.ToLower(theme) {
	case "red":
		return lipgloss.Color("203")
	case "green":
		return lipgloss.Color("42")
	case "blue":
		return lipgloss.Color("75")
	case "purple":
		return lipgloss.Color("141")
	case "orange":
		return lipgloss.Color("215")
	}
	return lipgloss.Color("75")
}

func (m *Model) boxWidth() int {
	w := m.width
	if w <= 0 {
		w = 80
	}
	w -= 4 // border + outer margin
	if w > maxWidth {
		w = maxWidth
	}
	if w < 40 {
		w = 40
	}
	return w
}

func (m *Model) updateDashboard(msg tea.Msg) (tea.Model, tea.Cmd) {
	km, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	m.errMsg = ""
	switch km.String() {
	case "q", "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	case "n":
		return m.startNewRun()
	}

	// Everything below needs an active run.
	if m.run == nil {
		m.status = "no active run — press n to start one"
		return m, nil
	}

	switch km.String() {
	case "a":
		return m.startAddCard()
	case "x":
		return m.startRemoveCard()
	case "u":
		return m.startUpgradeCard()
	case "r":
		return m.startAddRelic()
	case "X":
		return m.startRemoveRelic()
	case "l":
		return m.startLogEncounter()
	case "d":
		return m.showDeck()
	case "s":
		return m.showStats()
	case "f":
		return m.advanceFloor()
	}
	return m, nil
}

func (m *Model) viewDashboard() string {
	var b strings.Builder
	b.WriteString(dashTitleStyle.Render("  spire — Slay the Spire 2"))
	b.WriteString("\n\n")

	if m.run == nil {
		box := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("244")).
			Padding(1, 3).
			Render("No active run.\n\nPress " + keyStyle.Render("n") + " to start one.")
		b.WriteString(box)
		b.WriteString("\n\n")
		b.WriteString(m.statusLine())
		b.WriteString(actionBar(false))
		return b.String()
	}

	accent := accentColor(m.characterTheme())
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(accent).
		Padding(0, 2).
		Width(m.boxWidth()).
		Render(m.dashboardBody())

	b.WriteString(box)
	b.WriteString("\n\n")
	b.WriteString(m.statusLine())
	b.WriteString(actionBar(true))
	return b.String()
}

func (m *Model) characterTheme() string {
	if ch := m.codex.Character(m.run.CharacterID); ch != nil {
		return ch.Color
	}
	return ""
}

// dashboardBody joins the character art and the run info panel side by side.
func (m *Model) dashboardBody() string {
	info := m.infoPanel()
	artStr := m.characterArt(artWidth)
	if artStr == "" {
		return info
	}
	gap := lipgloss.NewStyle().Width(3).Render("")
	return lipgloss.JoinHorizontal(lipgloss.Top, artStr, gap, info)
}

func (m *Model) infoPanel() string {
	r := m.run
	c := m.codex
	name := r.CharacterID
	if ch := c.Character(r.CharacterID); ch != nil {
		name = ch.Name
	}

	deck, _ := m.store.DeckCards(r.ID)
	relics, _ := m.store.RunRelics(r.ID)
	prof := analyze.Analyze(deck, c)

	act := r.ActOrdinal()
	accent := lipgloss.NewStyle().Bold(true).Foreground(accentColor(m.characterTheme()))

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", accent.Render(fmt.Sprintf("Run #%d · %s · A%d", r.ID, name, r.Ascension)))
	fmt.Fprintf(&b, "%s %s\n",
		labelStyle.Render("Location:"),
		actStyle.Render(fmt.Sprintf("Act %d %s · floor %d", act, codex.ActName(act), r.CurrentFloor)))
	if r.NeowsBlessing != "" {
		fmt.Fprintf(&b, "%s %s\n", labelStyle.Render("Blessing:"), r.NeowsBlessing)
	}
	fmt.Fprintf(&b, "%s %d  %s\n",
		labelStyle.Render("Deck:"), len(deck),
		subtleStyle.Render(fmt.Sprintf("(%d atk · %d skl · %d pwr)", prof.AttackCards, prof.SkillCards, prof.PowerCards)))
	fmt.Fprintf(&b, "%s %s   %s %s\n",
		labelStyle.Render("Attack"), attackStyle.Render(fmt.Sprintf("%d", prof.Attack)),
		labelStyle.Render("Block"), blockStyle.Render(fmt.Sprintf("%d", prof.Block)))
	fmt.Fprintf(&b, "%s %s\n", labelStyle.Render("Relics:"), relicSummary(relics, c))

	recent := m.recentEncounters(3)
	if recent != "" {
		fmt.Fprintf(&b, "\n%s\n%s", subtleStyle.Render("recent:"), recent)
	}
	return strings.TrimRight(b.String(), "\n")
}

// characterArt returns cached ANSI art for the active character, rendering it
// on first use.
func (m *Model) characterArt(width int) string {
	id := m.run.CharacterID
	if m.artCache == nil {
		m.artCache = map[string]string{}
	}
	if a, ok := m.artCache[id]; ok {
		return a
	}
	rendered := ""
	if ch := m.codex.Character(id); ch != nil && ch.ImageURL != "" {
		rel := strings.TrimPrefix(ch.ImageURL, "/static/images/")
		path := filepath.Join("data", "images", rel)
		if a, err := art.RenderFile(path, width); err == nil {
			rendered = a
		}
	}
	m.artCache[id] = rendered
	return rendered
}

func relicSummary(relics []store.RunRelic, c *codex.Codex) string {
	if len(relics) == 0 {
		return subtleStyle.Render("(none)")
	}
	names := make([]string, 0, len(relics))
	for _, rr := range relics {
		name := rr.RelicID
		if r := c.Relic(rr.RelicID); r != nil {
			name = r.Name
		}
		names = append(names, name)
	}
	return strings.Join(names, ", ")
}

func (m *Model) recentEncounters(n int) string {
	log, err := m.store.ListEncounters(m.run.ID)
	if err != nil || len(log) == 0 {
		return ""
	}
	start := len(log) - n
	if start < 0 {
		start = 0
	}
	var b strings.Builder
	for _, e := range log[start:] {
		name := "(unknown)"
		if e.RefID.Valid {
			name = render.EncounterName(m.codex, e.RefID.String)
		}
		floor := "?"
		if e.Floor.Valid {
			floor = fmt.Sprintf("%d", e.Floor.Int64)
		}
		outcome := "?"
		if e.Outcome.Valid {
			outcome = e.Outcome.String
		}
		fmt.Fprintf(&b, "  f%s · %s · %s\n", floor, name, outcome)
	}
	return strings.TrimRight(b.String(), "\n")
}

func (m *Model) statusLine() string {
	if m.errMsg != "" {
		return errStyle.Render("✗ "+m.errMsg) + "\n\n"
	}
	if m.status != "" {
		return okStyle.Render("· "+m.status) + "\n\n"
	}
	return ""
}

func actionBar(hasRun bool) string {
	if !hasRun {
		return key("n") + " new run   " + key("q") + " quit"
	}
	line1 := key("a") + " add card   " + key("x") + " remove   " + key("u") + " upgrade"
	line2 := key("r") + " add relic  " + key("X") + " rm relic   " + key("l") + " log encounter"
	line3 := key("d") + " deck   " + key("s") + " stats   " + key("f") + " +floor"
	line4 := key("n") + " new run   " + key("q") + " quit"
	return strings.Join([]string{line1, line2, line3, line4}, "\n")
}

func key(k string) string {
	return "[" + keyStyle.Render(k) + "]"
}
