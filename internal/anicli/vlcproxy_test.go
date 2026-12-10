package anicli

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyAddsHeadersAndRewritesPlaylists(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Referer") != "https://r/" || r.Header.Get("Origin") != "https://o" {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case "/hls/index.m3u8":
			io.WriteString(w, "#EXTM3U\n#EXT-X-KEY:METHOD=AES-128,URI=\"key.bin\"\nseg-1.jpg\nhttps://cdn.example/seg-2.txt\n")
		case "/hls/seg-1.jpg":
			io.WriteString(w, "VIDEO")
		}
	}))
	defer up.Close()
	p, err := startProxy()
	if err != nil {
		t.Fatal(err)
	}
	tok := p.add(link{referer: "https://r/", origin: "https://o"})
	fetch := func(u string) (int, string) {
		res, err := http.Get(u)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	_, pl := fetch(p.url(tok, "video", up.URL+"/hls/index.m3u8"))
	lines := strings.Split(pl, "\n")
	if want := `URI="` + p.url(tok, "s", up.URL+"/hls/key.bin") + `"`; !strings.Contains(lines[1], want) {
		t.Fatalf("key not rewritten: %q", lines[1])
	}
	if lines[2] != p.url(tok, "s", up.URL+"/hls/seg-1.jpg") || lines[3] != p.url(tok, "s", "https://cdn.example/seg-2.txt") {
		t.Fatalf("segments not rewritten:\n%s", pl)
	}
	if code, body := fetch(lines[2]); code != 200 || body != "VIDEO" {
		t.Fatalf("segment through proxy: %d %q", code, body)
	}
	if code, _ := fetch(p.url("wrong", "s", up.URL+"/hls/seg-1.jpg")); code != http.StatusNotFound {
		t.Fatalf("unknown token served: %d", code)
	}
	if code, _ := fetch(p.url(tok, "s", "file:///etc/passwd")); code != http.StatusNotFound {
		t.Fatalf("non-http target served: %d", code)
	}
}
