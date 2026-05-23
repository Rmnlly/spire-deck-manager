CREATE TABLE IF NOT EXISTS runs (
    id              INTEGER PRIMARY KEY AUTOINCREMENT,
    character_id    TEXT NOT NULL,
    neows_blessing  TEXT,
    ascension       INTEGER NOT NULL DEFAULT 0,
    started_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    ended_at        TIMESTAMP,
    outcome         TEXT,
    current_act     TEXT,
    current_floor   INTEGER NOT NULL DEFAULT 0,
    is_active       INTEGER NOT NULL DEFAULT 0,
    notes           TEXT
);

CREATE TABLE IF NOT EXISTS run_cards (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id        INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    card_id       TEXT NOT NULL,
    upgraded      INTEGER NOT NULL DEFAULT 0,
    source        TEXT,
    added_floor   INTEGER,
    added_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    removed_at    TIMESTAMP
);

CREATE TABLE IF NOT EXISTS run_relics (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id        INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    relic_id      TEXT NOT NULL,
    source        TEXT,
    added_floor   INTEGER,
    added_at      TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS run_potions (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id        INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    potion_id     TEXT NOT NULL,
    used          INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS run_encounters (
    id            INTEGER PRIMARY KEY AUTOINCREMENT,
    run_id        INTEGER NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
    floor         INTEGER,
    act_id        TEXT,
    kind          TEXT,
    ref_id        TEXT,
    outcome       TEXT,
    hp_before     INTEGER,
    hp_after      INTEGER,
    notes         TEXT,
    occurred_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS run_cards_run_idx       ON run_cards(run_id, removed_at);
CREATE INDEX IF NOT EXISTS run_relics_run_idx      ON run_relics(run_id);
CREATE INDEX IF NOT EXISTS run_encounters_run_idx  ON run_encounters(run_id, occurred_at);
CREATE UNIQUE INDEX IF NOT EXISTS runs_active_idx  ON runs(is_active) WHERE is_active = 1;
