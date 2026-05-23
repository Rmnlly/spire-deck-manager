package commands

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"spire-deck-manager/internal/render"
	"spire-deck-manager/internal/store"
)

func NewRunCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Manage runs (start, resume, end, inspect)",
	}
	cmd.AddCommand(
		runNewCmd(),
		runListCmd(),
		runShowCmd(),
		runResumeCmd(),
		runEndCmd(),
	)
	return cmd
}

func runNewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new",
		Short: "Start a new run (pick character + Neow's blessing)",
		RunE:  runNew,
	}
}

func runNew(cmd *cobra.Command, _ []string) error {
	c, err := loadCodex()
	if err != nil {
		return err
	}
	if len(c.Characters) == 0 {
		return fmt.Errorf("no characters loaded — did you `spire codex refresh`?")
	}

	options := make([]huh.Option[string], 0, len(c.Characters))
	for _, ch := range c.Characters {
		label := fmt.Sprintf("%s — HP %d · %d energy", ch.Name, ch.StartingHP, ch.MaxEnergy)
		options = append(options, huh.NewOption(label, ch.ID))
	}

	var (
		characterID   string
		neowsBlessing string
		ascensionStr  string
		confirm       bool
	)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Character").
				Options(options...).
				Value(&characterID),
			huh.NewInput().
				Title("Neow's Blessing").
				Description("Free text for now (e.g. 'Max HP +8', 'Choose a rare card', or leave blank)").
				Value(&neowsBlessing),
			huh.NewInput().
				Title("Ascension").
				Description("0–20 (default 0)").
				Value(&ascensionStr).
				Validate(validateAscension),
			huh.NewConfirm().
				Title("Start this run?").
				Affirmative("Yes").
				Negative("Cancel").
				Value(&confirm),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}
	if !confirm {
		fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		return nil
	}

	ascension := 0
	if strings.TrimSpace(ascensionStr) != "" {
		ascension, _ = strconv.Atoi(strings.TrimSpace(ascensionStr))
	}

	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()

	id, err := s.CreateRun(store.Run{
		CharacterID:   characterID,
		NeowsBlessing: neowsBlessing,
		Ascension:     ascension,
	})
	if err != nil {
		return err
	}

	ch := c.Character(characterID)
	for _, cardID := range ch.StartingDeck {
		if _, err := s.AddCard(id, cardID, false, "starting", nil); err != nil {
			return fmt.Errorf("seed starting deck (%s): %w", cardID, err)
		}
	}
	for _, relicID := range ch.StartingRelics {
		if _, err := s.AddRelic(id, relicID, "starting", nil); err != nil {
			return fmt.Errorf("seed starting relic (%s): %w", relicID, err)
		}
	}

	fmt.Fprintf(cmd.OutOrStdout(),
		"started run #%d: %s · A%d · blessing: %s\n",
		id, ch.Name, ascension, blessingOrNone(neowsBlessing),
	)
	fmt.Fprintf(cmd.OutOrStdout(),
		"seeded %d starting cards, %d starting relics\n",
		len(ch.StartingDeck), len(ch.StartingRelics),
	)
	return nil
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
		return fmt.Errorf("must be between 0 and 20")
	}
	return nil
}

func runListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List all runs",
		RunE:  runList,
	}
}

func runList(cmd *cobra.Command, _ []string) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()

	c, err := loadCodex()
	if err != nil {
		return err
	}

	runs, err := s.ListRuns()
	if err != nil {
		return err
	}
	if len(runs) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "no runs yet — start one with `spire run new`")
		return nil
	}

	for _, r := range runs {
		marker := " "
		if r.IsActive {
			marker = "*"
		}
		ch := c.Character(r.CharacterID)
		name := r.CharacterID
		if ch != nil {
			name = ch.Name
		}
		outcome := "in progress"
		if r.Outcome.Valid {
			outcome = r.Outcome.String
		}
		fmt.Fprintf(cmd.OutOrStdout(),
			"%s #%d  %s · A%d · %s · %s\n",
			marker, r.ID, name, r.Ascension,
			r.StartedAt.Local().Format(time.RFC3339), outcome,
		)
	}
	return nil
}

func runShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show [id]",
		Short: "Show full state of a run (deck, relics, encounters)",
		Args:  cobra.MaximumNArgs(1),
		RunE:  runShow,
	}
}

func runShow(cmd *cobra.Command, args []string) error {
	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()

	c, err := loadCodex()
	if err != nil {
		return err
	}

	var r *store.Run
	if len(args) == 1 {
		id, err := strconv.ParseInt(args[0], 10, 64)
		if err != nil {
			return fmt.Errorf("invalid run id: %s", args[0])
		}
		r, err = s.GetRun(id)
		if err != nil {
			return err
		}
		if r == nil {
			return fmt.Errorf("no run #%d", id)
		}
	} else {
		r, err = requireActiveRun(s)
		if err != nil {
			return err
		}
	}

	ch := c.Character(r.CharacterID)
	name := r.CharacterID
	if ch != nil {
		name = ch.Name
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Run #%d  %s · A%d\n", r.ID, name, r.Ascension)
	fmt.Fprintf(cmd.OutOrStdout(), "  started:  %s\n", r.StartedAt.Local().Format(time.RFC3339))
	if r.EndedAt.Valid {
		fmt.Fprintf(cmd.OutOrStdout(), "  ended:    %s\n", r.EndedAt.Time.Local().Format(time.RFC3339))
	}
	fmt.Fprintf(cmd.OutOrStdout(), "  blessing: %s\n", blessingOrNone(r.NeowsBlessing))
	fmt.Fprintf(cmd.OutOrStdout(), "  floor:    %d\n", r.CurrentFloor)
	if r.Outcome.Valid {
		fmt.Fprintf(cmd.OutOrStdout(), "  outcome:  %s\n", r.Outcome.String)
	}
	if r.IsActive {
		fmt.Fprintln(cmd.OutOrStdout(), "  (active)")
	}

	deck, err := s.DeckCards(r.ID)
	if err != nil {
		return err
	}
	relics, err := s.RunRelics(r.ID)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout())
	fmt.Fprint(cmd.OutOrStdout(), render.Deck(deck, c))
	fmt.Fprintln(cmd.OutOrStdout())
	fmt.Fprint(cmd.OutOrStdout(), render.Relics(relics, c))
	return nil
}

func runResumeCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "resume [id]",
		Short: "Make a run the active one so subsequent commands target it",
		Args:  cobra.ExactArgs(1),
		RunE:  runResume,
	}
}

func runResume(cmd *cobra.Command, args []string) error {
	id, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid run id: %s", args[0])
	}
	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.SetActive(id); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "run #%d is now active\n", id)
	return nil
}

func runEndCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "end",
		Short: "End the active run, recording the outcome",
		RunE:  runEnd,
	}
	cmd.Flags().Bool("won", false, "ended in victory")
	cmd.Flags().Bool("lost", false, "ended in defeat")
	cmd.Flags().Bool("abandoned", false, "abandoned")
	return cmd
}

func runEnd(cmd *cobra.Command, _ []string) error {
	won, _ := cmd.Flags().GetBool("won")
	lost, _ := cmd.Flags().GetBool("lost")
	abandoned, _ := cmd.Flags().GetBool("abandoned")
	picked := 0
	outcome := ""
	if won {
		picked++
		outcome = "won"
	}
	if lost {
		picked++
		outcome = "lost"
	}
	if abandoned {
		picked++
		outcome = "abandoned"
	}
	if picked != 1 {
		return fmt.Errorf("specify exactly one of --won, --lost, --abandoned")
	}

	s, err := openStore()
	if err != nil {
		return err
	}
	defer s.Close()
	r, err := requireActiveRun(s)
	if err != nil {
		return err
	}
	if err := s.EndRun(r.ID, outcome); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "run #%d ended: %s\n", r.ID, outcome)
	return nil
}

func blessingOrNone(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(none)"
	}
	return s
}
