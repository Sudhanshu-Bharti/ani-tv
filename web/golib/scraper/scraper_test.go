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

func TestProxyHandler_separateAudio(t *testing.T) {
	mux := http.NewServeMux()
	upstream := httptest.NewServer(mux)
	defer upstream.Close()
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("segment")) }))
	defer cdn.Close()
	mux.HandleFunc("/audio.m3u8", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("#EXTM3U\n#EXTINF:4,\n" + cdn.URL + "/a1.ts\n"))
	})

	store := NewStore()
	token := Register(store, Stream{URL: upstream.URL + "/video.m3u8", Audio: upstream.URL + "/audio.m3u8", HLS: true})
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		ProxyHandler(store, w, httptest.NewRequest(http.MethodGet, "/", nil), token, path)
		return w
	}

	master := get("master.m3u8").Body.String()
	if !strings.Contains(master, `AUDIO="audio"`) || !strings.Contains(master, "/api/proxy/"+token+"/audio") {
		t.Fatalf("master playlist does not carry the audio track:\n%s", master)
	}
	lines := strings.Split(strings.TrimSpace(get("audio").Body.String()), "\n")
	seg := strings.TrimPrefix(lines[len(lines)-1], "/api/proxy/"+token+"/")
	if w := get(seg); w.Code != 200 || w.Body.String() != "segment" {
		t.Fatalf("segment on a host the playlist named: got %d %q", w.Code, w.Body.String())
	}
}

func TestToVTT(t *testing.T) {
	got := toVTT("\ufeff1\n00:00:05,172 --> 00:00:07,374\nWell, 1,000 years ago\n")
	want := "WEBVTT\n\n1\n00:00:05.172 --> 00:00:07.374\nWell, 1,000 years ago\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
	if vtt := "WEBVTT\n\n00:05.000 --> 00:06.000\nHi\n"; toVTT(vtt) != vtt {
		t.Fatal("WebVTT must pass through unchanged")
	}
}
