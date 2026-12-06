package ui

import (
	"fmt"
	"time"

	"ani-tv/internal/anilist"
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

func TestBrowseByGenreAndSeason(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("/"))
	m = send(m, key("esc")) // leave the text box
	m = send(m, key("g"))
	mustContain(t, m, "Genre", "Action", "Popular Show") // browsing: most popular first
	m = send(m, key("y"))
	s, y := anilist.CurrentSeason(time.Now())
	mustContain(t, m, fmt.Sprintf("%s %d", seasonName(s), y))
	m = send(m, key("G"))
	mustContain(t, m, "Any genre")
}
