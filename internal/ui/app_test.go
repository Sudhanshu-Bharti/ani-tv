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

func TestTabSwitchesNav(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	wantNav(t, m, 0)
	m = send(m, key("tab"))
	wantNav(t, m, 1)
	m = send(m, key("esc"))
	m = send(m, key("3"))
	wantNav(t, m, 2)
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
	wantNav(t, m, 1)
	mustContain(t, m, "q1")
}
