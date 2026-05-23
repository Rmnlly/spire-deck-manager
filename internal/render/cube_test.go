package render

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"spire-deck-manager/internal/analyze"
)

// Proportion fix: the cube's drawn shape must reflect axis ratios on a shared
// scale — more attack widens it, more velocity heightens it.
func TestCubeProportions(t *testing.T) {
	wide, _ := buildCubeCanvas(analyze.Volume{AttackScore: 0.9, BlockScore: 0.2, Velocity: 1.5}, DefaultCubeYaw).occupiedBounds()
	narrow, _ := buildCubeCanvas(analyze.Volume{AttackScore: 0.2, BlockScore: 0.2, Velocity: 1.5}, DefaultCubeYaw).occupiedBounds()
	if wide <= narrow {
		t.Errorf("more attack should widen the cube: wide=%d narrow=%d", wide, narrow)
	}

	_, tall := buildCubeCanvas(analyze.Volume{AttackScore: 0.3, BlockScore: 0.3, Velocity: 2.5}, DefaultCubeYaw).occupiedBounds()
	_, short := buildCubeCanvas(analyze.Volume{AttackScore: 0.3, BlockScore: 0.3, Velocity: 1.0}, DefaultCubeYaw).occupiedBounds()
	if tall <= short {
		t.Errorf("more velocity should heighten the cube: tall=%d short=%d", tall, short)
	}
}

// Overall size encodes magnitude: a strong deck fills more pixels than a weak one.
func TestCubeMagnitude(t *testing.T) {
	big := buildCubeCanvas(analyze.Volume{AttackScore: 0.9, BlockScore: 0.9, Velocity: 2.4}, DefaultCubeYaw).filled()
	small := buildCubeCanvas(analyze.Volume{AttackScore: 0.1, BlockScore: 0.1, Velocity: 1.1}, DefaultCubeYaw).filled()
	if big <= small {
		t.Errorf("a stronger deck should fill more pixels: big=%d small=%d", big, small)
	}
}

// The rendered output must be non-empty and carry the three labeled axes.
func TestCubeRenders(t *testing.T) {
	out := volumeCube(analyze.Volume{AttackScore: 0.5, BlockScore: 0.5, Velocity: 1.8}, DefaultCubeYaw)
	for _, axis := range []string{"Attack", "Block", "Velocity"} {
		if !strings.Contains(out, axis) {
			t.Errorf("cube output missing %q axis label", axis)
		}
	}
	if buildCubeCanvas(analyze.Volume{AttackScore: 0.5, BlockScore: 0.5, Velocity: 1.8}, DefaultCubeYaw).filled() == 0 {
		t.Error("cube canvas is empty")
	}
}

// The three visible faces are lit from one direction, so they must shade into
// distinct tones — that brightness difference is what defines the cube's form.
func TestCubeFacesShaded(t *testing.T) {
	prev := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(prev)

	out := volumeCube(analyze.Volume{AttackScore: 0.6, BlockScore: 0.6, Velocity: 1.9}, DefaultCubeYaw)
	codes := map[string]bool{}
	for _, m := range regexp.MustCompile(`38;2;[0-9;]+`).FindAllString(out, -1) {
		codes[m] = true
	}
	if len(codes) < 3 {
		t.Errorf("expected ≥3 distinct face shades, got %d", len(codes))
	}
}
