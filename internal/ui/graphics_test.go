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
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
)

func TestImageModeDetect(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		want string
	}{
		{map[string]string{"WT_SESSION": "x"}, "sixel"},
		{map[string]string{"TERM_PROGRAM": "WezTerm"}, "sixel"},
		{map[string]string{"TERM_PROGRAM": "iTerm.app"}, "sixel"},
		{map[string]string{"TERM": "foot"}, "sixel"},
		{map[string]string{"WT_SESSION": "x", "TMUX": "/tmp/t"}, "blocks"},
		{map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, "blocks"},
		{map[string]string{"WT_SESSION": "x", "ANI_TV_IMAGES": "blocks"}, "blocks"},
		{map[string]string{"ANI_TV_IMAGES": "sixel"}, "sixel"},
	} {
		got := detectImageMode(func(k string) string { return c.env[k] })
		if got != c.want {
			t.Errorf("%v: got %s, want %s", c.env, got, c.want)
		}
	}
}

func TestChangedSpan(t *testing.T) {
	a := "hello world, nice day"
	if _, _, ok := changedSpan(a, a); ok {
		t.Fatal("identical lines reported changed")
	}
	from, to, ok := changedSpan(a, "hellO world, nicE day")
	if !ok || from != 4 || to != 16 {
		t.Fatalf("got %d..%d %v", from, to, ok)
	}
	// style-only change counts: the renderer rewrites it
	from, to, ok = changedSpan("ab", "a\x1b[31mb\x1b[0m")
	if !ok || from != 1 || to != 1 {
		t.Fatalf("style change: %d..%d %v", from, to, ok)
	}
	// longer new line
	if from, to, ok = changedSpan("ab", "abcd"); !ok || from != 2 || to != 3 {
		t.Fatalf("growth: %d..%d %v", from, to, ok)
	}
}

func TestFindPlacements(t *testing.T) {
	g := newGraphics(func(string) string { return "" })
	g.mode = "sixel"
	g.order = []imgSlot{{url: "a", cols: 3, rows: 2}, {url: "b", cols: 3, rows: 2}}
	art := func() string { return sixelMark + nbsp + nbsp + "\n" + strings.Repeat(nbsp, 3) }
	frame := "header\n  " + strings.Replace(art(), "\n", "\n  ", 1) + "\n" + "x" + strings.Replace(art(), "\n", "\nx", 1)
	ps := g.findPlacements(frame)
	if len(ps) != 2 || ps[0].x != 2 || ps[0].y != 1 || ps[1].x != 1 || ps[1].y != 3 || ps[1].url != "b" {
		t.Fatalf("got %+v", ps)
	}
}

func TestRepaintOnlyErased(t *testing.T) {
	g := newGraphics(func(string) string { return "" })
	g.mode = "sixel"
	line := func(s string) string { return s + strings.Repeat(" ", 40-len(s)) }
	old := strings.Join([]string{line("top"), line(""), line(""), line("")}, "\n")
	a := placement{url: "a", x: 0, y: 1, cols: 10, rows: 2}
	b := placement{url: "b", x: 20, y: 1, cols: 10, rows: 2}
	g.prevFrame, g.prev = old, []placement{a, b}

	// change only right of b on an image line → nothing to repaint
	next := strings.Join([]string{line("top"), line("")[:35] + "xxxxx", line(""), line("")}, "\n")
	if got := g.needPaint(next, []placement{a, b}); len(got) != 0 {
		t.Fatalf("repainted %+v", got)
	}
	// change between a and b on line 2 → span 12..15 touches neither
	next = strings.Join([]string{line("top"), line(""), line("")[:12] + "yyyy" + line("")[16:], line("")}, "\n")
	if got := g.needPaint(next, []placement{a, b}); len(got) != 0 {
		t.Fatalf("repainted %+v", got)
	}
	// change at col 5 and col 25 on line 1 → renderer rewrites 5..25 → both erased
	l := []byte(line(""))
	l[5], l[25] = 'z', 'z'
	next = strings.Join([]string{line("top"), string(l), line(""), line("")}, "\n")
	if got := g.needPaint(next, []placement{a, b}); len(got) != 2 {
		t.Fatalf("want both, got %+v", got)
	}
	// moved image is always painted (after the previous paint landed)
	clear(g.dirty)
	g.prevFrame = next
	moved := b
	moved.x = 21
	if got := g.needPaint(next, []placement{a, moved}); len(got) != 1 || got[0].x != 21 {
		t.Fatalf("got %+v", got)
	}
}

func TestFocusKeepsArtLinesIdentical(t *testing.T) {
	m := testModel(t)
	m.gfx.mode = "sixel"
	m.gfx.ready = func(string) bool { return true }
	c := card{URL: "http://x/cover.jpg", Title: "Frieren", Sub: "★ 9.0"}
	off := strings.Split(m.posterCard(c, false), "\n")
	on := strings.Split(m.posterCard(c, true), "\n")
	for i := 1; i <= artH; i++ { // line 0 is the top frame; art follows
		if off[i] != on[i] {
			t.Fatalf("art line %d differs:\n%q\n%q", i, off[i], on[i])
		}
	}
	if off[0] == on[0] {
		t.Fatal("focus not visible on the frame line")
	}
}

func TestCellSizeEventUpdatesSize(t *testing.T) {
	m := testModel(t)
	send(m, uv.CellSizeEvent{Width: 9, Height: 18})
	if m.gfx.cellW != 9 || m.gfx.cellH != 18 {
		t.Fatalf("cell = %dx%d", m.gfx.cellW, m.gfx.cellH)
	}
}

func TestMovingFocusRepaintsNothing(t *testing.T) {
	d, _ := testDeps(t)
	for i := 1; i <= 6; i++ {
		d.Lib.MarkWatched(i, "Show", 12, 1, t0)
		d.Lib.SetArt(i, "http://x/"+string(rune('a'+i))+".jpg", "")
	}
	m := New(d)
	m.gfx.mode = "sixel"
	m.gfx.ready = func(string) bool { return true }
	var tm tea.Model = m
	tm = send(tm, tea.WindowSizeMsg{Width: 120, Height: 40})
	tm = send(tm, key("3")) // My List: 6 posters in a grid
	if len(m.gfx.prev) != 6 {
		t.Fatalf("placements = %d", len(m.gfx.prev))
	}
	clear(m.gfx.pending) // pretend the first paint landed
	clear(m.gfx.dirty)
	tm = send(tm, key("right"))
	tm = send(tm, key("right"))
	if len(m.gfx.pending) != 0 {
		t.Fatalf("focus move scheduled repaints: %v", m.gfx.pending)
	}
	send(tm, key("down")) // nothing below: still no repaint
	if len(m.gfx.pending) != 0 {
		t.Fatalf("repaints: %v", m.gfx.pending)
	}
}

// Two updates before one screen flush: the renderer rewrites the combined
// span 5..30, erasing an image at 10..19 that neither update touched alone.
func TestCoalescedFramesWidenSpan(t *testing.T) {
	g := newGraphics(func(string) string { return "" })
	g.mode = "sixel"
	blank := strings.Repeat(" ", 40)
	img := placement{url: "a", x: 10, y: 0, cols: 10, rows: 1}
	g.prevFrame, g.prev = blank, []placement{img}
	f1 := blank[:5] + "x" + blank[6:]
	if got := g.needPaint(f1, []placement{img}); len(got) != 0 {
		t.Fatalf("frame 1 alone should not touch the image: %+v", got)
	}
	g.prevFrame = f1
	f2 := f1[:30] + "y" + f1[31:]
	if got := g.needPaint(f2, []placement{img}); len(got) != 1 {
		t.Fatalf("coalesced span 5..30 must repaint the image, got %+v", got)
	}
}

// Runs the real paint cycle (timers fire at once) with real decoded images:
// the paint must land and the cycle must go quiet instead of looping.
func TestPaintCycleLands(t *testing.T) {
	var png bytes.Buffer
	im := image.NewRGBA(image.Rect(0, 0, 4, 6))
	for i := range im.Pix {
		im.Pix[i] = 200
	}
	pngenc.Encode(&png, im)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write(png.Bytes()) }))
	defer srv.Close()

	old := tick
	tick = func(_ time.Duration, fn func(time.Time) tea.Msg) tea.Cmd {
		return func() tea.Msg { return fn(time.Now()) }
	}
	defer func() { tick = old }()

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
	m.gfx.mode = "sixel"
	var tm tea.Model = m
	// like send, but bounded, counting paints that actually reach the screen
	landed, steps := 0, 0
	queue := []tea.Msg{tea.WindowSizeMsg{Width: 120, Height: 40}, key("3")}
	for len(queue) > 0 {
		if steps++; steps > 500 {
			t.Fatalf("paint cycle never settles (landed=%d)", landed)
		}
		msg := queue[0]
		queue = queue[1:]
		if b, ok := msg.(tea.BatchMsg); ok {
			for _, c := range b {
				if c != nil {
					queue = append(queue, c())
				}
			}
			continue
		}
		if r, ok := msg.(gfxRawMsg); ok && r.gen == m.gfx.gen && r.seq != "" {
			landed++
		}
		if msg == nil {
			continue
		}
		var cmd tea.Cmd
		tm, cmd = tm.Update(msg)
		if cmd != nil {
			queue = append(queue, cmd())
		}
	}
	if landed == 0 || len(m.gfx.pending) != 0 {
		t.Fatalf("paint never landed: landed=%d pending=%d", landed, len(m.gfx.pending))
	}
}

// A paint already encoding for a screen that's gone must not land on the next
// one: dropping an image moves the cycle on, so that paint is stale.
func TestDroppedImageInvalidatesPaint(t *testing.T) {
	d, _ := testDeps(t)
	m := New(d)
	g := m.gfx
	g.mode = "sixel"
	g.prev = []placement{{url: "poster", x: 0, y: 0, cols: 2, rows: 1}}
	g.prevFrame = sixelMark + nbsp
	before := g.gen
	m.gfxAfterRender("loading…")
	if g.gen == before {
		t.Fatal("frame without the poster kept the old paint cycle")
	}
	if m.gfxRaw(gfxRawMsg{gen: before, seq: "poster pixels", done: []string{"x"}}) != nil {
		t.Fatal("stale paint landed on the new screen")
	}
}
