package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestSearchGrid(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("/"))
	m = typeText(m, "frieren")
	m = send(m, key("enter"))
	mustContain(t, m, "Frieren", "★ 9.0", "╭") // ╭: focused poster card
	m = send(m, key("enter"))
	mustContain(t, m, "Killing Magic")
}

func TestSearchUpReturnsToInput(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("/"))
	m = typeText(m, "frieren")
	m = send(m, key("enter"))
	m = send(m, key("up"))
	m = typeText(m, "x")
	mustContain(t, m, "frierenx")
}

func TestTabWorksWhileTyping(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("/"))
	m = typeText(m, "fri")
	m = send(m, key("tab"))
	wantNav(t, m, 2)
	m = send(m, key("/"))
	m = send(m, tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	wantNav(t, m, 0)
}
