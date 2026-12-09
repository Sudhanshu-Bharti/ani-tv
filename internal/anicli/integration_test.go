//go:build integration

package anicli

import (
	"context"
	"strings"
	"testing"
	"time"
)

// Needs ani-cli and network: go test -tags integration ./internal/anicli/
func TestSearchLive(t *testing.T) {
	d, err := NewDriver(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	rs, err := d.Search(ctx, "frieren", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) < 2 || !strings.Contains(rs[0].Title, "Frieren") {
		t.Fatalf("got %+v", rs)
	}
	t.Logf("missing deps: %v", d.CheckDeps())
}

// TestStreamLive finds a playable stream on the real site, sub and dub, as playing does.
// Needs only network. Run it from your own computer before a release: miruro answers
// GitHub's runners with HTTP 403, so it can't run in CI.
func TestStreamLive(t *testing.T) {
	miruroBase = "https://miruro.cx" // other tests point it at a dead address
	for _, dub := range []bool{false, true} {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		l, s, err := resolve(ctx, PlayOpts{Query: "frieren", AniList: 154587, Ep: 3, Dub: dub, Quality: "best"})
		cancel()
		if err != nil || l.url == "" {
			t.Errorf("dub=%v: no stream for %q: %v", dub, s.title, err)
		}
	}
}
