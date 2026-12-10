package ui

import (
	"image/color"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func testModel(t *testing.T) *Model {
	t.Helper()
	d, _ := testDeps(t)
	return start(t, d).(*Model)
}

func TestPosterCardWidth(t *testing.T) {
	m := testModel(t)
	for _, focused := range []bool{false, true} {
		lines := strings.Split(m.posterCard(card{Title: "Frieren", Sub: "ep 3/28"}, focused), "\n")
		if len(lines) != cardH {
			t.Fatalf("focused=%v lines=%d", focused, len(lines))
		}
		for i, l := range lines {
			if w := lipgloss.Width(l); w != cardW {
				t.Fatalf("focused=%v line %d width %d", focused, i, w)
			}
		}
	}
}

func TestPosterCardWidthWideTitle(t *testing.T) {
	m := testModel(t)
	out := m.posterCard(card{Title: "進撃の巨人 The Final Season Part 2 🔥", Sub: "★ 8.2"}, true)
	for i, l := range strings.Split(out, "\n") {
		if w := lipgloss.Width(l); w != cardW {
			t.Fatalf("line %d width %d: %q", i, w, l)
		}
	}
	if !strings.Contains(out, "…") {
		t.Fatal("long title not truncated with …")
	}
}

func TestPosterPlaceholderWithoutArt(t *testing.T) {
	m := testModel(t)
	if out := m.posterCard(card{Title: "x"}, false); !strings.Contains(out, "48;2;42;42;53") {
		t.Fatal("no placeholder art")
	}
}

func manyCards(n int) []card {
	var cs []card
	for i := range n {
		cs = append(cs, card{Title: "Show" + string(rune('A'+i))})
	}
	return cs
}

func TestRowStripScrolls(t *testing.T) {
	m := testModel(t)
	out := m.rowStrip("Trending now", manyCards(20), 0, true, 100, 0, 0, nil)
	if !strings.Contains(out, "ShowE") || strings.Contains(out, "ShowF") || !strings.Contains(out, "›") {
		t.Fatalf("expected 5 cards (A–E):\n%s", out)
	}
	out = m.rowStrip("Trending now", manyCards(20), 12, true, 100, 0, 0, nil)
	if !strings.Contains(out, "ShowM") || strings.Contains(out, "ShowA") {
		t.Fatalf("focused card 12 (M) not in view:\n%s", out)
	}
}

func TestGridCols(t *testing.T) {
	if gridCols(80) != 4 || gridCols(160) != 9 || gridCols(10) != 1 {
		t.Fatalf("got %d %d %d", gridCols(80), gridCols(160), gridCols(10))
	}
}

type stubModal struct{}

func (stubModal) Update(tea.Msg) (overlay, tea.Cmd) { return stubModal{}, nil }
func (stubModal) View(w, h int) string              { return "MODAL-TEXT" }
func (stubModal) Hints() string                     { return "esc close" }

func TestOverlayCentred(t *testing.T) {
	m := testModel(t)
	m.modal = stubModal{}
	m.Update(nil) // state changes reach the screen through Update
	v := view(m)
	if !strings.Contains(v, "MODAL-TEXT") || !strings.Contains(v, "ani-tv") {
		t.Fatalf("missing modal or base:\n%s", v)
	}
	for _, l := range strings.Split(v, "\n") {
		if i := strings.Index(l, "MODAL-TEXT"); i >= 0 {
			if col := lipgloss.Width(l[:i]); col < 30 {
				t.Fatalf("modal not centred, col %d", col)
			}
		}
	}
	mustContain(t, m, "esc close")
}

func TestTooSmall(t *testing.T) {
	var m tea.Model = testModel(t)
	m = send(m, tea.WindowSizeMsg{Width: 60, Height: 20})
	mustContain(t, m, "Make the window bigger")
	m = send(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	mustContain(t, m, "Home", "My List")
}

func lum(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return (0.2126*float64(r>>8) + 0.7152*float64(g>>8) + 0.0722*float64(b>>8)) / 255
}

func TestAccentFor(t *testing.T) {
	if r, g, b, _ := accentFor("#bbf1a1").RGBA(); r>>8 != 0xbb || g>>8 != 0xf1 || b>>8 != 0xa1 {
		t.Fatal("bright colour changed")
	}
	if accentFor("") != accent || accentFor("nope") != accent {
		t.Fatal("fallback not theme accent")
	}
	if l := lum(accentFor("#101010")); l < 0.35 {
		t.Fatalf("dark colour not brightened: %f", l)
	}
}

func TestToastShows(t *testing.T) {
	m := testModel(t)
	m.notify("Added to My List")
	m.Update(nil)
	mustContain(t, m, "Added to My List")
}

func TestKeycapsDropsWholeHintsWhenNarrow(t *testing.T) {
	if got := ansi.Strip(keycaps("esc back · q quit", 80)); got != "esc back   q quit" {
		t.Fatalf("got %q", got)
	}
	if got := ansi.Strip(keycaps("esc back · q quit · w My List", 12)); strings.Contains(got, "quit") || !strings.HasPrefix(got, "esc back") {
		t.Fatalf("narrow: %q", got)
	}
}
