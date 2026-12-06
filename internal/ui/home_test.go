package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"ani-tv/internal/anilist"
	"ani-tv/internal/library"
)

func homeOf(m any) *home { return m.(*Model).roots[0].(*home) }

func rowTitles(h *home) []string {
	var out []string
	for _, r := range h.rows() {
		out = append(out, r.title)
	}
	return out
}

func TestHomeRowsAndHero(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	mustContain(t, m, "Trending now", "Popular this season", "Trendy Show", "A trendy synopsis.", "▶ Play ep 1", "★ 8.2")
}

func TestHomeSkipsEmptyRows(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	if got := rowTitles(homeOf(m)); !slices.Equal(got, []string{"Trending now", "Popular this season"}) {
		t.Fatalf("rows = %v", got)
	}
	m = send(m, key("down"))
	if homeOf(m).row != 1 {
		t.Fatalf("row = %d", homeOf(m).row)
	}
	mustContain(t, m, "Popular Show")
}

func TestHomeContinueWatchingPlays(t *testing.T) {
	d, fp := testDeps(t)
	d.Lib.MarkWatched(7, "Dandadan", 12, 3, t0)
	d.Lib.Matches[7] = library.Match{Query: "dandadan", Index: 1}
	m := start(t, d)
	mustContain(t, m, "Continue watching", "Dandadan", "▶ Resume ep 4", "ep 4/12")
	send(m, key("enter"))
	if !slices.Equal(fp.played, []string{"dandadan#1#4"}) {
		t.Fatalf("played = %v", fp.played)
	}
}

func TestHomeWatchLaterToast(t *testing.T) {
	d, _ := testDeps(t)
	m := start(t, d)
	m = send(m, key("w"))
	if !d.Lib.InWatchLater(5) {
		t.Fatal("w did not add to My List")
	}
	mustContain(t, m, "Added to My List", "✓ In My List")
	if got := rowTitles(homeOf(m)); got[0] != "My List" {
		t.Fatalf("rows = %v", got)
	}
}

func TestHomeOffline(t *testing.T) {
	d, _ := testDeps(t)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(500) }))
	defer s.Close()
	d.AL = anilist.New(t.TempDir())
	d.AL.Endpoint = s.URL
	m := start(t, d)
	mustContain(t, m, "offline — your lists still work")
}

// AniList answering with another id must not make Home ask again forever.
func TestHeroFetchAnsweredUnderOtherIDStops(t *testing.T) {
	d, _ := testDeps(t)
	m := New(d)
	h := m.roots[0].(*home)
	h.fetching[42] = true
	h.Update(homeMediaMsg{id: 42, media: anilist.Media{ID: 99}})
	if _, known := h.media[42]; !known {
		t.Fatal("details not stored under the requested id")
	}
}

func airingJSON(nextEp int, in time.Duration) string {
	return fmt.Sprintf(`{"data":{"Media":{"id":7,"title":{"romaji":"Dandadan"},"status":"RELEASING","episodes":12,"nextAiringEpisode":{"episode":%d,"airingAt":%d}}}}`,
		nextEp, time.Now().Add(in).Unix())
}

func TestNewEpBadge(t *testing.T) {
	now := time.Now()
	md := func(next int, in time.Duration) anilist.Media {
		var m anilist.Media
		m.NextAiringEpisode = &struct {
			Episode  int   `json:"episode"`
			AiringAt int64 `json:"airingAt"`
		}{next, now.Add(in).Unix()}
		return m
	}
	if n, ok := newEpBadge(md(5, 72*time.Hour), 4, now); !ok || n != 4 {
		t.Fatalf("ep 4 aired 4 days ago, unwatched: got %d %v", n, ok)
	}
	if _, ok := newEpBadge(md(5, 72*time.Hour), 5, now); ok {
		t.Fatal("already watched ep 4: no badge")
	}
	if _, ok := newEpBadge(md(5, -24*time.Hour+7*24*time.Hour-8*24*time.Hour), 4, now); ok {
		t.Fatal("aired over a week ago: no badge")
	}
	if _, ok := newEpBadge(anilist.Media{}, 1, now); ok {
		t.Fatal("finished show: no badge")
	}
}

func TestHomeShowsNewEpBadge(t *testing.T) {
	d, _ := testDeps(t)
	d.AL = fakeAniListShow(t, airingJSON(5, 72*time.Hour))
	d.Lib.MarkWatched(7, "Dandadan", 12, 3, t0)
	m := start(t, d)
	mustContain(t, m, "● New ep 4")
}
