package ui

import (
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
