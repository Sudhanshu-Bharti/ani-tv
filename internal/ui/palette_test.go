package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

var ctrlK = tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl}

func TestPaletteOffersWhatWorksHere(t *testing.T) {
	d, _ := testDeps(t)
	m := send(start(t, d), ctrlK)
	mustContain(t, m, "Join a watch party", "Settings")
	if strings.Contains(view(m), "Play the next episode") {
		t.Fatal("Home offered a details-page command")
	}
	m = typeText(m, "sett")
	if strings.Contains(view(m), "Join a watch party") {
		t.Fatal("filter kept a row without the typed word")
	}
	m = send(m, key("enter"))
	mustContain(t, m, "Video quality") // the settings dialog
}

func TestPaletteRunsAPageCommand(t *testing.T) {
	d, _ := testDeps(t)
	m := send(openShow(t, d), ctrlK)
	m = send(typeText(m, "remove from"), key("enter"))
	if !d.Lib.InWatchLater(frierenID) {
		t.Fatal("w was not pressed on the details page")
	}
}

func TestPaletteJumpsToAShow(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.MarkWatched(frierenID, "Frieren: Beyond Journey's End", 28, 3, t0)
	m := send(typeText(send(start(t, d), ctrlK), "frieren"), key("enter"))
	mustContain(t, m, "Killing Magic") // its details page
}

func TestPaletteSearchesAniList(t *testing.T) {
	d, _ := testDeps(t)
	m := send(start(t, d), key("/")) // the search box has focus: ctrl+k must not type into it
	m = send(typeText(send(m, ctrlK), "frieren"), key("enter"))
	wantNav(t, m, 1)
	mustContain(t, m, "★ 9.0")
}
