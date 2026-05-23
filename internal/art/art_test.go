package art

import (
	"strings"
	"testing"
)

func TestRenderRegent(t *testing.T) {
	s, err := RenderFile("../../data/images/characters/char_select_regent.png", 36)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	lines := strings.Split(s, "\n")
	if len(lines) < 5 {
		t.Fatalf("too few rows: %d", len(lines))
	}
	if !strings.Contains(s, "▀") && !strings.Contains(s, "▄") {
		t.Fatalf("no block glyphs in output")
	}
	t.Logf("rows=%d, first row visible-width≈36", len(lines))
}
