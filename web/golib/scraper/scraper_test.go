package scraper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
	shows, err := Search(context.Background(), "frieren")
	if err != nil {
		t.Fatal(err)
	}
	if len(shows) == 0 {
		t.Fatal("expected results")
	}
	found := false
	for _, s := range shows {
		if s.AniListID == 154587 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Frieren (154587) in results")
	}
}

func TestEpisodes(t *testing.T) {
	eps, err := Episodes(context.Background(), "frieren", 154587)
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) == 0 {
		t.Fatal("expected episodes")
	}
	if eps[0].Number == 0 {
		t.Fatal("expected non-zero episode number")
	}
}

func TestProxyStore(t *testing.T) {
	store := NewStore()
	stream := Stream{
		URL:     "https://example.com/video/master.m3u8",
		Referer: "https://player.example.com/",
		Origin:  "https://player.example.com",
		HLS:     true,
	}
	token := Register(store, stream)
	if token == "" {
		t.Fatal("expected token")
	}

	got, ok := store.Get(token)
	if !ok {
		t.Fatal("expected to find stream")
	}
	if got.URL != stream.URL {
		t.Fatalf("URL mismatch: %q vs %q", got.URL, stream.URL)
	}

	_, ok = store.Get("invalid")
	if ok {
		t.Fatal("expected invalid token to fail")
	}
}

func TestProxyHandler_expired(t *testing.T) {
	store := NewStore()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/proxy/invalid/master.m3u8", nil)
	ProxyHandler(store, w, r, "invalid", "master.m3u8")
	if w.Code != http.StatusGone {
		t.Fatalf("expected 410, got %d", w.Code)
	}
}

func TestProxyHandler_domain_check(t *testing.T) {
	store := NewStore()
	stream := Stream{
		URL:     "https://allowed.example.com/video.m3u8",
		Referer: "https://player.example.com/",
		Origin:  "https://player.example.com",
		HLS:     true,
	}
	token := Register(store, stream)

	// Try to proxy a segment from a disallowed domain
	encoded := "aHR0cHM6Ly9ldmlsLmNvbS9zdGVhbC50cw==" // base64 of "https://evil.com/steal.ts"
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	ProxyHandler(store, w, r, token, "seg/"+encoded)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "domain not allowed") {
		t.Fatal("expected domain not allowed error")
	}
}
