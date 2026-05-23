package codex

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Load reads every codex JSON file under dir and returns an indexed Codex.
func Load(dir string) (*Codex, error) {
	c := &Codex{}

	loaders := []struct {
		file string
		into any
	}{
		{"cards.json", &c.Cards},
		{"characters.json", &c.Characters},
		{"relics.json", &c.Relics},
		{"monsters.json", &c.Monsters},
		{"encounters.json", &c.Encounters},
		{"events.json", &c.Events},
		{"acts.json", &c.Acts},
		{"potions.json", &c.Potions},
		{"powers.json", &c.Powers},
		{"keywords.json", &c.Keywords},
	}

	for _, l := range loaders {
		path := filepath.Join(dir, l.file)
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", l.file, err)
		}
		if err := json.Unmarshal(b, l.into); err != nil {
			return nil, fmt.Errorf("parse %s: %w", l.file, err)
		}
	}

	c.Blessings = loadBlessings(dir)
	c.buildIndexes()
	return c, nil
}
