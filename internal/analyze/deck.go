// Package analyze computes deck profiles for the active run. It models a deck
// as a 3D "volume": attack and block form the area, and velocity (draw, energy,
// thinning) is the height. Each axis uses a saturating curve so raw output has
// diminishing returns, and scaling cards (Vulnerable, Strength, Dexterity…)
// multiply their axis rather than adding to it.
package analyze

import (
	"strconv"
	"strings"

	"spire-deck-manager/internal/codex"
	"spire-deck-manager/internal/store"
)

type Profile struct {
	Cards int

	// Attack/Block are raw single-play totals across the deck:
	// Attack = Σ damage×hits, Block = Σ block, with upgrade deltas applied.
	Attack int
	Block  int

	// Cost totals of the cards that contribute to each dimension, used for
	// per-energy efficiency.
	AttackCost int
	BlockCost  int

	AttackCards int
	SkillCards  int
	PowerCards  int
	OtherCards  int

	ExhaustCards int

	// AttackMult/BlockMult are deck-level multipliers (≥1) accumulated from
	// scaling cards: one Vulnerable/Strength/Dexterity card scales the whole
	// axis instead of adding a flat amount. VelocityRaw is the pre-saturation
	// "do more with your deck" signal (draw + energy + thinning).
	AttackMult  float64
	BlockMult   float64
	VelocityRaw float64

	// Scaling signals, kept for display.
	StrengthGen   int
	DexterityGen  int
	FocusGen      int
	VulnerableGen int
	CardDraw      int
	EnergyGen     int
	StarGen       int // Regent stars gained (a weaker, half-energy resource)
}

// AttackPerEnergy and BlockPerEnergy express output per energy spent. Returns
// 0 when no contributing cards exist.
func (p Profile) AttackPerEnergy() float64 { return ratio(p.Attack, p.AttackCost) }
func (p Profile) BlockPerEnergy() float64  { return ratio(p.Block, p.BlockCost) }

func ratio(n, d int) float64 {
	if d <= 0 {
		return 0
	}
	return float64(n) / float64(d)
}

// Tuning constants. The shape of the model (saturating axes, multiplicative
// volume) is fixed; these magnitudes are rough and meant to be calibrated
// against real decks, so they live together here.
const (
	satAttack   = 120.0 // raw attack at which the axis is "half full"
	satBlock    = 90.0  // raw block at the half-full point
	satVelocity = 6.0   // velocity signal at the half-full point
	velMax      = 1.5   // velocity caps the height at 1+velMax
	multCap     = 3.0   // ceiling on any single axis multiplier

	velPerDraw    = 1.0 // per net card drawn
	velPerEnergy  = 1.5 // per energy gained
	velPerStar    = 0.5 // per Regent star — a weaker resource than energy
	velPerExhaust = 0.5 // per exhaust card (rough thinning proxy; noisy)
)

type scaleAxis int

const (
	axisNone scaleAxis = iota
	axisAttack
	axisBlock
)

// powerScaling maps an applied power (lowercased name) to the axis it
// multiplies and the multiplier added per point of amount applied across the
// deck. e.g. one Lethality (amount 50) adds 50*0.005 = +0.25 to AttackMult.
var powerScaling = map[string]struct {
	axis   scaleAxis
	perAmt float64
}{
	"vulnerable": {axisAttack, 0.04},
	"strength":   {axisAttack, 0.03},
	"lethality":  {axisAttack, 0.005}, // amount is a percent
	"vigor":      {axisAttack, 0.01},
	"weak":       {axisBlock, 0.03}, // enemy deals less = mitigation
	"dexterity":  {axisBlock, 0.03},
	"plating":    {axisBlock, 0.02},
	"intangible": {axisBlock, 0.15},
	"thorns":     {axisBlock, 0.01},
}

func sat(x, t float64) float64 {
	if x <= 0 {
		return 0
	}
	return x / (x + t)
}

func clampMult(m float64) float64 {
	switch {
	case m < 1:
		return 1
	case m > multCap:
		return multCap
	default:
		return m
	}
}

// Volume is the 3D deck score: attack and block scores (0..1) define an area,
// velocity (1..1+velMax) lifts it into a volume. Weakest names the axis whose
// growth would raise Volume most.
type Volume struct {
	AttackScore float64
	BlockScore  float64
	Velocity    float64
	Area        float64
	Volume      float64
	Weakest     string
}

func (p Profile) VolumeScore() Volume {
	am := clampMult(p.AttackMult)
	bm := clampMult(p.BlockMult)
	a := sat(float64(p.Attack)*am, satAttack)
	b := sat(float64(p.Block)*bm, satBlock)
	v := 1 + sat(p.VelocityRaw, satVelocity)*velMax

	// Weakest = lowest normalized factor; that's where a fixed improvement
	// multiplies the product the most.
	velNorm := (v - 1) / velMax
	weakest, low := "Attack", a
	if b < low {
		weakest, low = "Block", b
	}
	if velNorm < low {
		weakest = "Velocity"
	}

	return Volume{
		AttackScore: a,
		BlockScore:  b,
		Velocity:    v,
		Area:        a * b,
		Volume:      a * b * v,
		Weakest:     weakest,
	}
}

// VelocityPart is one input to the velocity axis: a count of sources times the
// weight each contributes.
type VelocityPart struct {
	Label  string
	Count  int
	Weight float64
}

func (vp VelocityPart) Contribution() float64 { return float64(vp.Count) * vp.Weight }

// VelocityBreakdown explains the velocity height: the weighted parts that sum
// to Raw, the saturation half-point, and the resulting Height multiplier
// (1 + sat(Raw, HalfPoint)*velMax).
type VelocityBreakdown struct {
	Parts     []VelocityPart
	Raw       float64
	HalfPoint float64
	Height    float64
}

func (p Profile) VelocityBreakdown() VelocityBreakdown {
	return VelocityBreakdown{
		Parts: []VelocityPart{
			{"draw", p.CardDraw, velPerDraw},
			{"energy", p.EnergyGen, velPerEnergy},
			{"stars", p.StarGen, velPerStar},
			{"exhaust", p.ExhaustCards, velPerExhaust},
		},
		Raw:       p.VelocityRaw,
		HalfPoint: satVelocity,
		Height:    1 + sat(p.VelocityRaw, satVelocity)*velMax,
	}
}

func Analyze(deck []store.RunCard, c *codex.Codex) Profile {
	p := Profile{AttackMult: 1, BlockMult: 1}
	for _, rc := range deck {
		p.Cards++
		card := c.Card(rc.CardID)
		if card == nil {
			p.OtherCards++
			continue
		}

		switch strings.ToLower(card.Type) {
		case "attack":
			p.AttackCards++
		case "skill":
			p.SkillCards++
		case "power":
			p.PowerCards++
		default:
			p.OtherCards++
		}

		cost := effectiveCost(card, rc.Upgraded)

		if dmg := effectiveDamage(card, rc.Upgraded); dmg > 0 {
			hits := 1
			if card.HitCount != nil && *card.HitCount > 0 {
				hits = *card.HitCount
			}
			p.Attack += dmg * hits
			if cost > 0 {
				p.AttackCost += cost
			}
		}
		if blk := effectiveBlock(card, rc.Upgraded); blk > 0 {
			p.Block += blk
			if cost > 0 {
				p.BlockCost += cost
			}
		}

		if card.CardsDraw != nil {
			p.CardDraw += *card.CardsDraw
		}
		// Only real energy gains use the energyIcons template. The codex
		// stores a card's `Energy` var in energy_gain even when it's a
		// threshold reference (e.g. Heavenly Drill's "Double X if it's 4 or
		// more"), so gate on the template to skip those false positives.
		if card.EnergyGain != nil && strings.Contains(card.DescriptionRaw, "Energy:energyIcons") {
			p.EnergyGen += *card.EnergyGain
		}
		if n, ok := toInt(card.Vars["Stars"]); ok {
			p.StarGen += n
		}
		for _, kw := range card.Keywords {
			if strings.EqualFold(kw, "Exhaust") {
				p.ExhaustCards++
			}
		}
		for _, pa := range card.PowersApplied {
			name := strings.ToLower(pa.Power)
			switch name {
			case "strength":
				p.StrengthGen += pa.Amount
			case "dexterity":
				p.DexterityGen += pa.Amount
			case "focus":
				p.FocusGen += pa.Amount
			case "vulnerable":
				p.VulnerableGen += pa.Amount
			}
			if s, ok := powerScaling[name]; ok {
				switch s.axis {
				case axisAttack:
					p.AttackMult += s.perAmt * float64(pa.Amount)
				case axisBlock:
					p.BlockMult += s.perAmt * float64(pa.Amount)
				}
			}
		}
	}

	p.VelocityRaw = velPerDraw*float64(p.CardDraw) +
		velPerEnergy*float64(p.EnergyGen) +
		velPerStar*float64(p.StarGen) +
		velPerExhaust*float64(p.ExhaustCards)

	return p
}

func effectiveDamage(card *codex.Card, upgraded bool) int {
	if card.Damage == nil {
		return 0
	}
	d := *card.Damage
	if upgraded {
		d += upgradeDelta(card.Upgrade, "damage")
	}
	return d
}

func effectiveBlock(card *codex.Card, upgraded bool) int {
	if card.Block == nil {
		return 0
	}
	b := *card.Block
	if upgraded {
		b += upgradeDelta(card.Upgrade, "block")
	}
	return b
}

func effectiveCost(card *codex.Card, upgraded bool) int {
	cost := 0
	if card.Cost != nil {
		cost = *card.Cost
	}
	if upgraded && card.Upgrade != nil {
		if v, ok := card.Upgrade["cost"]; ok {
			if n, ok := toInt(v); ok {
				return n // upgrade specifies an absolute cost
			}
		}
	}
	return cost
}

// upgradeDelta reads a signed delta like "+3" or "-1" from a card's upgrade
// map. Numbers (rare for deltas) are treated as their integer value.
func upgradeDelta(upgrade map[string]any, key string) int {
	if upgrade == nil {
		return 0
	}
	v, ok := upgrade[key]
	if !ok {
		return 0
	}
	switch t := v.(type) {
	case string:
		n, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(t), "+"))
		return n
	case float64:
		return int(t)
	}
	return 0
}

func toInt(v any) (int, bool) {
	switch t := v.(type) {
	case float64:
		return int(t), true
	case int:
		return t, true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(t))
		return n, err == nil
	}
	return 0, false
}
