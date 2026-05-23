package codex

import "strings"

// Codex is the in-memory catalog of all Slay the Spire 2 game data.
// Slices preserve source order; *ByID maps point into those slices for O(1)
// lookup. Build via Load.
type Codex struct {
	Cards      []Card
	Characters []Character
	Relics     []Relic
	Monsters   []Monster
	Encounters []Encounter
	Events     []Event
	Acts       []Act
	Potions    []Potion
	Powers     []Power
	Keywords   []Keyword
	Blessings  []Blessing

	cardByID      map[string]*Card
	characterByID map[string]*Character
	relicByID     map[string]*Relic
	monsterByID   map[string]*Monster
	encounterByID map[string]*Encounter
	eventByID     map[string]*Event
	actByID       map[string]*Act
	potionByID    map[string]*Potion
	powerByID     map[string]*Power
	keywordByID   map[string]*Keyword
}

func (c *Codex) buildIndexes() {
	c.cardByID = make(map[string]*Card, len(c.Cards))
	for i := range c.Cards {
		c.cardByID[normalizeID(c.Cards[i].ID)] = &c.Cards[i]
	}
	c.characterByID = make(map[string]*Character, len(c.Characters))
	for i := range c.Characters {
		c.characterByID[normalizeID(c.Characters[i].ID)] = &c.Characters[i]
	}
	c.relicByID = make(map[string]*Relic, len(c.Relics))
	for i := range c.Relics {
		c.relicByID[normalizeID(c.Relics[i].ID)] = &c.Relics[i]
	}
	c.monsterByID = make(map[string]*Monster, len(c.Monsters))
	for i := range c.Monsters {
		c.monsterByID[normalizeID(c.Monsters[i].ID)] = &c.Monsters[i]
	}
	c.encounterByID = make(map[string]*Encounter, len(c.Encounters))
	for i := range c.Encounters {
		c.encounterByID[normalizeID(c.Encounters[i].ID)] = &c.Encounters[i]
	}
	c.eventByID = make(map[string]*Event, len(c.Events))
	for i := range c.Events {
		c.eventByID[normalizeID(c.Events[i].ID)] = &c.Events[i]
	}
	c.actByID = make(map[string]*Act, len(c.Acts))
	for i := range c.Acts {
		c.actByID[normalizeID(c.Acts[i].ID)] = &c.Acts[i]
	}
	c.potionByID = make(map[string]*Potion, len(c.Potions))
	for i := range c.Potions {
		c.potionByID[normalizeID(c.Potions[i].ID)] = &c.Potions[i]
	}
	c.powerByID = make(map[string]*Power, len(c.Powers))
	for i := range c.Powers {
		c.powerByID[normalizeID(c.Powers[i].ID)] = &c.Powers[i]
	}
	c.keywordByID = make(map[string]*Keyword, len(c.Keywords))
	for i := range c.Keywords {
		c.keywordByID[normalizeID(c.Keywords[i].ID)] = &c.Keywords[i]
	}
}

func (c *Codex) Card(id string) *Card           { return c.cardByID[normalizeID(id)] }
func (c *Codex) Character(id string) *Character { return c.characterByID[normalizeID(id)] }
func (c *Codex) Relic(id string) *Relic         { return c.relicByID[normalizeID(id)] }
func (c *Codex) Monster(id string) *Monster     { return c.monsterByID[normalizeID(id)] }
func (c *Codex) Encounter(id string) *Encounter { return c.encounterByID[normalizeID(id)] }
func (c *Codex) Event(id string) *Event         { return c.eventByID[normalizeID(id)] }
func (c *Codex) Act(id string) *Act             { return c.actByID[normalizeID(id)] }
func (c *Codex) Potion(id string) *Potion       { return c.potionByID[normalizeID(id)] }
func (c *Codex) Power(id string) *Power         { return c.powerByID[normalizeID(id)] }
func (c *Codex) Keyword(id string) *Keyword     { return c.keywordByID[normalizeID(id)] }

// normalizeID converts identifiers between the two casing styles used in
// spire-codex (CamelCase in characters.starting_deck, UPPER_SNAKE in
// cards.id). Both forms resolve to the same canonical key.
//
//	"StrikeDefect"  -> "STRIKE_DEFECT"
//	"STRIKE_DEFECT" -> "STRIKE_DEFECT"
//	"Dualcast"      -> "DUALCAST"
func normalizeID(id string) string {
	var b []byte
	for i := 0; i < len(id); i++ {
		ch := id[i]
		if i > 0 && ch >= 'A' && ch <= 'Z' && id[i-1] >= 'a' && id[i-1] <= 'z' {
			b = append(b, '_')
		}
		b = append(b, ch)
	}
	return strings.ToUpper(string(b))
}

// CardsForCharacter returns every card a given character can pick up by
// default: cards in that character's pool plus the universal "colorless" pool.
//
// Note: card.color is the lowercase character *name* ("regent", "defect", …),
// NOT the character.color theme value ("orange", "blue"). So we match against
// the character id, not the theme color. Pass characterID == "" for all cards.
func (c *Codex) CardsForCharacter(characterID string) []*Card {
	want := strings.ToLower(characterID)
	out := make([]*Card, 0, 128)
	for i := range c.Cards {
		cc := strings.ToLower(c.Cards[i].Color)
		if want == "" || cc == want || cc == "colorless" {
			out = append(out, &c.Cards[i])
		}
	}
	return out
}

// RelicsForCharacter returns relics in the shared pool plus the character's
// own pool. spire-codex's relic.pool is "shared" or a character id (lowercase).
func (c *Codex) RelicsForCharacter(characterID string) []*Relic {
	want := strings.ToLower(characterID)
	out := make([]*Relic, 0, 64)
	for i := range c.Relics {
		p := strings.ToLower(c.Relics[i].Pool)
		if p == "shared" || p == want {
			out = append(out, &c.Relics[i])
		}
	}
	return out
}
