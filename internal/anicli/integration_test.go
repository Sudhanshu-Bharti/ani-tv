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
