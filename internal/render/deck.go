// Package render produces user-facing views of deck and run state.
package render

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
)

var (
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("12"))
	subtleStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	upgradeStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("11"))
	rareStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("13"))
	uncommonStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("14"))
)

// Deck renders the active deck grouped by card type. Cards are counted by
// (id, upgraded) so duplicates collapse into "Strike ×4" rows.
func Deck(cards []store.RunCard, c *codex.Codex) string {
	if len(cards) == 0 {
		return subtleStyle.Render("  (empty deck)") + "\n"
	}

	type bucket struct {
		display  string
		card     *codex.Card
		upgraded bool
		count    int
	}
	byType := map[string][]*bucket{}
	keyToBucket := map[string]*bucket{}

	for _, rc := range cards {
		card := c.Card(rc.CardID)
		if card == nil {
			// codex doesn't know this id (could be a refresh skew); render the id
			placeholder := rc.CardID
			key := placeholder + "|" + fmt.Sprintf("%t", rc.Upgraded)
			if b, ok := keyToBucket[key]; ok {
				b.count++
				continue
			}
			b := &bucket{display: placeholder, upgraded: rc.Upgraded, count: 1}
			keyToBucket[key] = b
			byType["Unknown"] = append(byType["Unknown"], b)
			continue
		}
		key := card.ID + "|" + fmt.Sprintf("%t", rc.Upgraded)
		if b, ok := keyToBucket[key]; ok {
			b.count++
			continue
		}
		b := &bucket{display: card.Name, card: card, upgraded: rc.Upgraded, count: 1}
		keyToBucket[key] = b
		t := card.Type
		if t == "" {
			t = "Other"
		}
		byType[t] = append(byType[t], b)
	}

	typeOrder := []string{"Attack", "Skill", "Power", "Status", "Curse", "Other", "Unknown"}

	var b strings.Builder
	total := len(cards)
	fmt.Fprintf(&b, "%s\n",
		headerStyle.Render(fmt.Sprintf("Deck (%d cards)", total)))

	for _, t := range typeOrder {
		group, ok := byType[t]
		if !ok {
			continue
		}
		sort.Slice(group, func(i, j int) bool {
			if group[i].display != group[j].display {
				return group[i].display < group[j].display
			}
			return !group[i].upgraded && group[j].upgraded
		})
		typeTotal := 0
		for _, item := range group {
			typeTotal += item.count
		}
		fmt.Fprintf(&b, "\n  %s  %s\n",
			headerStyle.Render(t),
			subtleStyle.Render(fmt.Sprintf("(%d)", typeTotal)),
		)
		for _, item := range group {
			fmt.Fprintf(&b, "    %s%s\n", renderName(item.display, item.upgraded, item.card), countSuffix(item.count))
		}
	}

	return b.String()
}

func renderName(name string, upgraded bool, card *codex.Card) string {
	display := name
	if upgraded {
		display = upgradeStyle.Render(name + "+")
	} else if card != nil {
		switch strings.ToLower(card.Rarity) {
		case "rare":
			display = rareStyle.Render(name)
		case "uncommon":
			display = uncommonStyle.Render(name)
		}
	}
	if card != nil {
		var bits []string
		if card.Cost != nil {
			bits = append(bits, fmt.Sprintf("%d", *card.Cost))
		} else {
			bits = append(bits, "?")
		}
		display = subtleStyle.Render("["+strings.Join(bits, " ")+"]") + " " + display
	}
	return display
}

func countSuffix(n int) string {
	if n <= 1 {
		return ""
	}
	return subtleStyle.Render(fmt.Sprintf("  ×%d", n))
}

// Relics renders the run's relic list, grouped by rarity.
func Relics(relics []store.RunRelic, c *codex.Codex) string {
	if len(relics) == 0 {
		return subtleStyle.Render("  (no relics)") + "\n"
	}
	type item struct {
		display string
		rarity  string
	}
	byRarity := map[string][]item{}
	for _, rr := range relics {
		r := c.Relic(rr.RelicID)
		name := rr.RelicID
		rarity := "Unknown"
		if r != nil {
			name = r.Name
			rarity = r.Rarity
		}
		byRarity[rarity] = append(byRarity[rarity], item{display: name, rarity: rarity})
	}
	order := []string{"Starter", "Common", "Uncommon", "Rare", "Boss", "Event", "Shop", "Ancient", "Special", "Unknown"}

	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", headerStyle.Render(fmt.Sprintf("Relics (%d)", len(relics))))
	for _, rar := range order {
		group, ok := byRarity[rar]
		if !ok {
			continue
		}
		sort.Slice(group, func(i, j int) bool { return group[i].display < group[j].display })
		fmt.Fprintf(&b, "\n  %s  %s\n",
			headerStyle.Render(rar),
			subtleStyle.Render(fmt.Sprintf("(%d)", len(group))),
		)
		for _, it := range group {
			fmt.Fprintf(&b, "    %s\n", it.display)
		}
	}
	return b.String()
}
