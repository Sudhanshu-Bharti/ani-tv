package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/library"
)

// clickOn left-clicks the first cell of text on screen.
func clickOn(t *testing.T, m tea.Model, text string) tea.Model {
	t.Helper()
	for y, line := range strings.Split(view(m), "\n") {
		if i := strings.Index(line, text); i >= 0 {
			return send(m, tea.MouseClickMsg{X: ansi.StringWidth(line[:i]), Y: y, Button: tea.MouseLeft})
		}
	}
	t.Fatalf("%q not on screen:\n%s", text, view(m))
	return m
}

func TestClickSettingsRow(t *testing.T) {
	d, _ := testDeps(t)
	m := clickOn(t, send(start(t, d), key("s")), "High contrast")
	if !d.Lib.Settings.HighContrast {
		t.Fatal("click did not change the setting")
	}
	mustContain(t, m, "Settings")
}

func TestClickToJoinAndHostParty(t *testing.T) {
	d, fp := testDeps(t)
	d.CanParty = true
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	m := send(New(d), tea.WindowSizeMsg{Width: 120, Height: 40})
	m = send(m, m.Init()())
	m = clickOn(t, m, "Join party")
	m = typeText(m, "anitv-154587-2-ab12c")
	clickOn(t, m, "Join    Cancel") // the button, not the title
	if len(fp.opts) != 1 || fp.opts[0].Room != "anitv-154587-2-ab12c" {
		t.Fatalf("click Join did not join: %+v", fp.opts)
	}

	m = send(send(New(d), tea.WindowSizeMsg{Width: 120, Height: 40}), openShowMsg{frierenID})
	clickOn(t, m, "Watch party")
	if len(fp.opts) != 2 || !strings.HasPrefix(fp.opts[1].Room, "anitv-154587-") {
		t.Fatalf("click Watch party did not host: %+v", fp.opts)
	}
}

func TestClickCancelClosesJoin(t *testing.T) {
	d, _ := testDeps(t)
	m := clickOn(t, send(start(t, d), key("J")), "Cancel")
	if strings.Contains(view(m), "Join a watch party") {
		t.Fatal("Cancel did not close the dialog")
	}
}
