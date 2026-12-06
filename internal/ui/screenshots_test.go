package ui

// Screenshots for the README, rendered from the real app with live AniList data:
//
//	ANI_TV_SHOTS=docs/screenshots go test -run TestScreenshots ./internal/ui
//
// Each frame becomes an SVG terminal window. Covers are embedded where the
// app would draw them with Sixel, so they look like they do in Windows Terminal.

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/anilist"
	"ani-tv/internal/img"
	"ani-tv/internal/library"
)

const shotCellW, shotCellH = 9.6, 20.0

func TestScreenshots(t *testing.T) {
	out := os.Getenv("ANI_TV_SHOTS")
	if out == "" {
		t.Skip("set ANI_TV_SHOTS=<dir> to regenerate the README screenshots")
	}
	cache, _ := os.UserCacheDir()
	cache = filepath.Join(cache, "ani-tv")
	lib, err := library.Load(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	lib.Settings.Welcomed = true
	al := anilist.New(cache)
	d := Deps{Lib: lib, AL: al, Ani: &fakePlayer{}, Img: img.NewStore(filepath.Join(cache, "img"))}

	ctx := context.Background()
	pick := func(q string) anilist.Media {
		ms, err := al.Search(ctx, q)
		if err != nil || len(ms) == 0 {
			t.Fatalf("search %q: %v", q, err)
		}
		return ms[0]
	}
	// a believable history: three shows in progress, two saved for later
	now := time.Now()
	for i, w := range []struct {
		q       string
		watched int
	}{{"Frieren", 19}, {"Dandadan", 7}, {"Solo Leveling", 9}, {"Chainsaw Man", 4}, {"Spy x Family", 18}, {"Jujutsu Kaisen", 12}} {
		md := pick(w.q)
		for ep := 1; ep <= w.watched; ep++ {
			lib.MarkWatched(md.ID, md.Name(), md.Episodes, ep, now.Add(-time.Duration(i*30+w.watched-ep)*time.Hour))
		}
		lib.SetArt(md.ID, md.CoverImage.Large, md.CoverImage.Color)
	}
	for _, q := range []string{"Vinland Saga", "Mushishi"} {
		md := pick(q)
		lib.ToggleWatchLater(md.ID, md.Name())
		lib.SetArt(md.ID, md.CoverImage.Large, md.CoverImage.Color)
	}
	frieren := pick("Frieren")

	m := New(d)
	m.gfx.mode = "sixel"
	var tm tea.Model = m
	tm = send(tm, tea.WindowSizeMsg{Width: 132, Height: 54})
	tm = send(tm, m.Init()())

	if err := os.MkdirAll(out, 0o755); err != nil {
		t.Fatal(err)
	}
	shot := func(name string) {
		tm = send(tm, imgLoadedMsg{}) // re-render now that covers are cached
		svg := frameSVG(m)
		if err := os.WriteFile(filepath.Join(out, name+".svg"), []byte(svg), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	shot("home")
	tm = send(tm, openShowMsg{frieren.ID})
	tm = send(tm, key("down"))
	shot("details")
	tm = send(tm, key("esc"))
	tm = send(tm, key("2"))
	tm = send(tm, tea.WindowSizeMsg{Width: 132, Height: 44})
	tm = typeText(tm, "attack on titan")
	tm = send(tm, key("enter"))
	shot("search")
	tm = send(tm, key("3"))
	tm = send(tm, tea.WindowSizeMsg{Width: 132, Height: 26})
	shot("mylist")

	// demo.svg: the same app, one window size, frames played in a loop
	var frames []string
	var W, H float64
	frame := func() {
		tm = send(tm, imgLoadedMsg{})
		var body string
		body, W, H = frameBody(m)
		frames = append(frames, body)
	}
	tm = send(tm, tea.WindowSizeMsg{Width: 132, Height: 44})
	tm = send(tm, key("1"))
	frame() // Home
	tm = send(tm, key("right"))
	tm = send(tm, key("right"))
	frame() // the featured show follows the highlight
	tm = send(tm, openShowMsg{frieren.ID})
	frame() // details: banner, episodes, thumbnail
	tm = send(tm, key("esc"))
	tm = send(tm, key("2"))
	frame() // search results from earlier
	tm = send(tm, key("esc"))
	tm = send(tm, key("g"))
	frame() // browse by genre
	tm = send(tm, key("3"))
	frame() // My List
	svg := windowSVG(W, H, demoCSS(len(frames), 3), frames...)
	if err := os.WriteFile(filepath.Join(out, "demo.svg"), []byte(svg), 0o644); err != nil {
		t.Fatal(err)
	}
}

// frameSVG draws the current frame as a terminal window.
func frameSVG(m *Model) string {
	body, W, H := frameBody(m)
	return windowSVG(W, H, "", body)
}

// windowSVG wraps frame bodies in a terminal window; css animates them (demo).
func windowSVG(W, H float64, css string, bodies ...string) string {
	const pad, bar = 18.0, 34.0
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f">`,
		W+2*pad, H+2*pad+bar, W+2*pad, H+2*pad+bar)
	b.WriteString(`<defs><filter id="s" x="-5%" y="-5%" width="110%" height="115%"><feDropShadow dx="0" dy="8" stdDeviation="10" flood-opacity=".35"/></filter></defs>`)
	b.WriteString(`<style>text{font-family:"JetBrains Mono","Cascadia Mono",Menlo,Consolas,monospace;font-size:16px;white-space:pre;dominant-baseline:central}</style>`)
	fmt.Fprintf(&b, `<rect x="6" y="6" width="%.0f" height="%.0f" rx="12" fill="#14141C" filter="url(#s)"/>`, W+2*pad-12, H+2*pad+bar-12)
	for i, c := range []string{"#FF5F57", "#FEBC2E", "#28C840"} {
		fmt.Fprintf(&b, `<circle cx="%d" cy="26" r="6" fill="%s"/>`, 30+i*20, c)
	}
	fmt.Fprintf(&b, `<text x="%.0f" y="26" fill="#7D7D8A" text-anchor="middle" style="font-size:13px">ani-tv</text>`, (W+2*pad)/2)
	if css != "" {
		b.WriteString("<style>" + css + "</style>")
	}
	fmt.Fprintf(&b, `<g transform="translate(%.0f %.0f)">`, pad, pad+bar-6)
	for i, body := range bodies {
		if len(bodies) > 1 { // opaque backdrop: a frame must fully cover the last one
			fmt.Fprintf(&b, `<g class="f f%d"><rect x="-4" y="-4" width="%.0f" height="%.0f" fill="#14141C"/>%s</g>`, i, W+8, H+8, body)
		} else {
			b.WriteString(body)
		}
	}
	b.WriteString(`</g></svg>`)
	return b.String()
}

// frameBody draws one frame's cells and covers; returns it with its pixel size.
func frameBody(m *Model) (string, float64, float64) {
	frame := m.render()
	ps := m.gfx.findPlacements(frame)
	lines := strings.Split(frame, "\n")
	W, H := float64(m.w)*shotCellW, float64(len(lines))*shotCellH
	var b strings.Builder
	hex := func(c color.Color, def string) string {
		if c == nil {
			return def
		}
		r, g, bl, _ := c.RGBA()
		return fmt.Sprintf("#%02X%02X%02X", r>>8, g>>8, bl>>8)
	}
	for y, l := range lines {
		ls := uv.NewStyledString(l).Lines(ansi.GraphemeWidth)
		if len(ls) == 0 {
			continue
		}
		x := 0
		for _, c := range ls[0] {
			if c.Width == 0 {
				continue
			}
			fg, bg := hex(c.Style.Fg, "#E8E8F0"), hex(c.Style.Bg, "")
			if c.Style.Attrs&uv.AttrReverse != 0 {
				fg, bg = hex(c.Style.Bg, "#14141C"), hex(c.Style.Fg, "#E8E8F0")
			}
			px, py, cw := float64(x)*shotCellW, float64(y)*shotCellH, float64(c.Width)*shotCellW
			switch {
			case c.Content == "▀": // half-block pixel pair: draw it exactly
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="10" fill="%s"/>`, px, py, cw+.3, fg)
				if bg != "" {
					fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="10" fill="%s"/>`, px, py+10, cw+.3, bg)
				}
			default:
				if bg != "" {
					fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.0f" fill="%s"/>`, px, py, cw+.3, shotCellH, bg)
				}
				if s := strings.TrimSpace(c.Content); s != "" && s != sixelMark {
					weight := ""
					if c.Style.Attrs&uv.AttrBold != 0 {
						weight = ` font-weight="bold"`
					}
					fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="%s"%s>%s</text>`, px, py+shotCellH/2, fg, weight, html.EscapeString(c.Content))
				}
			}
			x += c.Width
		}
	}
	for _, p := range ps { // the covers the app paints with Sixel
		src, ok := m.d.Img.Image(p.url)
		if !ok {
			continue
		}
		w, h := float64(p.cols)*shotCellW, float64(p.rows)*shotCellH
		var jb bytes.Buffer
		jpeg.Encode(&jb, img.Scale(src, int(w*2), int(h*2), true), &jpeg.Options{Quality: 85})
		fmt.Fprintf(&b, `<image x="%.1f" y="%.1f" width="%.1f" height="%.1f" preserveAspectRatio="xMidYMid slice" href="data:image/jpeg;base64,%s"/>`,
			float64(p.x)*shotCellW, float64(p.y)*shotCellH, w, h, base64.StdEncoding.EncodeToString(jb.Bytes()))
	}
	return b.String(), W, H
}

// demoCSS shows each of n frames for secs seconds, then the next, forever.
func demoCSS(n int, secs float64) string {
	total, share := secs*float64(n), 100/float64(n)
	// step-end: hard cuts, so two frames are never visible at once
	css := fmt.Sprintf(`.f{opacity:0;animation:show %.0fs step-end infinite}@keyframes show{0%%{opacity:1}%.4f%%{opacity:0}100%%{opacity:0}}`,
		total, share)
	for i := range n {
		css += fmt.Sprintf(`.f%d{animation-delay:%.1fs}`, i, float64(i)*secs)
	}
	return css
}
