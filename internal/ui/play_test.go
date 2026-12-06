package ui

import (
	tea "charm.land/bubbletea/v2"
	"errors"

	"slices"
	"testing"

	"ani-tv/internal/anicli"
	"ani-tv/internal/library"
)

var frierenPlay = playMsg{
	ID: frierenID, Title: "Frieren: Beyond Journey's End", Total: 28, Ep: 1,
	Titles: []string{"Sousou no Frieren", "Frieren: Beyond Journey's End"},
}

var frierenResults = []anicli.Result{
	{Index: 1, Title: "Frieren: Beyond Journey’s End"},
	{Index: 2, Title: "Frieren: Beyond Journey’s End Season 2"},
}

func TestPlaySavesMatchAndProgress(t *testing.T) {
	d, fp := testDeps(t)
	fp.results = frierenResults
	m := send(start(t, d), frierenPlay)
	if mt := d.Lib.Matches[frierenID]; mt.Index != 1 || mt.Query != "Sousou no Frieren" {
		t.Fatalf("match = %+v", mt)
	}
	if !slices.Equal(fp.played, []string{"Sousou no Frieren#1#1"}) {
		t.Fatalf("played = %v", fp.played)
	}
	if s := d.Lib.Shows[frierenID]; s == nil || s.LastEp != 1 || s.Total != 28 {
		t.Fatalf("show = %+v", s)
	}
	wantNav(t, m, 0)
	mustContain(t, m, "Continue watching", "ep 2")
}

func TestPlayUsesSavedMatch(t *testing.T) {
	d, fp := testDeps(t)
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 2}
	send(start(t, d), frierenPlay)
	if len(fp.searches) != 0 || !slices.Equal(fp.played, []string{"frieren#2#1"}) {
		t.Fatalf("searches=%v played=%v", fp.searches, fp.played)
	}
}

func TestPickerShownWhenUnsure(t *testing.T) {
	d, fp := testDeps(t)
	fp.results = []anicli.Result{{Index: 1, Title: "Blue Lock Episode Nagi"}, {Index: 2, Title: "Blue Lock vs U-20"}}
	p := playMsg{ID: 9, Title: "Blue Lock", Titles: []string{"Blue Lock"}, Ep: 1}
	m := send(start(t, d), p)
	mustContain(t, m, "Which one is it?", "Blue Lock vs U-20")
	if len(fp.played) != 0 {
		t.Fatal("played before user picked")
	}
	m = send(m, key("down"))
	send(m, key("enter"))
	if d.Lib.Matches[9].Index != 2 || !slices.Equal(fp.played, []string{"Blue Lock#2#1"}) {
		t.Fatalf("match=%+v played=%v", d.Lib.Matches[9], fp.played)
	}
}

func TestPlayNoResults(t *testing.T) {
	d, fp := testDeps(t)
	m := send(start(t, d), frierenPlay)
	mustContain(t, m, "No match found", "ani-cli -U")
	if !slices.Equal(fp.searches, []string{"Sousou no Frieren", "Frieren: Beyond Journey's End"}) {
		t.Fatalf("searches = %v (should try romaji then English)", fp.searches)
	}
}

func TestPlayFailureNotMarked(t *testing.T) {
	d, fp := testDeps(t)
	fp.results, fp.fail = frierenResults, true
	m := send(start(t, d), frierenPlay)
	mustContain(t, m, "Playback failed")
	if s := d.Lib.Shows[frierenID]; s != nil && s.LastEp != 0 {
		t.Fatal("failed play was marked watched")
	}
}

func TestLastLineStripsANSI(t *testing.T) {
	if got := lastLine("Checking...\n\x1b[2K\r\x1b[1;31mEpisode not released!\x1b[0m\n\n"); got != "Episode not released!" {
		t.Fatalf("got %q", got)
	}
}

func TestCompletedShowPlaysLastEpisodeNotBeyond(t *testing.T) {
	d, fp := testDeps(t)
	d.Lib.MarkWatched(frierenID, "Frieren", 28, 28, t0)
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	m := openShow(t, d)
	m = send(m, key("enter"))
	send(m, key("p")) // after playback returns to show page
	if !slices.Equal(fp.played, []string{"frieren#1#28", "frieren#1#28"}) {
		t.Fatalf("played = %v", fp.played)
	}
}

func TestCancelledFindIsIgnored(t *testing.T) {
	d, fp := testDeps(t)
	fp.results = frierenResults
	var m tea.Model = start(t, d)
	m, cmd := m.Update(frierenPlay) // "Finding…" shown, search not yet returned
	m = send(m, key("esc"))         // user cancels
	m = send(m, openShowMsg{5})     // and opens another show
	m = send(m, cmd())              // late search result arrives
	if len(fp.played) != 0 {
		t.Fatalf("played after cancel: %v", fp.played)
	}
	mustContain(t, m, "esc back") // still on the other show page
}

func TestUpdateAniCliAndRetry(t *testing.T) {
	d, fp := testDeps(t)
	fp.afterUpdate = frierenResults // updating fixes the source
	m := send(start(t, d), frierenPlay)
	mustContain(t, m, "No match found", "u update ani-cli")
	send(m, key("u"))
	if fp.updates != 1 {
		t.Fatalf("updates = %d", fp.updates)
	}
	if len(fp.played) != 1 {
		t.Fatalf("did not retry after updating: played=%v searches=%v", fp.played, fp.searches)
	}
}

func TestUpdateAniCliFails(t *testing.T) {
	d, fp := testDeps(t)
	fp.updateErr = errors.New("exit status 1")
	m := send(start(t, d), frierenPlay)
	m = send(m, key("u"))
	mustContain(t, m, "Couldn't update ani-cli", "patch failed")
}
