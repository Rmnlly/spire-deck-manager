package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"spire-deck-manager/internal/app"
	"spire-deck-manager/internal/commands"
)

func main() {
	root := &cobra.Command{
		Use:   "spire",
		Short: "Slay the Spire 2 run tracker and deck analyzer",
		Long: "spire tracks your Slay the Spire 2 runs: characters, decks, relics, " +
			"and encounters, and analyzes your deck's offensive/defensive profile.\n\n" +
			"Run with no arguments to launch the interactive dashboard.",
		SilenceUsage: true,
		Args:         cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return app.Run()
		},
	}

	root.AddCommand(
		commands.NewRunCmd(),
		commands.NewCardCmd(),
		commands.NewRelicCmd(),
		commands.NewEncounterCmd(),
		commands.NewDeckCmd(),
		commands.NewCodexCmd(),
	)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
