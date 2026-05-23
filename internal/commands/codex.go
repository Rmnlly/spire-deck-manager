package commands

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"spire-deck-manager/internal/codex"
)

// codexFiles is the allow-list of top-level JSON files we copy from spire-codex.
// Localized subdirectories (eng/, deu/, …) are deliberately skipped.
var codexFiles = []string{
	"acts.json",
	"ascensions.json",
	"cards.json",
	"characters.json",
	"encounters.json",
	"events.json",
	"keywords.json",
	"mechanics_constants.json",
	"monsters.json",
	"orbs.json",
	"potions.json",
	"powers.json",
	"relics.json",
}

func NewCodexCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "codex",
		Short: "Manage the local copy of spire-codex game data",
	}
	cmd.AddCommand(codexRefreshCmd(), codexLsCmd(), codexCheckCmd())
	return cmd
}

func codexRefreshCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "refresh",
		Short: "Copy spire-codex JSON files into the local data/ directory",
		RunE:  runCodexRefresh,
	}
	cmd.Flags().String("from", "../spire-codex/data", "path to the spire-codex data/ directory")
	cmd.Flags().String("to", "data", "destination directory inside this project")
	return cmd
}

func runCodexRefresh(cmd *cobra.Command, _ []string) error {
	from, _ := cmd.Flags().GetString("from")
	to, _ := cmd.Flags().GetString("to")

	srcInfo, err := os.Stat(from)
	if err != nil {
		return fmt.Errorf("source not readable: %w", err)
	}
	if !srcInfo.IsDir() {
		return fmt.Errorf("source is not a directory: %s", from)
	}

	if err := os.MkdirAll(to, 0o755); err != nil {
		return fmt.Errorf("create dest: %w", err)
	}

	var copied, skipped []string
	for _, name := range codexFiles {
		src := filepath.Join(from, name)
		dst := filepath.Join(to, name)
		if _, err := os.Stat(src); err != nil {
			if os.IsNotExist(err) {
				skipped = append(skipped, name)
				continue
			}
			return fmt.Errorf("stat %s: %w", src, err)
		}
		if err := copyFile(src, dst); err != nil {
			return fmt.Errorf("copy %s: %w", name, err)
		}
		copied = append(copied, name)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "copied %d files from %s\n", len(copied), from)
	for _, n := range copied {
		fmt.Fprintf(cmd.OutOrStdout(), "  ✓ %s\n", n)
	}
	if len(skipped) > 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "skipped %d (not found in source):\n", len(skipped))
		for _, n := range skipped {
			fmt.Fprintf(cmd.OutOrStdout(), "  · %s\n", n)
		}
	}

	nImg, err := copyCharacterImages(from, to)
	if err != nil {
		fmt.Fprintf(cmd.OutOrStdout(), "character images: %v (skipped)\n", err)
	} else {
		fmt.Fprintf(cmd.OutOrStdout(), "copied %d character images\n", nImg)
	}
	return nil
}

// copyCharacterImages copies the portrait PNGs referenced by characters.json
// from spire-codex's backend static dir into <to>/images/. Image source is
// derived as <from>/../backend/static/images.
func copyCharacterImages(from, to string) (int, error) {
	b, err := os.ReadFile(filepath.Join(to, "characters.json"))
	if err != nil {
		return 0, fmt.Errorf("read characters.json: %w", err)
	}
	var chars []struct {
		ImageURL string `json:"image_url"`
	}
	if err := json.Unmarshal(b, &chars); err != nil {
		return 0, fmt.Errorf("parse characters.json: %w", err)
	}

	imgSrcRoot := filepath.Join(from, "..", "backend", "static", "images")
	count := 0
	for _, ch := range chars {
		rel := strings.TrimPrefix(ch.ImageURL, "/static/images/")
		if rel == "" || rel == ch.ImageURL {
			continue
		}
		src := filepath.Join(imgSrcRoot, rel)
		if _, err := os.Stat(src); err != nil {
			continue
		}
		dst := filepath.Join(to, "images", rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return count, err
		}
		if err := copyFile(src, dst); err != nil {
			return count, err
		}
		count++
	}
	return count, nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}

func codexCheckCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "check",
		Short: "Parse the local codex data and print entity counts",
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, _ := cmd.Flags().GetString("dir")
			c, err := codex.Load(dir)
			if err != nil {
				return err
			}
			rows := []struct {
				name  string
				count int
			}{
				{"cards", len(c.Cards)},
				{"characters", len(c.Characters)},
				{"relics", len(c.Relics)},
				{"monsters", len(c.Monsters)},
				{"encounters", len(c.Encounters)},
				{"events", len(c.Events)},
				{"acts", len(c.Acts)},
				{"potions", len(c.Potions)},
				{"powers", len(c.Powers)},
				{"keywords", len(c.Keywords)},
				{"blessings", len(c.Blessings)},
			}
			for _, r := range rows {
				fmt.Fprintf(cmd.OutOrStdout(), "  %-12s %d\n", r.name, r.count)
			}
			return nil
		},
	}
	cmd.Flags().String("dir", "data", "directory containing codex JSON files")
	return cmd
}

func codexLsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "ls",
		Short: "List the codex files present in the local data/ directory",
		RunE: func(cmd *cobra.Command, _ []string) error {
			entries, err := os.ReadDir("data")
			if err != nil {
				return err
			}
			var names []string
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".json") {
					names = append(names, e.Name())
				}
			}
			sort.Strings(names)
			for _, n := range names {
				info, _ := os.Stat(filepath.Join("data", n))
				fmt.Fprintf(cmd.OutOrStdout(), "  %s  %d bytes\n", n, info.Size())
			}
			return nil
		},
	}
}
