package codex

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Blessing is a Neow's Blessing option. This list is NOT part of spire-codex —
// it's a project-maintained file (data/neows_blessings.json) the user can edit,
// because the imported data only contains a Neow relic pool, not the blessing
// menu.
type Blessing struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// loadBlessings reads the optional neows_blessings.json. A missing file is not
// an error — the caller falls back to free-text blessing entry.
func loadBlessings(dir string) []Blessing {
	b, err := os.ReadFile(filepath.Join(dir, "neows_blessings.json"))
	if err != nil {
		return nil
	}
	var out []Blessing
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return out
}
