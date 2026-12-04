package ui

import (
	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/library"
	"runtime"
	"strings"
	"testing"
)

func TestInstallHint(t *testing.T) {
	if !strings.Contains(installHint("windows"), "scoop install ani-cli mpv") {
		t.Fatal("windows hint")
	}
	if !strings.Contains(installHint("darwin"), "brew install ani-cli mpv") {
		t.Fatal("darwin hint")
	}
	l := installHint("linux")
	if !strings.Contains(l, "package manager") || !strings.Contains(l, "github.com/pystardust/ani-cli") {
		t.Fatal("linux hint")
	}
}

func TestSetupShownWhenMissing(t *testing.T) {
	d, _ := testDeps(t)
	d.Missing = []string{"mpv"}
	m := start(t, d)
	mustContain(t, m, "mpv")
	for _, line := range strings.Split(installHint(runtime.GOOS), "\n") {
		mustContain(t, m, strings.TrimSpace(line))
	}
}

func TestHomeSections(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	mustContain(t, m, "Continue watching", "Nothing in progress", "Trendy Show")

	d2, _ := testDeps(t)
	d2.Lib.MarkWatched(7, "Dandadan", 12, 3, t0)
	m = start(t, d2)
	mustContain(t, m, "Dandadan", "ep 4")
}

func TestHomeWatchLaterToggle(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	// focus is on the first item: the trending show (no other rows yet)
	m = send(m, key("w"))
	if !d.Lib.InWatchLater(5) {
		t.Fatal("w did not add to watch later")
	}
	mustContain(t, m, "Watch later", "Trendy Show")
}

func TestTabSwitchesNav(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	mustContain(t, m, "[Home]")
	m = send(m, key("tab"))
	mustContain(t, m, "[Search]")
	m = send(m, key("esc"))
	m = send(m, key("3"))
	mustContain(t, m, "[Library]")
}

const frierenID = 154587

func TestSearchOpensShow(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("/"))
	m = typeText(m, "frieren")
	m = send(m, key("enter"))
	mustContain(t, m, "Frieren: Beyond Journey's End")
	m = send(m, key("enter"))
	mustContain(t, m, "Frieren", "★ 9.0", "Adventure", "An elf mage.")
}

func TestSearchTypingIgnoresShortcuts(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("/"))
	m = typeText(m, "q1")
	mustContain(t, m, "[Search]", "q1")
}

func openShow(t *testing.T, d Deps) tea.Model {
	t.Helper()
	return send(start(t, d), openShowMsg{frierenID})
}

func TestShowWatchedMarked(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.MarkWatched(frierenID, "Frieren", 28, 1, t0)
	d.Lib.MarkWatched(frierenID, "Frieren", 28, 2, t0)
	m := openShow(t, d)
	v := view(m)
	if !strings.Contains(v, "2 ✓") || strings.Contains(v, "3 ✓") {
		t.Fatalf("episode marks wrong:\n%s", v)
	}
}

func TestShowWatchLater(t *testing.T) {
	d, _ := testDeps(t)
	m := openShow(t, d)
	send(m, key("w"))
	if !d.Lib.InWatchLater(frierenID) {
		t.Fatal("not in watch later")
	}
}

func TestRematchClears(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.Matches[frierenID] = library.Match{Query: "Sousou no Frieren", Index: 1}
	m := openShow(t, d)
	send(m, key("r"))
	if _, ok := d.Lib.Matches[frierenID]; ok {
		t.Fatal("match not cleared")
	}
}

func TestDubToggleClearsMatch(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.Matches[frierenID] = library.Match{Query: "x", Index: 1}
	m := openShow(t, d)
	m = send(m, key("d"))
	if !d.Lib.Shows[frierenID].Dub {
		t.Fatal("dub not set")
	}
	if _, ok := d.Lib.Matches[frierenID]; ok {
		t.Fatal("match should be cleared: dub results differ")
	}
	mustContain(t, m, "dub")
}
