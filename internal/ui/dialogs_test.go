package ui

import (
	"strings"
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

func TestSkipIntroSetting(t *testing.T) {
	d, _ := testDeps(t)
	m := send(start(t, d), key("s"))
	if strings.Contains(view(m), "Skip intros") {
		t.Fatal("offered Skip intros without ani-skip installed")
	}
	d2, fp2 := testDeps(t)
	d2.CanSkip = true
	m = send(start(t, d2), key("s"))
	mustContain(t, m, "Skip intros")
	for range 3 {
		m = send(m, key("down"))
	}
	m = send(m, key("right"))
	if !d2.Lib.Settings.SkipIntro {
		t.Fatal("not turned on")
	}
	d2.Lib.Matches[1] = library.Match{Query: "a", Index: 1}
	send(start(t, d2), playMsg{ID: 1, Title: "A", Titles: []string{"A"}, Ep: 1})
	if len(fp2.opts) == 0 || !fp2.opts[len(fp2.opts)-1].Skip {
		t.Fatalf("play did not ask to skip intros: %+v", fp2.opts)
	}
}

func TestPlayerSetting(t *testing.T) {
	d, _ := testDeps(t)
	if strings.Contains(view(send(start(t, d), key("s"))), "Video player") {
		t.Fatal("offered a player choice without VLC installed")
	}
	d.CanVLC = true
	m := send(start(t, d), key("s"))
	mustContain(t, m, "Video player")
	for range 3 {
		m = send(m, key("down"))
	}
	send(m, key("right"))
	if d.Lib.Settings.Player != "vlc" {
		t.Fatalf("player = %q", d.Lib.Settings.Player)
	}
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	var pm tea.Model = start(t, d)
	pm, _ = pm.Update(frierenPlay) // don't run the play: the player "still open"
	mustContain(t, pm, "Close VLC to come back")
}
