# spire-deck-manager

A command-line tracker and deck analyzer for **Slay the Spire 2** runs. Start a
run (character + Neow's blessing), add cards/relics with fuzzy search, log
encounters per act, and inspect your deck's attack/block profile — from an
interactive terminal dashboard or one-shot subcommands.

Game data (cards, relics, monsters, events, characters, …) comes from a local
clone of the **spire-codex** repo (expected at `../spire-codex`); this app reads
its own copy of that data and never calls spire-codex's APIs.

---

## Requirements

- **Go 1.26+** (`brew install go`)
- A **truecolor-capable terminal** for the character portraits (iTerm2, modern
  Terminal.app, most others). Without it the art colors will look wrong.
- A local checkout of **spire-codex** as a sibling directory
  (`../spire-codex`), only needed when refreshing data.

## Build & run

```sh
go build -o spire ./cmd/spire
./spire                 # launches the interactive dashboard
```

**Run from the project root.** Data and the database are resolved by relative
path (`data/`, `runs.db`), so the working directory must be the repo root. To
run from anywhere you'd need to change those paths (see *Known constraints*).

Optionally install onto your PATH (still cwd-sensitive for data):

```sh
go install ./cmd/spire
```

---

## Usage

### Interactive dashboard (default)

Run `./spire` with no arguments. Keys:

| Key | Action          | Key | Action            |
|-----|-----------------|-----|-------------------|
| `a` | add card        | `r` | add relic         |
| `x` | remove card     | `X` | remove relic      |
| `u` | upgrade card    | `l` | log encounter     |
| `d` | view deck       | `s` | view deck stats   |
| `f` | advance floor   | `n` | new run           |
| `q` | quit            |     |                   |

Pickers are fuzzy-filtered (just type). `esc` cancels a picker/form.

### One-shot subcommands (scripting)

```
spire run     new | list | show [id] | resume <id> | end --won|--lost|--abandoned
spire card    add [--any-character] [--source X] | remove | upgrade
spire relic   add [--any-character] [--source X] | remove
spire encounter log [--floor N] | list
spire deck    show | stats
spire codex   refresh [--from PATH] | check | ls
```

---

## Maintaining game data

All game data lives in `data/*.json`, copied from spire-codex. To re-sync after
spire-codex updates:

```sh
./spire codex refresh              # from ../spire-codex/data by default
./spire codex refresh --from /path/to/spire-codex/data
./spire codex check                # prints parsed entity counts
./spire codex ls                   # lists local data files
```

`codex refresh` copies a fixed allow-list of JSON files (see `codexFiles` in
`internal/commands/codex.go`) plus the character portraits (see below). Localized
subdirectories (`eng/`, `deu/`, …) are intentionally skipped.

### Data quirks worth knowing

These are handled in `internal/codex`, but matter if you extend the data layer:

- **ID casing differs between files.** `characters.json` `starting_deck` uses
  CamelCase (`StrikeDefect`); `cards.json` uses UPPER_SNAKE (`STRIKE_DEFECT`).
  `normalizeID` (in `internal/codex/index.go`) reconciles both — always look
  cards up via `codex.Card(id)`, never the raw map.
- **Card color ≠ character theme color.** A card's `color` is the lowercase
  character *name* (`regent`, `defect`, `colorless`), while a character's
  `color` is a theme (`orange`, `blue`). `CardsForCharacter` filters by
  character **ID**, not theme color. (Getting this wrong showed only colorless
  cards.)
- **Monster `damage_values`/`block_values`** use two shapes interchangeably
  (`{normal,ascension}` objects and bare ints), so they're typed `map[string]any`.
- **Upgrade deltas** in `cards.json` are strings like `"+3"` (damage/block) or
  absolute numbers (cost). See `internal/analyze/deck.go`.

---

## Editing Neow's Blessings

spire-codex does **not** ship the Neow's Blessing menu — its `NEOW` event only
carries a relic pool. So the blessing list is **project-owned and editable**:

```
data/neows_blessings.json
```

Format (a JSON array):

```json
[
  { "id": "MAX_HP", "name": "Max HP +8", "description": "Increase your Max HP." }
]
```

- Edit this file to match the real Slay the Spire 2 blessings — it's reloaded on
  every run, no rebuild needed. The shipped list is a best-guess starter set.
- The new-run form renders it as a **filterable select** (type to filter). If the
  file is missing or empty, the form falls back to a free-text blessing input.
- Loaded by `internal/codex/blessings.go` (a missing file is not an error).

---

## Character ASCII portraits

The dashboard renders each character as colored ASCII art. How it works:

1. **Source images** are spire-codex's character-select PNGs at
   `spire-codex/backend/static/images/characters/char_select_<id>.png`.
2. `spire codex refresh` copies the ones referenced by each character's
   `image_url` into `data/images/characters/`.
3. `internal/art` decodes the PNG (Go stdlib) and converts it to **truecolor
   half-block ANSI** — each terminal cell encodes two vertical pixels (`▀` with
   the top pixel as foreground, bottom as background) for double vertical
   resolution. Transparent pixels (alpha below `alphaThreshold`) fall through to
   the terminal background.
4. The dashboard renders the art beside the run panel and caches it per
   character (`Model.artCache`). Render width is `artWidth` in
   `internal/app/dashboard.go`.

To change a portrait: replace the PNG in `data/images/characters/` (or point the
character's `image_url` at a different file and re-refresh). Any PNG works; it's
resized to fit.

Requires a truecolor terminal. If colors look wrong, that's the cause — a
256-color fallback would go in `internal/art/art.go`.

---

## The run database

- `runs.db` — SQLite (pure-Go `modernc.org/sqlite`), created automatically in the
  working directory, gitignored.
- Schema: `internal/store/schema.sql` (embedded, idempotent `CREATE … IF NOT
  EXISTS`; there is no migration framework yet — for column changes either add an
  `ALTER TABLE` or recreate the DB).
- **One active run at a time**, enforced by a partial unique index on
  `runs.is_active`.
- Cards are **soft-deleted** (`run_cards.removed_at`) so transform/removal
  history is preserved.

---

## Act progression

Run order is fixed: **Overgrowth (1) → Hive (2) → Glory (3) → Underdocks (4)**
(see `internal/codex/acts.go`). The encounter-log picker only shows the current
act's encounters and events. Logging a **boss** with outcome **won** advances the
run to the next act. Floor increments on each logged encounter and via the `f`
key.

If spire-codex changes act names/numbering, update `EncounterActLabel` and
`ActNames` in `internal/codex/acts.go`.

---

## Deck analysis

`deck stats` (and the dashboard) compute a deck profile in `internal/analyze`:

- **Attack** = Σ `damage × hits` (upgrade deltas applied)
- **Block** = Σ `block`
- Per-energy efficiency and card-type composition
- **Scaling signals** (strength/dexterity/focus generation, card draw, energy) are
  collected and shown as a preview. These are the inputs for a planned **v2
  "acceleration" dimension** — the third axis (deck ramp/scaling) that isn't yet
  turned into a score.

---

## Project layout

```
cmd/spire/            entry point; cobra root, bare `spire` launches the TUI
internal/
  app/                bubbletea dashboard TUI (screens, flows, art layout)
  codex/              loads + indexes game JSON; act + blessing helpers
  store/              SQLite: runs, cards, relics, encounters, progress
  analyze/            attack/block deck profile
  render/             deck/relic/stats/name views (lipgloss)
  tui/                embeddable fuzzy picker (also wraps a standalone Pick[T])
  art/                PNG → truecolor half-block ANSI
  commands/           cobra subcommands (share the same internals as the TUI)
data/                 game JSON + neows_blessings.json + images/ (refreshable)
```

## Testing

```sh
go test ./...
```

Note: tests run from their package directory, so codex/art tests reference data
via relative paths (`../../data`). TUI logic is tested headlessly by feeding the
model `tea.KeyMsg` values and asserting state transitions (`internal/app/app_test.go`).

## Known constraints

- Must be run from the project root (relative `data/` and `runs.db` paths). A
  future improvement is embedding the JSON and moving `runs.db` under
  `~/.local/share/spire-deck-manager/` so `go install` works from anywhere.
- Portraits need a truecolor terminal (no 256-color fallback yet).

## Dependencies

cobra (CLI) · huh (forms) · bubbletea + bubbles + lipgloss (TUI) ·
sahilm/fuzzy (fuzzy match) · modernc.org/sqlite (pure-Go SQLite).
