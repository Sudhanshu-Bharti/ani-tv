package ui

import (
	"bytes"
	"context"
	"fmt"
	"image"
	pngenc "image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestKittyDetect(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"KITTY_WINDOW_ID": "1"}, "kitty"},
		{map[string]string{"TERM": "xterm-kitty"}, "kitty"},
		{map[string]string{"TERM": "xterm-ghostty"}, "kitty"},
		{map[string]string{"TERM_PROGRAM": "ghostty"}, "kitty"},
		{map[string]string{"KITTY_WINDOW_ID": "1", "TMUX": "x"}, "blocks"},
		{map[string]string{"ANI_TV_IMAGES": "kitty"}, "kitty"},
	} {
		if got := detectImageMode(func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("%v: got %s want %s", c.env, got, c.want)
		}
	}
}

// kittyModel: My List with 3 posters whose covers are really loaded.
func kittyModel(t *testing.T) *Model {
	t.Helper()
	var png bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 4, 6))
	for i := range im.Pix {
		im.Pix[i] = 180
	}
	pngenc.Encode(&png, im)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(png.Bytes()) }))
	t.Cleanup(srv.Close)
	d, _ := testDeps(t)
	for i := 1; i <= 3; i++ {
		url := fmt.Sprintf("%s/%d.png", srv.URL, i)
		d.Lib.MarkWatched(i, "Show", 12, 1, t0)
		d.Lib.SetArt(i, url, "")
		if _, err := d.Img.Load(context.Background(), url); err != nil {
			t.Fatal(err)
		}
	}
	m := New(d)
	m.gfx.mode = "kitty"
	var tm tea.Model = m
	tm = send(tm, tea.WindowSizeMsg{Width: 120, Height: 40})
	send(tm, key("3"))
	return m
}

func paintNow(t *testing.T, m *Model) string {
	t.Helper()
	cmd := m.gfxPaint(gfxPaintMsg{gen: m.gfx.gen})
	if cmd == nil {
		return ""
	}
	raw := cmd().(gfxRawMsg)
	m.gfxRaw(raw)
	return raw.seq
}

func TestKittyTransmitsOncePlacesUnderText(t *testing.T) {
	m := kittyModel(t)
	seq := paintNow(t, m)
	if n := strings.Count(seq, "a=t"); n != 3 {
		t.Fatalf("want 3 uploads, got %d", n)
	}
	if n := strings.Count(seq, "a=p"); n != 3 || !strings.Contains(seq, "z=-1") || !strings.Contains(seq, "C=1") {
		t.Fatalf("placements wrong: %q", seq[:min(200, len(seq))])
	}
	if again := paintNow(t, m); again != "" {
		t.Fatalf("nothing changed but painted again: %q", again)
	}
	send(m, key("right")) // focus move: images stay where they are
	if again := paintNow(t, m); again != "" {
		t.Fatal("focus move repainted")
	}
}

func TestKittyDeletesWhenLeaving(t *testing.T) {
	m := kittyModel(t)
	paintNow(t, m)
	send(m, key("1")) // to Home: My List posters gone
	seq := paintNow(t, m)
	if n := strings.Count(seq, "a=d"); n != 3 {
		t.Fatalf("want 3 deletes, got %d: %q", n, seq)
	}
	// Home shows the same covers: row posters reuse the uploads; only the
	// featured cover (a new, bigger size) is uploaded.
	if n := strings.Count(seq, "a=t"); n != 1 {
		t.Fatalf("want 1 upload (hero size), got %d", n)
	}
}
