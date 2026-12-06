package updates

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

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		cur, latest string
		want        bool
	}{
		{"0.4.0", "v0.5.0", true},
		{"v0.4.0", "v0.4.1", true},
		{"0.4.0", "v0.4.0", false},
		{"0.10.0", "v0.9.9", false},
		{"0.4.0", "v1.0.0", true},
		{"dev", "v9.9.9", false}, // local builds never nag
		{"0.4.0", "garbage", false},
	} {
		if got := Newer(c.cur, c.latest); got != c.want {
			t.Errorf("Newer(%q,%q) = %v", c.cur, c.latest, got)
		}
	}
}

func TestCommand(t *testing.T) {
	for _, c := range []struct {
		exe, want string
	}{
		{`C:\Users\a\scoop\apps\ani-tv\current\ani-tv.exe`, "scoop update; scoop update ani-tv"},
		{`C:\Users\a\scoop\shims\ani-tv.exe`, "scoop update; scoop update ani-tv"},
		{"/opt/homebrew/Cellar/ani-tv/0.4.0/bin/ani-tv", "brew update && brew upgrade ani-tv"},
		{"/home/linuxbrew/.linuxbrew/bin/ani-tv", "brew update && brew upgrade ani-tv"},
		{`C:\Downloads\ani-tv\ani-tv.exe`, ""},
		{"/home/a/.local/bin/ani-tv", ""},
	} {
		if got := Command(c.exe); got != c.want {
			t.Errorf("Command(%q) = %q, want %q", c.exe, got, c.want)
		}
	}
}

func TestLatestCachesForADay(t *testing.T) {
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte(`{"tag_name":"v0.5.0","name":"v0.5.0"}`))
	}))
	defer s.Close()
	cache := filepath.Join(t.TempDir(), "latest.txt")
	for range 2 {
		tag, err := Latest(context.Background(), s.URL, cache)
		if err != nil || tag != "v0.5.0" {
			t.Fatalf("got %q %v", tag, err)
		}
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1 (cached)", hits.Load())
	}
	old := time.Now().Add(-25 * time.Hour)
	os.Chtimes(cache, old, old)
	Latest(context.Background(), s.URL, cache)
	if hits.Load() != 2 {
		t.Fatalf("stale cache not refreshed: hits = %d", hits.Load())
	}
}

func TestLatestFailsQuietly(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer s.Close()
	if tag, err := Latest(context.Background(), s.URL, filepath.Join(t.TempDir(), "x")); err == nil || tag != "" {
		t.Fatalf("got %q %v", tag, err)
	}
}
