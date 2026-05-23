package analyze

import "testing"

// prof builds a Profile with neutral (1.0) multipliers, like Analyze does.
func prof(attack, block int, velRaw float64) Profile {
	return Profile{
		Attack:      attack,
		Block:       block,
		AttackMult:  1,
		BlockMult:   1,
		VelocityRaw: velRaw,
	}
}

// Adding to the weak axis must raise volume more than adding the same to the
// strong axis — the core "balance is rewarded" property.
func TestVolumeRewardsBalance(t *testing.T) {
	base := prof(40, 200, 0) // attack-starved
	addAttack := prof(80, 200, 0)
	addBlock := prof(40, 240, 0)

	gainAttack := addAttack.VolumeScore().Volume - base.VolumeScore().Volume
	gainBlock := addBlock.VolumeScore().Volume - base.VolumeScore().Volume

	if gainAttack <= gainBlock {
		t.Fatalf("growing the weak axis should help more: attack gain %.4f, block gain %.4f",
			gainAttack, gainBlock)
	}
}

// Diminishing returns: the same +40 attack matters far less once the axis is
// already large (the Bludgeon-after-Ashen-Strike case).
func TestVolumeDiminishingReturns(t *testing.T) {
	lowGain := prof(40, 100, 0).VolumeScore().AttackScore - prof(0, 100, 0).VolumeScore().AttackScore
	highGain := prof(440, 100, 0).VolumeScore().AttackScore - prof(400, 100, 0).VolumeScore().AttackScore

	if highGain >= lowGain {
		t.Fatalf("expected diminishing returns: low-base gain %.4f, high-base gain %.4f",
			lowGain, highGain)
	}
}

// A scaling multiplier raises its axis without adding raw output.
func TestVolumeMultiplierScales(t *testing.T) {
	plain := prof(100, 100, 0)
	scaled := prof(100, 100, 0)
	scaled.AttackMult = 2

	if scaled.VolumeScore().AttackScore <= plain.VolumeScore().AttackScore {
		t.Fatalf("multiplier should raise attack score: %.4f vs %.4f",
			scaled.VolumeScore().AttackScore, plain.VolumeScore().AttackScore)
	}
}

func TestVolumeWeakestAxis(t *testing.T) {
	cases := []struct {
		name string
		p    Profile
		want string
	}{
		{"block starved", prof(300, 10, 20), "Block"},
		{"attack starved", prof(10, 300, 20), "Attack"},
		{"no velocity", prof(300, 300, 0), "Velocity"},
	}
	for _, tc := range cases {
		if got := tc.p.VolumeScore().Weakest; got != tc.want {
			t.Errorf("%s: weakest = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// A Regent star is a weaker resource than energy and must weigh less.
func TestVelocityStarsBelowEnergy(t *testing.T) {
	vb := Profile{CardDraw: 1, EnergyGen: 1, StarGen: 1, ExhaustCards: 1}.VelocityBreakdown()

	parts := map[string]VelocityPart{}
	for _, p := range vb.Parts {
		parts[p.Label] = p
	}
	if parts["stars"].Weight != 0.5 {
		t.Fatalf("star weight = %.3f, want 0.5", parts["stars"].Weight)
	}
	if parts["stars"].Weight >= parts["energy"].Weight {
		t.Errorf("star weight %.3f should be below energy %.3f",
			parts["stars"].Weight, parts["energy"].Weight)
	}
	if got := parts["stars"].Contribution(); got != parts["stars"].Weight {
		t.Errorf("one star contribution = %.3f, want %.3f", got, parts["stars"].Weight)
	}
}

// Stars feed VelocityRaw at the half-energy weight when Analyze runs.
func TestVelocityRawIncludesStars(t *testing.T) {
	onlyStar := prof(0, 0, velPerStar*4) // mimic 4 stars' contribution
	if got := onlyStar.VolumeScore().Velocity; got <= 1 {
		t.Fatalf("star-driven velocity should lift height above 1, got %.3f", got)
	}
}

// Velocity is a height multiplier: it lifts volume above the flat area.
func TestVolumeVelocityLifts(t *testing.T) {
	flat := prof(150, 150, 0).VolumeScore()
	tall := prof(150, 150, 30).VolumeScore()

	if tall.Velocity <= 1 {
		t.Fatalf("velocity signal should push height above 1, got %.3f", tall.Velocity)
	}
	if tall.Volume <= flat.Volume {
		t.Fatalf("velocity should raise volume: %.4f vs %.4f", tall.Volume, flat.Volume)
	}
	if tall.Area != flat.Area {
		t.Fatalf("velocity must not change area: %.4f vs %.4f", tall.Area, flat.Area)
	}
}
