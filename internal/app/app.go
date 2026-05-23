// Package app implements the interactive dashboard TUI launched by bare `spire`.
package app

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"

	"spire-deck-manager/internal/analyze"
	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/render"
	"spire-deck-manager/internal/store"
	"spire-deck-manager/internal/tui"
)

type screen int

const (
	screenDashboard screen = iota
	screenPicker
	screenForm
	screenText
	screenStats
)

// cubeYawStep is how far ←/→ rotate the volume cube per keypress (radians).
const cubeYawStep = 0.22

// pending identifies what an in-flight picker or form is collecting, so the
// completion handler knows how to apply the result.
type pending int

const (
	pendingNone pending = iota
	pendingAddCard
	pendingRemoveCard
	pendingUpgradeCard
	pendingAddRelic
	pendingRemoveRelic
	pendingLogEncounterPick
	pendingLogEncounterForm
	pendingNewRun
)

// Model is the root bubbletea model for the dashboard TUI.
type Model struct {
	store *store.Store
	codex *codex.Codex
	run   *store.Run

	screen  screen
	pending pending

	picker tui.Picker
	form   *huh.Form

	// scratch for multi-step flows
	enc encScratch

	// new-run form bindings
	fCharacter string
	fBlessing  string
	fAscension string

	// encounter outcome form bindings
	fOutcome  string
	fHPBefore string
	fHPAfter  string
	fNotes    string

	textTitle string
	textBody  string

	// stats screen: cached so ←/→ can re-render the rotating cube without
	// re-querying the deck.
	statsProfile analyze.Profile
	statsName    string
	statsYaw     float64

	artCache map[string]string

	status   string
	errMsg   string
	width    int
	height   int
	quitting bool
}

// encScratch holds the encounter chosen in the picker while its outcome form
// is being filled in.
type encScratch struct {
	refID string
	name  string
	kind  string
	act   string
}

// Run loads data, opens the store, and runs the dashboard TUI to completion.
func Run() error {
	s, err := store.Open("runs.db")
	if err != nil {
		return err
	}
	defer s.Close()

	c, err := codex.Load("data")
	if err != nil {
		return err
	}

	run, err := s.ActiveRun()
	if err != nil {
		return err
	}

	m := &Model{store: s, codex: c, run: run, screen: screenDashboard}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

func (m *Model) Init() tea.Cmd { return nil }

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = ws.Width, ws.Height
		// fall through so sub-models also receive the size
	}

	switch m.screen {
	case screenPicker:
		return m.updatePicker(msg)
	case screenForm:
		return m.updateForm(msg)
	case screenText:
		return m.updateText(msg)
	case screenStats:
		return m.updateStats(msg)
	default:
		return m.updateDashboard(msg)
	}
}

func (m *Model) View() string {
	switch m.screen {
	case screenPicker:
		return m.picker.View()
	case screenForm:
		if m.form != nil {
			return m.form.View()
		}
		return ""
	case screenText:
		return m.viewText()
	case screenStats:
		return m.viewStats()
	default:
		return m.viewDashboard()
	}
}

// refreshRun re-reads the active run so the dashboard reflects mutations.
func (m *Model) refreshRun() {
	run, err := m.store.ActiveRun()
	if err != nil {
		m.errMsg = err.Error()
		return
	}
	m.run = run
}

func (m *Model) updateText(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "q", "enter":
			m.screen = screenDashboard
		}
	}
	return m, nil
}

func (m *Model) viewText() string {
	return m.textBody + "\n" + hint("esc/q back")
}

func (m *Model) updateStats(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "esc", "q":
			m.screen = screenDashboard
		case "left", "h":
			m.statsYaw -= cubeYawStep
			m.textBody = render.Stats(m.statsProfile, m.statsName, m.statsYaw)
		case "right", "l":
			m.statsYaw += cubeYawStep
			m.textBody = render.Stats(m.statsProfile, m.statsName, m.statsYaw)
		}
	}
	return m, nil
}

func (m *Model) viewStats() string {
	return m.textBody + "\n" + hint("←/→ rotate · esc back")
}
