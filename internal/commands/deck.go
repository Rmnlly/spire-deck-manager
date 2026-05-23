package commands

import (
	"fmt"

	"github.com/spf13/cobra"

	"spire-deck-manager/internal/analyze"
	"spire-deck-manager/internal/render"
)

func NewDeckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deck",
		Short: "Inspect and analyze the active deck",
	}
	cmd.AddCommand(deckShowCmd(), deckStatsCmd())
	return cmd
}

func deckShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Render the active deck grouped by card type",
		RunE:  deckShow,
	}
}

func deckShow(cmd *cobra.Command, _ []string) error {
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
	deck, err := s.DeckCards(run.ID)
	if err != nil {
		return err
	}
	fmt.Fprint(cmd.OutOrStdout(), render.Deck(deck, c))
	return nil
}

func deckStatsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "stats",
		Short: "Show attack/block scores for the active deck (acceleration follows in v2)",
		RunE:  deckStats,
	}
}

func deckStats(cmd *cobra.Command, _ []string) error {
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
	deck, err := s.DeckCards(run.ID)
	if err != nil {
		return err
	}

	name := run.CharacterID
	if ch := c.Character(run.CharacterID); ch != nil {
		name = ch.Name
	}
	profile := analyze.Analyze(deck, c)
	fmt.Fprint(cmd.OutOrStdout(), render.Stats(profile, name, render.DefaultCubeYaw))
	return nil
}
