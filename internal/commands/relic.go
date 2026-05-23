package commands

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
	"spire-deck-manager/internal/tui"
)

func NewRelicCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "relic",
		Short: "Add or remove relics in the active run",
	}
	cmd.AddCommand(relicAddCmd(), relicRemoveCmd())
	return cmd
}

func relicAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Fuzzy-search a relic and add it to the active run",
		RunE:  relicAdd,
	}
	cmd.Flags().Bool("any-character", false, "search all relic pools (default: shared + active character's pool)")
	cmd.Flags().String("source", "elite", "where the relic came from (boss, elite, shop, event, starting)")
	return cmd
}

func relicAdd(cmd *cobra.Command, _ []string) error {
	anyChar, _ := cmd.Flags().GetBool("any-character")
	source, _ := cmd.Flags().GetString("source")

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

	var candidates []*codex.Relic
	if anyChar {
		candidates = make([]*codex.Relic, len(c.Relics))
		for i := range c.Relics {
			candidates[i] = &c.Relics[i]
		}
	} else {
		candidates = c.RelicsForCharacter(run.CharacterID)
	}
	if len(candidates) == 0 {
		return fmt.Errorf("no candidate relics (try --any-character)")
	}

	pick, ok, err := tui.Pick(
		"Add relic",
		candidates,
		func(r *codex.Relic) string { return r.Name },
		relicDetail,
	)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		return nil
	}

	if _, err := s.AddRelic(run.ID, pick.ID, source, nil); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "added %s to run #%d (%s)\n", pick.Name, run.ID, source)
	return nil
}

func relicRemoveCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "remove",
		Short: "Remove a relic from the active run",
		RunE:  relicRemove,
	}
}

func relicRemove(cmd *cobra.Command, _ []string) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()
	run, err := requireActiveRun(s)
	if err != nil {
		return err
	}
	relics, err := s.RunRelics(run.ID)
	if err != nil {
		return err
	}
	if len(relics) == 0 {
		return fmt.Errorf("no relics to remove")
	}
	c, err := loadCodex()
	if err != nil {
		return err
	}

	pick, ok, err := tui.Pick(
		"Remove relic",
		relics,
		func(rr store.RunRelic) string {
			r := c.Relic(rr.RelicID)
			if r == nil {
				return rr.RelicID
			}
			return r.Name
		},
		func(rr store.RunRelic) string {
			r := c.Relic(rr.RelicID)
			if r == nil {
				return ""
			}
			return relicDetail(r)
		},
	)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		return nil
	}
	if err := s.RemoveRelic(pick.ID); err != nil {
		return err
	}
	r := c.Relic(pick.RelicID)
	name := pick.RelicID
	if r != nil {
		name = r.Name
	}
	fmt.Fprintf(cmd.OutOrStdout(), "removed %s\n", name)
	return nil
}

func relicDetail(r *codex.Relic) string {
	parts := []string{strings.ToLower(r.Rarity)}
	if r.Pool != "" && strings.ToLower(r.Pool) != "shared" {
		parts = append(parts, strings.ToLower(r.Pool)+"-only")
	}
	return strings.Join(parts, " · ")
}
