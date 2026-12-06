package anilist

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const frierenJSON = `{"data":{"Media":{"id":154587,"title":{"romaji":"Sousou no Frieren","english":"Frieren: Beyond Journey's End"},"description":"An elf<br>mage <i>Frieren</i>","episodes":28,"averageScore":90,"genres":["Adventure"],"status":"FINISHED"}}}`
const searchJSON = `{"data":{"Page":{"media":[{"id":154587,"title":{"romaji":"Sousou no Frieren","english":"Frieren: Beyond Journey's End"},"episodes":28}]}}}`

func server(t *testing.T, status int, body string) (*Client, *atomic.Int32, *httptest.Server) {
	t.Helper()
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method != http.MethodPost {
			t.Errorf("method %s", r.Method)
		}
		w.WriteHeader(status)
		w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	c := New(t.TempDir())
	c.Endpoint = s.URL
	return c, &hits, s
}

func TestSearchParses(t *testing.T) {
	c, _, _ := server(t, 200, searchJSON)
	ms, err := c.Search(context.Background(), "frieren")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 1 || ms[0].ID != 154587 || ms[0].Title.Romaji != "Sousou no Frieren" || ms[0].Episodes != 28 {
		t.Fatalf("got %+v", ms)
	}
	if ms[0].Name() != "Frieren: Beyond Journey's End" {
		t.Fatalf("Name() = %q", ms[0].Name())
	}
}

func TestCacheHit(t *testing.T) {
	c, hits, _ := server(t, 200, frierenJSON)
	for range 2 {
		if _, err := c.Get(context.Background(), 1); err != nil {
			t.Fatal(err)
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d", hits.Load())
	}
}

func TestStaleCacheOnError(t *testing.T) {
	c, _, s := server(t, 200, frierenJSON)
	if _, err := c.Get(context.Background(), 1); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	files, _ := filepath.Glob(filepath.Join(c.CacheDir, "anilist", "*.json"))
	if len(files) != 1 {
		t.Fatalf("cache files = %v", files)
	}
	os.Chtimes(files[0], old, old)
	s.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(429) })
	m, err := c.Get(context.Background(), 1)
	if err != nil || m.ID != 154587 {
		t.Fatalf("got %+v, %v", m, err)
	}
}

func TestErrorNoCache(t *testing.T) {
	c, _, _ := server(t, 500, "boom")
	if _, err := c.Get(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestStripHTML(t *testing.T) {
	if got := stripHTML("a<br>b <i>c</i>"); got != "a\nb c" {
		t.Fatalf("got %q", got)
	}
}

func TestGetStripsDescription(t *testing.T) {
	c, _, _ := server(t, 200, frierenJSON)
	m, _ := c.Get(context.Background(), 1)
	if m.Description != "An elf\nmage Frieren" {
		t.Fatalf("got %q", m.Description)
	}
}

const artJSON = `{"data":{"Media":{"id":1,"title":{"romaji":"R"},"coverImage":{"large":"L","extraLarge":"XL","color":"#bbf1a1"},"bannerImage":"B","nextAiringEpisode":{"episode":5,"airingAt":1800000000},"streamingEpisodes":[{"title":"Episode 2 - It Didn't Have to Be Magic..."},{"title":"Episode 10 - X"}]}}}`

func TestMediaArtFields(t *testing.T) {
	c, _, _ := server(t, 200, artJSON)
	m, err := c.Get(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if m.CoverImage.Large != "L" || m.CoverImage.ExtraLarge != "XL" || m.CoverImage.Color != "#bbf1a1" || m.BannerImage != "B" {
		t.Fatalf("art = %+v %q", m.CoverImage, m.BannerImage)
	}
	if m.NextAiringEpisode == nil || m.NextAiringEpisode.Episode != 5 || m.NextAiringEpisode.AiringAt != 1800000000 {
		t.Fatalf("next = %+v", m.NextAiringEpisode)
	}
	if m.EpisodeTitle(2) != "It Didn't Have to Be Magic..." || m.EpisodeTitle(1) != "" || m.EpisodeTitle(10) != "X" {
		t.Fatalf("titles: %q %q %q", m.EpisodeTitle(2), m.EpisodeTitle(1), m.EpisodeTitle(10))
	}
}

func TestCurrentSeason(t *testing.T) {
	for _, c := range []struct {
		t    time.Time
		s    string
		year int
	}{
		{time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC), "WINTER", 2027},
		{time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC), "WINTER", 2027},
		{time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), "SPRING", 2026},
		{time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC), "SUMMER", 2026},
		{time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC), "FALL", 2026},
	} {
		if s, y := CurrentSeason(c.t); s != c.s || y != c.year {
			t.Errorf("%v: got %s %d", c.t, s, y)
		}
	}
}

func TestPopularSendsSeason(t *testing.T) {
	var body string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Write([]byte(searchJSON))
	}))
	defer s.Close()
	c := New(t.TempDir())
	c.Endpoint = s.URL
	ms, err := c.Popular(context.Background(), "WINTER", 2027)
	if err != nil || len(ms) != 1 {
		t.Fatalf("%v %v", ms, err)
	}
	if !strings.Contains(body, `"s":"WINTER"`) || !strings.Contains(body, `"y":2027`) || !strings.Contains(body, "POPULARITY_DESC") {
		t.Fatalf("body = %s", body)
	}
}

func ageCache(t *testing.T, c *Client, d time.Duration) {
	t.Helper()
	files, _ := filepath.Glob(filepath.Join(c.CacheDir, "anilist", "*.json"))
	old := time.Now().Add(-d)
	for _, f := range files {
		os.Chtimes(f, old, old)
	}
}

func TestAiringShowRefreshesSooner(t *testing.T) {
	c, hits, _ := server(t, 200, `{"data":{"Media":{"id":1,"title":{"romaji":"A"},"status":"RELEASING","episodes":12}}}`)
	c.Get(context.Background(), 1)
	ageCache(t, c, 4*time.Hour)
	c.Get(context.Background(), 1)
	if hits.Load() != 2 {
		t.Fatalf("airing show served from 4h-old cache: hits=%d", hits.Load())
	}
}

func TestFinishedShowKeepsCache(t *testing.T) {
	c, hits, _ := server(t, 200, `{"data":{"Media":{"id":1,"title":{"romaji":"A"},"status":"FINISHED","episodes":12}}}`)
	c.Get(context.Background(), 1)
	ageCache(t, c, 4*24*time.Hour)
	c.Get(context.Background(), 1)
	if hits.Load() != 1 {
		t.Fatalf("finished show refetched: hits=%d", hits.Load())
	}
}

func TestEpisodeThumb(t *testing.T) {
	c, _, _ := server(t, 200, `{"data":{"Media":{"id":1,"title":{"romaji":"A"},"streamingEpisodes":[{"title":"Episode 2 - Two","thumbnail":"http://x/2.jpg"}]}}}`)
	m, _ := c.Get(context.Background(), 1)
	if m.EpisodeThumb(2) != "http://x/2.jpg" || m.EpisodeThumb(1) != "" {
		t.Fatalf("got %q %q", m.EpisodeThumb(2), m.EpisodeThumb(1))
	}
}

func TestBrowseSendsFilters(t *testing.T) {
	var body string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Write([]byte(searchJSON))
	}))
	defer s.Close()
	c := New(t.TempDir())
	c.Endpoint = s.URL
	if _, err := c.Browse(context.Background(), "", "Action", "WINTER", 2027); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, `"q"`) {
		t.Fatalf("unset title sent (AniList treats null as a filter): %s", body)
	}
	for _, want := range []string{`"g":"Action"`, `"s":"WINTER"`, `"y":2027`, "POPULARITY_DESC"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body %s missing %s", body, want)
		}
	}
	c.Browse(context.Background(), "frieren", "", "", 0)
	for _, want := range []string{`"q":"frieren"`, "SEARCH_MATCH"} {
		if !strings.Contains(body, want) {
			t.Fatalf("body %s missing %s", body, want)
		}
	}
	for _, unset := range []string{`"g"`, `"s"`, `"y"`} {
		if strings.Contains(body, unset) {
			t.Fatalf("unset filter %s sent: %s", unset, body)
		}
	}
}
