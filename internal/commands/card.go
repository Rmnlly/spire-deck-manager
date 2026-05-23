package commands

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
	"spire-deck-manager/internal/tui"
)

func NewCardCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "card",
		Short: "Add, remove, or upgrade cards in the active run's deck",
	}
	cmd.AddCommand(cardAddCmd(), cardRemoveCmd(), cardUpgradeCmd())
	return cmd
}

func cardAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Fuzzy-search a card and add it to the active run",
		RunE:  cardAdd,
	}
	cmd.Flags().Bool("any-character", false, "search all character pools (default: active character + colorless)")
	cmd.Flags().String("source", "reward", "where the card came from (reward, shop, event, transform, starting)")
	cmd.Flags().Bool("upgraded", false, "card is already upgraded when added")
	return cmd
}

func cardAdd(cmd *cobra.Command, _ []string) error {
	anyChar, _ := cmd.Flags().GetBool("any-character")
	source, _ := cmd.Flags().GetString("source")
	upgraded, _ := cmd.Flags().GetBool("upgraded")

	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()

	run, err := requireActiveRun(s)
	if err != nil {
		return err
	}

	c, err := loadCodex()
	if err != nil {
		return err
	}

	var candidates []*codex.Card
	if anyChar {
		candidates = make([]*codex.Card, len(c.Cards))
		for i := range c.Cards {
			candidates[i] = &c.Cards[i]
		}
	} else {
		ch := c.Character(run.CharacterID)
		if ch == nil {
			return fmt.Errorf("active run's character %q not in codex", run.CharacterID)
		}
		candidates = c.CardsForCharacter(ch.ID)
	}
	if len(candidates) == 0 {
		return fmt.Errorf("no candidate cards (try --any-character)")
	}

	scope := "character"
	if anyChar {
		scope = "all characters"
	}
	pick, ok, err := tui.Pick(
		fmt.Sprintf("Add card (scope: %s)", scope),
		candidates,
		func(card *codex.Card) string { return card.Name },
		cardDetail,
	)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		return nil
	}

	if _, err := s.AddCard(run.ID, pick.ID, upgraded, source, nil); err != nil {
		return err
	}
	upgMark := ""
	if upgraded {
		upgMark = "+"
	}
	fmt.Fprintf(cmd.OutOrStdout(), "added %s%s to run #%d (%s)\n", pick.Name, upgMark, run.ID, source)
	return nil
}

func cardRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove",
		Short: "Fuzzy-search a card in your current deck and remove it",
		RunE:  cardRemove,
	}
}

func cardRemove(cmd *cobra.Command, _ []string) error {
	rc, card, ok, err := pickFromDeck("Remove card", false)
	if err != nil || !ok {
		if !ok && err == nil {
			fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		}
		return err
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.RemoveCard(rc.ID); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "removed %s\n", cardDisplay(card, rc.Upgraded))
	return nil
}

func cardUpgradeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "upgrade",
		Short: "Mark a card in the active deck as upgraded",
		RunE:  cardUpgrade,
	}
}

func cardUpgrade(cmd *cobra.Command, _ []string) error {
	rc, card, ok, err := pickFromDeck("Upgrade card", true)
	if err != nil || !ok {
		if !ok && err == nil {
			fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		}
		return err
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.UpgradeCard(rc.ID); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "upgraded %s\n", cardDisplay(card, true))
	return nil
}

// pickFromDeck loads the active deck and runs the fuzzy picker over it.
// If unupgradedOnly is true, already-upgraded cards are filtered out.
//
// Returns (runCard, codexCard, ok, err) — codexCard may be nil if the card id
// isn't in the codex (unusual but possible if data was refreshed).
func pickFromDeck(title string, unupgradedOnly bool) (store.RunCard, *codex.Card, bool, error) {
	var zero store.RunCard

	s, err := openStore()
	if err != nil {
		return zero, nil, false, err
	}
	defer s.Close()

	run, err := requireActiveRun(s)
	if err != nil {
		return zero, nil, false, err
	}

	deck, err := s.DeckCards(run.ID)
	if err != nil {
		return zero, nil, false, err
	}
	if unupgradedOnly {
		filtered := deck[:0]
		for _, rc := range deck {
			if !rc.Upgraded {
				filtered = append(filtered, rc)
			}
		}
		deck = filtered
	}
	if len(deck) == 0 {
		return zero, nil, false, fmt.Errorf("no eligible cards in deck")
	}

	c, err := loadCodex()
	if err != nil {
		return zero, nil, false, err
	}

	pick, ok, err := tui.Pick(
		title,
		deck,
		func(rc store.RunCard) string {
			card := c.Card(rc.CardID)
			if card == nil {
				return rc.CardID
			}
			return cardDisplay(card, rc.Upgraded)
		},
		func(rc store.RunCard) string {
			card := c.Card(rc.CardID)
			if card == nil {
				return ""
			}
			return cardDetail(card)
		},
	)
	if err != nil {
		return zero, nil, false, err
	}
	if !ok {
		return zero, nil, false, nil
	}
	return pick, c.Card(pick.CardID), true, nil
}

func cardDisplay(card *codex.Card, upgraded bool) string {
	if upgraded {
		return card.Name + "+"
	}
	return card.Name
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
