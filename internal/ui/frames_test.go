package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/anicli"
)

// frames drives every page and dialog at a given size.
func frames(t *testing.T, w, h int) map[string]string {
	t.Helper()
	// each frame gets a fresh model: send mutates the *Model it is given
	fresh := func(msgs ...tea.Msg) string {
		d, fp := testDeps(t)
		d.Lib.MarkWatched(7, "Dandadan with a very long title that will not fit", 12, 3, t0)
		d.Lib.MarkWatched(frierenID, "Frieren", 28, 1, t0)
		d.Lib.ToggleWatchLater(5, "Trendy Show")
		fp.results = []anicli.Result{{Index: 1, Title: "Blue Lock Episode Nagi"}, {Index: 2, Title: "Blue Lock vs U-20"}}
		m := send(start(t, d), tea.WindowSizeMsg{Width: w, Height: h})
		for _, msg := range msgs {
			m = send(m, msg)
		}
		return view(m)
	}
	search := []tea.Msg{key("/")}
	for _, r := range "frieren" {
		search = append(search, key(string(r)))
	}
	return map[string]string{
		"home":     fresh(),
		"show":     fresh(openShowMsg{frierenID}),
		"search":   fresh(append(search, key("enter"))...),
		"mylist":   fresh(key("3")),
		"history":  fresh(key("3"), key("]"), key("]"), key("]")),
		"help":     fresh(key("?")),
		"settings": fresh(key("s")),
		"palette":  fresh(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}),
		"picker":   fresh(playMsg{ID: 9, Title: "Blue Lock", Titles: []string{"Blue Lock"}, Ep: 1}),
	}
}

func TestFramesFitTerminal(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {120, 40}, {200, 60}} {
		w, h := size[0], size[1]
		for name, v := range frames(t, w, h) {
			lines := strings.Split(v, "\n")
			if len(lines) != h {
				t.Errorf("%s at %dx%d: %d lines", name, w, h, len(lines))
			}
			for i, l := range lines {
				if lw := ansi.StringWidth(l); lw > w {
					t.Errorf("%s at %dx%d: line %d is %d wide: %q", name, w, h, i, lw, ansi.Strip(l))
				}
			}
			if dir := os.Getenv("SNAPSHOT_DIR"); dir != "" {
				os.MkdirAll(dir, 0o755)
				base := filepath.Join(dir, name+"-"+strconv.Itoa(w)+"x"+strconv.Itoa(h))
				os.WriteFile(base+".ans", []byte(v), 0o644)
				os.WriteFile(base+".txt", []byte(ansi.Strip(v)), 0o644)
			}
		}
	}
}
