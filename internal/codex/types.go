package codex

// Card mirrors a single entry in spire-codex's cards.json.
// Pointer fields are used where the source schema can be null (e.g. X-cost
// cards have cost == null).
type Card struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	DescriptionRaw string         `json:"description_raw"`
	Cost           *int           `json:"cost"`
	IsXCost        *bool          `json:"is_x_cost"`
	IsXStarCost    *bool          `json:"is_x_star_cost"`
	StarCost       *int           `json:"star_cost"`
	Type           string         `json:"type"`
	Rarity         string         `json:"rarity"`
	Target         string         `json:"target"`
	Color          string         `json:"color"`
	Damage         *int           `json:"damage"`
	Block          *int           `json:"block"`
	HitCount       *int           `json:"hit_count"`
	PowersApplied  []PowerApplied `json:"powers_applied"`
	CardsDraw      *int           `json:"cards_draw"`
	EnergyGain     *int           `json:"energy_gain"`
	HPLoss         *int           `json:"hp_loss"`
	Keywords       []string       `json:"keywords"`
	Tags           []string       `json:"tags"`
	SpawnsCards    []string       `json:"spawns_cards"`
	Vars           map[string]any `json:"vars"`
	Upgrade        map[string]any `json:"upgrade"`
	ImageURL       string         `json:"image_url"`
}

type PowerApplied struct {
	Power  string `json:"power"`
	Amount int    `json:"amount"`
}

type Character struct {
	ID             string   `json:"id"`
	Name           string   `json:"name"`
	Description    string   `json:"description"`
	StartingHP     int      `json:"starting_hp"`
	StartingGold   int      `json:"starting_gold"`
	MaxEnergy      int      `json:"max_energy"`
	OrbSlots       int      `json:"orb_slots"`
	StartingDeck   []string `json:"starting_deck"`
	StartingRelics []string `json:"starting_relics"`
	UnlocksAfter   string   `json:"unlocks_after"`
	Color          string   `json:"color"`
	ImageURL       string   `json:"image_url"`
}

type Relic struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	DescriptionRaw string `json:"description_raw"`
	Flavor         string `json:"flavor"`
	Rarity         string `json:"rarity"`
	Pool           string `json:"pool"`
	ImageURL       string `json:"image_url"`
}

type Monster struct {
	ID             string         `json:"id"`
	Name           string         `json:"name"`
	Type           string         `json:"type"`
	MinHP          int            `json:"min_hp"`
	MaxHP          int            `json:"max_hp"`
	MinHPAscension *int           `json:"min_hp_ascension"`
	MaxHPAscension *int           `json:"max_hp_ascension"`
	Moves          []MonsterMove  `json:"moves"`
	DamageValues   map[string]any `json:"damage_values"`
	BlockValues    map[string]any `json:"block_values"`
	ImageURL       string         `json:"image_url"`
}

// MonsterMove names one of a monster's possible actions. The damage/block
// numbers are kept as flexible map[string]any because spire-codex uses two
// shapes interchangeably ({"normal":X,"ascension":Y} objects and bare ints).
type MonsterMove struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Encounter struct {
	ID       string             `json:"id"`
	Name     string             `json:"name"`
	RoomType string             `json:"room_type"`
	IsWeak   bool               `json:"is_weak"`
	Act      string             `json:"act"`
	Tags     []string           `json:"tags"`
	Monsters []EncounterMonster `json:"monsters"`
	LossText string             `json:"loss_text"`
}

type EncounterMonster struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Event struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Type        string        `json:"type"`
	Act         string        `json:"act"`
	Description string        `json:"description"`
	Options     []EventOption `json:"options"`
}

type EventOption struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Act struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	NumRooms   int      `json:"num_rooms"`
	Bosses     []string `json:"bosses"`
	Ancients   []string `json:"ancients"`
	Events     []string `json:"events"`
	Encounters []string `json:"encounters"`
}

type Potion struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Rarity      string `json:"rarity"`
	Pool        string `json:"pool"`
	ImageURL    string `json:"image_url"`
}

type Power struct {
	Name        string `json:"name"`
	ID          string `json:"id"`
	Description string `json:"description"`
	Type        string `json:"type"`
	StackType   string `json:"stack_type"`
}

type Keyword struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}
