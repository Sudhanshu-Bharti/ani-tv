package img

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func solid(w, h int, f func(x, y int) color.RGBA) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			m.SetRGBA(x, y, f(x, y))
		}
	}
	return m
}

func TestHalfBlock2x2(t *testing.T) {
	m := solid(1, 2, func(x, y int) color.RGBA {
		if y == 0 {
			return color.RGBA{255, 0, 0, 255}
		}
		return color.RGBA{0, 0, 255, 255}
	})
	want := "\x1b[38;2;255;0;0m\x1b[48;2;0;0;255m▀\x1b[0m"
	if got := HalfBlock(m, 1, 1, false); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestHalfBlockShape(t *testing.T) {
	m := solid(30, 40, func(x, y int) color.RGBA { return color.RGBA{uint8(x * 8), uint8(y * 6), 90, 255} })
	lines := strings.Split(HalfBlock(m, 14, 10, false), "\n")
	if len(lines) != 10 {
		t.Fatalf("lines = %d", len(lines))
	}
	for i, l := range lines {
		if w := ansi.StringWidth(l); w != 14 {
			t.Fatalf("line %d width %d", i, w)
		}
	}
}

func TestHalfBlockCrop(t *testing.T) {
	// left 40% black, middle 20% grey, right 40% white
	m := solid(100, 10, func(x, y int) color.RGBA {
		switch {
		case x < 40:
			return color.RGBA{0, 0, 0, 255}
		case x < 60:
			return color.RGBA{128, 128, 128, 255}
		}
		return color.RGBA{255, 255, 255, 255}
	})
	// 2×1 cells = 2×2 px target (aspect 1): crop keeps the centre 10×10 → all grey
	got := HalfBlock(m, 2, 1, true)
	if strings.Count(got, "128;128;128") != 4 {
		t.Fatalf("crop did not keep centre: %q", got)
	}
}

func TestPlaceholderShape(t *testing.T) {
	lines := strings.Split(Placeholder(6, 4), "\n")
	if len(lines) != 4 || ansi.StringWidth(lines[0]) != 6 || !strings.Contains(lines[0], "48;2;42;42;53") {
		t.Fatalf("got %q", lines)
	}
}

func pngServer(t *testing.T, body []byte) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write(body)
	}))
	t.Cleanup(s.Close)
	return s, &hits
}

func pngBytes() []byte {
	var b bytes.Buffer
	png.Encode(&b, solid(4, 6, func(x, y int) color.RGBA { return color.RGBA{10, 20, 30, 255} }))
	return b.Bytes()
}

func TestStoreCaches(t *testing.T) {
	s, hits := pngServer(t, pngBytes())
	dir := t.TempDir()
	st := NewStore(dir)
	for range 2 {
		if _, err := st.Load(context.Background(), s.URL+"/a.png"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := NewStore(dir).Load(context.Background(), s.URL+"/a.png"); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d", hits.Load())
	}
}

func TestStoreBadImage(t *testing.T) {
	s, _ := pngServer(t, []byte("not an image"))
	st := NewStore(t.TempDir())
	if _, err := st.Load(context.Background(), s.URL); err == nil {
		t.Fatal("expected decode error")
	}
	if _, ok := st.Render(s.URL, 14, 10, false); ok {
		t.Fatal("render of failed image reported ok")
	}
}

func TestRenderMemo(t *testing.T) {
	s, _ := pngServer(t, pngBytes())
	st := NewStore(t.TempDir())
	if _, ok := st.Render(s.URL, 14, 10, false); ok {
		t.Fatal("render before load reported ok")
	}
	st.Load(context.Background(), s.URL)
	a, ok1 := st.Render(s.URL, 14, 10, false)
	b, ok2 := st.Render(s.URL, 14, 10, false)
	if !ok1 || !ok2 || a != b || !strings.Contains(a, "10;20;30") {
		t.Fatalf("memo failed: %v %v", ok1, ok2)
	}
}

func TestStoreLimitsParallelDownloads(t *testing.T) {
	var cur, peak atomic.Int32
	body := pngBytes()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := cur.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		cur.Add(-1)
		w.Write(body)
	}))
	defer s.Close()
	st := NewStore(t.TempDir())
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			st.Load(context.Background(), fmt.Sprintf("%s/%d.png", s.URL, i))
		}()
	}
	wg.Wait()
	if p := peak.Load(); p > maxDownloads || p < 2 {
		t.Fatalf("peak parallel downloads = %d, want 2..%d", p, maxDownloads)
	}
}
