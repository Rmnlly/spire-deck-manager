// Package tui provides reusable bubbletea models for interactive prompts.
package tui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/sahilm/fuzzy"
)

// Item is one row in a Picker. Key is returned to the caller on selection;
// Label is shown and fuzzy-matched; Detail is an optional dimmed suffix.
type Item struct {
	Key    string
	Label  string
	Detail string
}

// Picker is an embeddable fuzzy-filter list. Drive it via Init/Update/View
// from a parent model; after Done() reports true, read Selected(). It does NOT
// quit the program itself, so a parent can transition screens on completion.
type Picker struct {
	title    string
	items    []Item
	labels   []string
	input    textinput.Model
	filtered []int
	cursor   int
	done     bool
	selected *Item
}

func NewPicker(title string, items []Item) Picker {
	ti := textinput.New()
	ti.Placeholder = "type to filter…"
	ti.Prompt = "» "
	ti.Focus()
	ti.CharLimit = 64
	ti.Width = 40

	p := Picker{
		title:  title,
		items:  items,
		labels: labelsOf(items),
		input:  ti,
	}
	p.refilter()
	return p
}

func labelsOf(items []Item) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.Label
	}
	return out
}

func (p Picker) Init() tea.Cmd { return textinput.Blink }

// Update advances the picker. On enter/esc it sets done; the parent should
// check Done() after delegating and transition away.
func (p Picker) Update(msg tea.Msg) (Picker, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		switch km.String() {
		case "ctrl+c", "esc":
			p.done = true
			p.selected = nil
			return p, nil
		case "enter":
			if len(p.filtered) > 0 && p.cursor >= 0 && p.cursor < len(p.filtered) {
				it := p.items[p.filtered[p.cursor]]
				p.selected = &it
			}
			p.done = true
			return p, nil
		case "up", "ctrl+p":
			if len(p.filtered) > 0 {
				p.cursor = (p.cursor - 1 + len(p.filtered)) % len(p.filtered)
			}
			return p, nil
		case "down", "ctrl+n":
			if len(p.filtered) > 0 {
				p.cursor = (p.cursor + 1) % len(p.filtered)
			}
			return p, nil
		}
	}

	prev := p.input.Value()
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	if p.input.Value() != prev {
		p.refilter()
	}
	return p, cmd
}

func (p Picker) Done() bool { return p.done }

// Selected returns the chosen item; ok is false if the user cancelled.
func (p Picker) Selected() (Item, bool) {
	if p.selected == nil {
		return Item{}, false
	}
	return *p.selected, true
}

func (p *Picker) refilter() {
	q := strings.TrimSpace(p.input.Value())
	p.filtered = p.filtered[:0]
	if q == "" {
		for i := range p.items {
			p.filtered = append(p.filtered, i)
		}
	} else {
		for _, mm := range fuzzy.Find(q, p.labels) {
			p.filtered = append(p.filtered, mm.Index)
		}
	}
	if p.cursor >= len(p.filtered) {
		p.cursor = 0
	}
}

var (
	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("13"))
	detailStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	hintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
)

const visibleRows = 10

func (p Picker) View() string {
	var b strings.Builder
	if p.title != "" {
		b.WriteString(titleStyle.Render(p.title))
		b.WriteString("\n")
	}
	b.WriteString(p.input.View())
	b.WriteString("\n\n")

	if len(p.filtered) == 0 {
		b.WriteString(detailStyle.Render("  no matches"))
		b.WriteString("\n")
	} else {
		start := windowStart(p.cursor, visibleRows, len(p.filtered))
		end := start + visibleRows
		if end > len(p.filtered) {
			end = len(p.filtered)
		}
		for i := start; i < end; i++ {
			it := p.items[p.filtered[i]]
			line := it.Label
			prefix := "  "
			if i == p.cursor {
				prefix = "▸ "
				line = selectedStyle.Render(line)
			}
			b.WriteString(prefix)
			b.WriteString(line)
			if it.Detail != "" {
				b.WriteString("  ")
				b.WriteString(detailStyle.Render(it.Detail))
			}
			b.WriteString("\n")
		}
		if len(p.filtered) > visibleRows {
			b.WriteString(detailStyle.Render(fmt.Sprintf("  …%d more", len(p.filtered)-visibleRows)))
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(hintStyle.Render("↑/↓ navigate · enter pick · esc cancel"))
	b.WriteString("\n")
	return b.String()
}

func windowStart(cursor, capacity, size int) int {
	if size <= capacity {
		return 0
	}
	if cursor < capacity/2 {
		return 0
	}
	if cursor > size-capacity/2 {
		return size - capacity
	}
	return cursor - capacity/2
}

// Pick runs a Picker as a standalone program and returns the selected element.
// ok is false if the user cancelled. Kept for the one-shot CLI subcommands.
func Pick[T any](
	title string,
	items []T,
	label func(T) string,
	detail func(T) string,
) (out T, ok bool, err error) {
	if len(items) == 0 {
		return out, false, errors.New("nothing to pick from")
	}

	rows := make([]Item, len(items))
	for i, it := range items {
		rows[i] = Item{Key: strconv.Itoa(i), Label: label(it), Detail: detail(it)}
	}

	adapter := &standalonePicker{p: NewPicker(title, rows)}
	final, err := tea.NewProgram(adapter).Run()
	if err != nil {
		return out, false, err
	}
	sel, ok := final.(*standalonePicker).p.Selected()
	if !ok {
		return out, false, nil
	}
	idx, _ := strconv.Atoi(sel.Key)
	return items[idx], true, nil
}

// standalonePicker adapts the embeddable Picker to a top-level tea.Model.
type standalonePicker struct{ p Picker }

func (s *standalonePicker) Init() tea.Cmd { return s.p.Init() }

func (s *standalonePicker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	s.p, cmd = s.p.Update(msg)
	if s.p.Done() {
		return s, tea.Quit
	}
	return s, cmd
}

func (s *standalonePicker) View() string { return s.p.View() }
