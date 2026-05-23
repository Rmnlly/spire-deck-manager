package commands

import (
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
	"spire-deck-manager/internal/tui"
)

func NewEncounterCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "encounter",
		Aliases: []string{"enc"},
		Short:   "Log and list encounters (monsters, elites, bosses, events)",
	}
	cmd.AddCommand(encounterLogCmd(), encounterListCmd())
	return cmd
}

// loggable is the unified picker row for an encounter / monster / event.
type loggable struct {
	kind   string // monster | elite | boss | weak | event
	id     string // canonical id (encounter id, event id, or monster id)
	name   string // display name
	detail string // dimmed extra context
	act    string // for tagging act_id on the log row
}

func encounterLogCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Log a new encounter against a monster, elite, boss, or event",
		RunE:  encounterLog,
	}
	cmd.Flags().Int("floor", 0, "floor number (0 = use the active run's current floor)")
	return cmd
}

func encounterLog(cmd *cobra.Command, _ []string) error {
	floorFlag, _ := cmd.Flags().GetInt("floor")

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

	items := buildLoggables(c)
	pick, ok, err := tui.Pick(
		"Log encounter",
		items,
		func(l loggable) string { return l.name },
		func(l loggable) string { return l.detail },
	)
	if err != nil {
		return err
	}
	if !ok {
		fmt.Fprintln(cmd.OutOrStdout(), "cancelled.")
		return nil
	}

	var (
		outcome    string
		hpBeforeIn string
		hpAfterIn  string
		notes      string
	)

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Outcome").
				Options(
					huh.NewOption("Won", "won"),
					huh.NewOption("Lost", "lost"),
					huh.NewOption("Fled", "fled"),
					huh.NewOption("Completed (event)", "completed"),
				).
				Value(&outcome),
			huh.NewInput().
				Title("HP before").
				Description("optional").
				Validate(optionalInt).
				Value(&hpBeforeIn),
			huh.NewInput().
				Title("HP after").
				Description("optional").
				Validate(optionalInt).
				Value(&hpAfterIn),
			huh.NewInput().
				Title("Notes").
				Description("optional").
				Value(&notes),
		),
	)
	if err := form.Run(); err != nil {
		return err
	}

	in := store.LogEncounterInput{
		ActID:   pick.act,
		Kind:    pick.kind,
		RefID:   pick.id,
		Outcome: outcome,
		Notes:   notes,
	}
	if floorFlag != 0 {
		in.Floor = &floorFlag
	} else if run.CurrentFloor > 0 {
		f := run.CurrentFloor
		in.Floor = &f
	}
	if n, ok := parseOptionalInt(hpBeforeIn); ok {
		in.HPBefore = &n
	}
	if n, ok := parseOptionalInt(hpAfterIn); ok {
		in.HPAfter = &n
	}

	if _, err := s.LogEncounter(run.ID, in); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "logged: %s (%s) — %s\n", pick.name, pick.kind, outcome)
	return nil
}

func encounterListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List encounters from the active run in chronological order",
		RunE:  encounterList,
	}
}

func encounterList(cmd *cobra.Command, _ []string) error {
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
	log, err := s.ListEncounters(run.ID)
	if err != nil {
		return err
	}
	if len(log) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "no encounters logged yet")
		return nil
	}
	for _, e := range log {
		name := resolveEncounterName(c, e)
		floor := "?"
		if e.Floor.Valid {
			floor = strconv.FormatInt(e.Floor.Int64, 10)
		}
		hp := ""
		if e.HPBefore.Valid && e.HPAfter.Valid {
			hp = fmt.Sprintf(" hp %d→%d", e.HPBefore.Int64, e.HPAfter.Int64)
		}
		fmt.Fprintf(cmd.OutOrStdout(),
			"  f%s · %s · %s · %s%s · %s\n",
			floor,
			optionalStr(e.Kind),
			name,
			optionalStr(e.Outcome),
			hp,
			e.OccurredAt.Local().Format(time.RFC3339),
		)
		if e.Notes.Valid && e.Notes.String != "" {
			fmt.Fprintf(cmd.OutOrStdout(), "      %s\n", e.Notes.String)
		}
	}
	return nil
}

// buildLoggables combines encounters and events into a single search pool.
// Each codex.Encounter contributes one entry; each codex.Event contributes
// one entry. We don't surface individual monsters because the encounter row
// already names them via Name.
func buildLoggables(c *codex.Codex) []loggable {
	out := make([]loggable, 0, len(c.Encounters)+len(c.Events))
	for i := range c.Encounters {
		enc := &c.Encounters[i]
		kind := kindFromEncounter(enc)
		out = append(out, loggable{
			kind:   kind,
			id:     enc.ID,
			name:   enc.Name,
			detail: strings.TrimSpace(strings.Join(filterEmpty([]string{kind, enc.Act, monsterRoster(enc)}), " · ")),
			act:    enc.Act,
		})
	}
	for i := range c.Events {
		ev := &c.Events[i]
		out = append(out, loggable{
			kind:   "event",
			id:     ev.ID,
			name:   ev.Name,
			detail: strings.TrimSpace(strings.Join(filterEmpty([]string{"event", ev.Act}), " · ")),
			act:    ev.Act,
		})
	}
	return out
}

func kindFromEncounter(enc *codex.Encounter) string {
	switch strings.ToLower(enc.RoomType) {
	case "elite":
		return "elite"
	case "boss":
		return "boss"
	case "monster":
		if enc.IsWeak {
			return "weak"
		}
		return "monster"
	}
	return strings.ToLower(enc.RoomType)
}

func monsterRoster(enc *codex.Encounter) string {
	if len(enc.Monsters) == 0 {
		return ""
	}
	names := make([]string, 0, len(enc.Monsters))
	for _, m := range enc.Monsters {
		names = append(names, m.Name)
	}
	return strings.Join(names, ", ")
}

func filterEmpty(parts []string) []string {
	out := parts[:0]
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			out = append(out, p)
		}
	}
	return out
}

func resolveEncounterName(c *codex.Codex, e store.RunEncounter) string {
	if !e.RefID.Valid {
		return "(unknown)"
	}
	id := e.RefID.String
	if enc := c.Encounter(id); enc != nil {
		return enc.Name
	}
	if ev := c.Event(id); ev != nil {
		return ev.Name
	}
	if mon := c.Monster(id); mon != nil {
		return mon.Name
	}
	return id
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

func optionalStr(ns sql.NullString) string {
	if !ns.Valid || ns.String == "" {
		return "?"
	}
	return ns.String
}
