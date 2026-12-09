package ui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/library"
)

func openShow(t *testing.T, d Deps) tea.Model {
	t.Helper()
	return send(start(t, d), openShowMsg{frierenID})
}

func lineWith(t *testing.T, m tea.Model, sub string) string {
	t.Helper()
	for _, l := range strings.Split(view(m), "\n") {
		if strings.Contains(l, sub) {
			return l
		}
	}
	t.Fatalf("no line with %q:\n%s", sub, view(m))
	return ""
}

func TestShowLayout(t *testing.T) {
	d, _ := testDeps(t)
	m := openShow(t, d)
	mustContain(t, m, "FRIEREN: BEYOND JOURNEY'S END", "Sousou no Frieren", "★ 9.0", "An elf mage.",
		"The Journey's End", "Killing Magic", "▶ Play ep 1")
}

func TestShowWatchedMarks(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.MarkWatched(frierenID, "Frieren", 28, 1, t0)
	d.Lib.MarkWatched(frierenID, "Frieren", 28, 2, t0)
	m := openShow(t, d)
	if l := lineWith(t, m, "The Journey's End"); !strings.Contains(l, "✓") {
		t.Fatalf("ep 1 not ticked: %q", l)
	}
	if l := lineWith(t, m, "Killing Magic"); !strings.Contains(l, "▶") || strings.Contains(l, "✓") {
		t.Fatalf("ep 3 should be next: %q", l)
	}
	mustContain(t, m, "▶ Play ep 3")
}

func TestEpisodesWithoutTitles(t *testing.T) {
	d, _ := testDeps(t)
	d.AL = fakeAniListShow(t, `{"data":{"Media":{"id":154587,"title":{"romaji":"Untitled"},"episodes":0}}}`)
	d.Lib.MarkWatched(frierenID, "Untitled", 0, 1, t0)
	d.Lib.MarkWatched(frierenID, "Untitled", 0, 2, t0)
	m := openShow(t, d)
	mustContain(t, m, "Episode 3")
	if strings.Contains(view(m), "Episode 4") {
		t.Fatal("listed an episode past the next one")
	}
}

func TestEpisodeTitlesFromStreamingSite(t *testing.T) {
	d, fp := testDeps(t)
	d.AL = fakeAniListShow(t, `{"data":{"Media":{"id":154587,"title":{"romaji":"Untitled"},"episodes":3}}}`)
	fp.episodes = []anicli.Episode{{Number: 1, Title: "Kicked Out"}, {Number: 2, Title: "A New Party"}}
	m := openShow(t, d)
	mustContain(t, m, "Kicked Out", "A New Party", "Episode 3")

	// AniList's own titles win; the site isn't asked to replace them
	d, fp = testDeps(t)
	fp.episodes = []anicli.Episode{{Number: 1, Title: "Site Title"}}
	m = openShow(t, d)
	mustContain(t, m, "The Journey's End")
	if strings.Contains(view(m), "Site Title") {
		t.Fatal("replaced AniList's titles")
	}

	// AniList stops part way through the season: the site fills in the rest
	d, fp = testDeps(t)
	d.AL = fakeAniListShow(t, `{"data":{"Media":{"id":154587,"title":{"romaji":"Partial"},"episodes":3,"streamingEpisodes":[{"title":"Episode 1 - From AniList"}]}}}`)
	fp.episodes = []anicli.Episode{{Number: 1, Title: "Site One"}, {Number: 2, Title: "Site Two"}, {Number: 3, Title: "Site Three"}}
	m = openShow(t, d)
	mustContain(t, m, "From AniList", "Site Two", "Site Three")
	if strings.Contains(view(m), "Site One") {
		t.Fatal("replaced AniList's title for episode 1")
	}
}

func TestNextAiring(t *testing.T) {
	d, _ := testDeps(t)
	at := time.Now().Add(3*24*time.Hour + 4*time.Hour + 30*time.Minute).Unix()
	d.AL = fakeAniListShow(t, fmt.Sprintf(`{"data":{"Media":{"id":154587,"title":{"romaji":"Airing"},"episodes":12,"status":"RELEASING","nextAiringEpisode":{"episode":5,"airingAt":%d}}}}`, at))
	m := openShow(t, d)
	mustContain(t, m, "Next: ep 5 in 3d 4h")
}

func TestNotYetReleased(t *testing.T) {
	d, fp := testDeps(t)
	at := time.Now().Add(30*24*time.Hour + 20*time.Hour + 30*time.Minute).Unix()
	d.AL = fakeAniListShow(t, fmt.Sprintf(`{"data":{"Media":{"id":154587,"title":{"romaji":"Soon"},"status":"NOT_YET_RELEASED","nextAiringEpisode":{"episode":1,"airingAt":%d}}}}`, at))
	m := openShow(t, d)
	if v := view(m); strings.Contains(v, "Play ep") || strings.Contains(v, "Download ep") || strings.Contains(v, "Watch party") {
		t.Fatalf("offers to play an episode that isn't out:\n%s", v)
	}
	for _, k := range []string{"p", "enter", "D", "P"} {
		m = send(m, key(k))
	}
	if len(fp.played) > 0 || len(fp.searches) > 0 {
		t.Fatalf("looked up an unaired episode: played %v, searched %v", fp.played, fp.searches)
	}
	mustContain(t, m, "Episode 1 airs in 30d 20h")
}

func TestShowWatchLater(t *testing.T) {
	d, _ := testDeps(t)
	m := openShow(t, d)
	m = send(m, key("w"))
	if !d.Lib.InWatchLater(frierenID) {
		t.Fatal("not in watch later")
	}
	mustContain(t, m, "Added to My List")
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

func TestShowEpisodePreview(t *testing.T) {
	d, _ := testDeps(t)
	d.AL = fakeAniListShow(t, `{"data":{"Media":{"id":154587,"title":{"romaji":"Frieren"},"episodes":3,"streamingEpisodes":[{"title":"Episode 1 - The Journey's End","thumbnail":"http://x/t1.jpg"}]}}}`)
	var m tea.Model = New(d)
	m = send(m, tea.WindowSizeMsg{Width: 140, Height: 45})
	m = send(m, openShowMsg{frierenID})
	if !m.(*Model).requested["http://x/t1.jpg"] {
		t.Fatal("focused episode's thumbnail not shown")
	}
	mustContain(t, m, "Ep 1 · The Journey's End")
}

func TestAiringShowCountsAiredEpisodes(t *testing.T) {
	d, _ := testDeps(t)
	at := time.Now().Add(2 * 24 * time.Hour).Unix()
	d.AL = fakeAniListShow(t, fmt.Sprintf(`{"data":{"Media":{"id":154587,"title":{"romaji":"Airing"},"status":"RELEASING","nextAiringEpisode":{"episode":11,"airingAt":%d}}}}`, at))
	m := openShow(t, d)
	mustContain(t, m, "0 of 10 watched")
}

func TestSeasonSwitcher(t *testing.T) {
	d, _ := testDeps(t)
	d.AL = fakeAniListShow(t, `{"data":{"Media":{"id":154587,"title":{"romaji":"Clover"},"episodes":12,"relations":{"edges":[
		{"relationType":"SEQUEL","node":{"id":9,"type":"ANIME","format":"MOVIE","title":{"romaji":"Clover Movie"}}},
		{"relationType":"SEQUEL","node":{"id":8,"type":"ANIME","format":"TV","title":{"romaji":"Clover Season 2"}}},
		{"relationType":"ADAPTATION","node":{"id":7,"type":"MANGA","format":"MANGA","title":{"romaji":"Clover Manga"}}}]}}}}`)
	m := openShow(t, d)
	mustContain(t, m, "Clover Season 2 ▶", "[ ] season")
	if strings.Contains(view(m), "◀") {
		t.Fatal("offers a previous season when there is none")
	}
	m = send(m, key("]"))
	if s, ok := m.(*Model).top().(*show); !ok || s.id != 8 {
		t.Fatalf("] didn't open the next series season: %#v", m.(*Model).top())
	}
	if n := len(m.(*Model).stack); n != 1 {
		t.Fatalf("season switch pushed a screen: stack %d", n)
	}
}
