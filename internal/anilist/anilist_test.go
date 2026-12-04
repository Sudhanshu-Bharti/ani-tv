package anilist

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
