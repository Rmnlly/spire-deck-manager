package render

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"spire-deck-manager/internal/analyze"
)

var (
	attackBarStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))  // red
	blockBarStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("12")) // blue
	velocityBarStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("10")) // green
)

const barWidth = 22

// Stats renders a deck's 3D volume: attack/block/velocity axes as saturating
// bars (with scaling multipliers), the resulting volume score, and which axis
// to grow next, plus per-energy efficiency and the card-type split. cubeYaw is
// the view angle for the 3D cube (use DefaultCubeYaw for a static frame).
func Stats(p analyze.Profile, characterName string, cubeYaw float64) string {
	var b strings.Builder
	vol := p.VolumeScore()

	fmt.Fprintf(&b, "%s\n\n",
		headerStyle.Render(fmt.Sprintf("Deck analysis — %s · %d cards", characterName, p.Cards)))

	writeAxis(&b, "Attack", p.Attack, vol.AttackScore, p.AttackMult, attackBarStyle)
	writeAxis(&b, "Block", p.Block, vol.BlockScore, p.BlockMult, blockBarStyle)
	velNorm := volumeVelNorm(vol.Velocity)
	fmt.Fprintf(&b, "  %-8s %5s  %s  ×%.1f\n",
		"Velocity", "", velocityBarStyle.Render(bar(velNorm)), vol.Velocity)

	fmt.Fprintf(&b, "\n  %s   %s\n",
		headerStyle.Render(fmt.Sprintf("Volume %.0f", vol.Volume*100)),
		subtleStyle.Render(fmt.Sprintf("(area %.0f × velocity %.1f)", vol.Area*100, vol.Velocity)))
	fmt.Fprintf(&b, "  %s\n",
		subtleStyle.Render(fmt.Sprintf("weakest axis: %s — grow it to raise volume most", vol.Weakest)))

	fmt.Fprintf(&b, "\n  %s\n",
		subtleStyle.Render(fmt.Sprintf("per energy:  %.1f dmg/e · %.1f blk/e",
			p.AttackPerEnergy(), p.BlockPerEnergy())))
	fmt.Fprintf(&b, "  %s\n",
		subtleStyle.Render(fmt.Sprintf("composition: %d attacks · %d skills · %d powers · %d other",
			p.AttackCards, p.SkillCards, p.PowerCards, p.OtherCards)))
	fmt.Fprintf(&b, "  %s\n",
		subtleStyle.Render(fmt.Sprintf("scaling: vuln +%d · str +%d · dex +%d · draw +%d · energy +%d · star +%d · exhaust %d",
			p.VulnerableGen, p.StrengthGen, p.DexterityGen, p.CardDraw, p.EnergyGen, p.StarGen, p.ExhaustCards)))

	writeVelocity(&b, p.VelocityBreakdown())

	fmt.Fprintf(&b, "\n%s", volumeCube(vol, cubeYaw))

	return b.String()
}

// volumeVelNorm maps a velocity multiplier (1..1+velMax) back to a 0..1 bar
// fill. velMax is analyze's cap; mirrored here as 1.5.
func volumeVelNorm(v float64) float64 {
	const velMax = 1.5
	n := (v - 1) / velMax
	if n < 0 {
		return 0
	}
	if n > 1 {
		return 1
	}
	return n
}

// writeAxis renders one axis row: raw total, a saturating fill bar, the score
// percentage, and a ×N tag when scaling cards multiply the axis.
func writeAxis(b *strings.Builder, name string, raw int, score, mult float64, style lipgloss.Style) {
	tag := ""
	if mult > 1.01 {
		tag = subtleStyle.Render(fmt.Sprintf("  ×%.1f scaling", mult))
	}
	fmt.Fprintf(b, "  %-8s %5d  %s  %3.0f%%%s\n",
		name, raw, style.Render(bar(score)), score*100, tag)
}

// writeVelocity renders how the velocity height is computed: each source's
// count × weight = contribution, summing to the raw signal, which the
// saturating curve turns into the height multiplier.
func writeVelocity(b *strings.Builder, v analyze.VelocityBreakdown) {
	fmt.Fprintf(b, "\n  %s\n", headerStyle.Render("velocity breakdown"))
	for _, part := range v.Parts {
		fmt.Fprintf(b, "    %s\n",
			subtleStyle.Render(fmt.Sprintf("%-8s %4d × %.2f = %6.2f",
				part.Label, part.Count, part.Weight, part.Contribution())))
	}
	fmt.Fprintf(b, "    %s\n",
		subtleStyle.Render(fmt.Sprintf("raw %.2f → height ×%.1f  (saturates at %.0f)",
			v.Raw, v.Height, v.HalfPoint)))
}

func bar(frac float64) string {
	filled := int(frac*float64(barWidth) + 0.5)
	if filled > barWidth {
		filled = barWidth
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("█", filled) + subtleStyle.Render(strings.Repeat("░", barWidth-filled))
}
