package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/library"
)

func TestSettingsQuality(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("s"))
	mustContain(t, m, "Settings", "Video quality")
	m = send(m, key("down"))
	m = send(m, key("right"))
	if d.Lib.Settings.Quality != "1080p" {
		t.Fatalf("quality = %q", d.Lib.Settings.Quality)
	}
	m = send(m, key("up"))
	send(m, key("right"))
	if !d.Lib.Settings.Dub {
		t.Fatal("dub not toggled")
	}
	reloaded, _ := library.Load(libPath(d))
	if reloaded.Settings.Quality != "1080p" || !reloaded.Settings.Dub {
		t.Fatalf("not saved: %+v", reloaded.Settings)
	}
}

func TestHelpOverlay(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("?"))
	mustContain(t, m, "re-match", "My List")
	m = send(m, key("esc"))
	if m.(*Model).modal != nil {
		t.Fatal("esc did not close help")
	}
}

func TestNowPlayingLocked(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	var m tea.Model = start(t, d)
	m, _ = m.Update(frierenPlay) // don't run the play command: mpv "still open"
	mustContain(t, m, "Close mpv to come back")
	m, cmd := m.Update(key("q"))
	if cmd != nil {
		if _, quit := cmd().(tea.QuitMsg); quit {
			t.Fatal("q quit while mpv was playing")
		}
	}
	m, _ = m.Update(key("esc"))
	mustContain(t, m, "Close mpv to come back")
}

func libPath(d Deps) string { return d.Lib.Path() }
