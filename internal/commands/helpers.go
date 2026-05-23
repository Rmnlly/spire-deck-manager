package commands

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
)

const (
	defaultDBPath  = "runs.db"
	defaultDataDir = "data"
)

func notImplemented(cmd *cobra.Command, _ []string) error {
	return fmt.Errorf("%s: not yet implemented", cmd.CommandPath())
}

func openStore() (*store.Store, error) {
	return store.Open(defaultDBPath)
}

func loadCodex() (*codex.Codex, error) {
	return codex.Load(defaultDataDir)
}

// requireActiveRun returns the currently-active run or an actionable error
// telling the user to start one.
func requireActiveRun(s *store.Store) (*store.Run, error) {
	r, err := s.ActiveRun()
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, errors.New("no active run — start one with `spire run new`")
	}
	return r, nil
}
