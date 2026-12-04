package ui

// SPIKE (throwaway): sharp Sixel covers on the Search grid only.
// Covers render as blank cells with an invisible marker (U+2800) in the
// top-left cell; after each frame we find the markers and paint Sixel there.

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-sixel"

	"ani-tv/internal/img"
)

const sixelMark = "⠀" // braille blank: renders as a space, width 1

type sixelState struct {
	on        bool
	cellW     int
	cellH     int
	scope     bool     // set while the search grid renders
	urls      []string // art() calls with a marker, in render order
	lastSig   string
	cache     map[string]string // url|w|h → sixel sequence
	painted   bool
	lastFrame string
	gen       int
}

type sixelPaintMsg struct{ gen int }

func newSixelState() *sixelState {
	s := &sixelState{cellW: 10, cellH: 20, cache: map[string]string{}}
	s.on = os.Getenv("WT_SESSION") != "" || os.Getenv("ANI_TV_SIXEL") == "1"
	if os.Getenv("ANI_TV_SIXEL") == "0" {
		s.on = false
	}
	if c := os.Getenv("ANI_TV_CELL"); c != "" {
		fmt.Sscanf(c, "%dx%d", &s.cellW, &s.cellH)
	}
	return s
}

// sixelArt returns a blank block with a marker if this cover should be Sixel.
func (m *Model) sixelArt(url string, cols, rows int) (string, bool) {
	sx := m.sixel
	if sx == nil || !sx.on || !sx.scope || m.modal != nil {
		return "", false
	}
	if _, ok := m.d.Img.Image(url); !ok {
		return "", false
	}
	sx.urls = append(sx.urls, url+"|"+fmt.Sprint(cols)+"|"+fmt.Sprint(rows))
	line := strings.Repeat(" ", cols)
	lines := make([]string, rows)
	for i := range lines {
		lines[i] = line
	}
	lines[0] = sixelMark + strings.Repeat(" ", cols-1)
	return strings.Join(lines, "\n"), true
}

// sixelAfterRender finds markers in frame and schedules a repaint when they moved.
func (m *Model) sixelAfterRender(frame string) tea.Cmd {
	sx := m.sixel
	if sx == nil || !sx.on {
		return nil
	}
	var sig []string
	k := 0
	for y, l := range strings.Split(frame, "\n") {
		plain := ansi.Strip(l)
		for {
			i := strings.Index(plain, sixelMark)
			if i < 0 || k >= len(sx.urls) {
				break
			}
			x := ansi.StringWidth(plain[:i])
			sig = append(sig, fmt.Sprintf("%s@%d,%d", sx.urls[k], x, y))
			k++
			plain = plain[:i] + " " + plain[i+len(sixelMark):]
		}
	}
	sx.urls = sx.urls[:0]
	s := strings.Join(sig, ";")
	moved := s != sx.lastSig
	if !moved && frame == sx.lastFrame {
		return nil
	}
	// any text redraw can erase image cells, so repaint after every changed frame
	sx.lastSig, sx.lastFrame = s, frame
	sx.gen++
	var cmds []tea.Cmd
	if moved && sx.painted {
		cmds = append(cmds, tea.ClearScreen) // wipe images at old positions; text is redrawn
		sx.painted = false
	}
	if s != "" {
		gen := sx.gen
		cmds = append(cmds, tick(40*time.Millisecond, func(time.Time) tea.Msg { return sixelPaintMsg{gen} }))
	}
	return tea.Sequence(cmds...)
}

func (m *Model) sixelPaint(gen int) tea.Cmd {
	sx := m.sixel
	sig := sx.lastSig
	if gen != sx.gen || sig == "" {
		return nil // a newer frame superseded this one
	}
	var out strings.Builder
	for _, item := range strings.Split(sig, ";") {
		var url string
		var cols, rows, x, y int
		at := strings.LastIndex(item, "@")
		parts := strings.Split(item[:at], "|")
		url = strings.Join(parts[:len(parts)-2], "|")
		fmt.Sscanf(parts[len(parts)-2], "%d", &cols)
		fmt.Sscanf(parts[len(parts)-1], "%d", &rows)
		fmt.Sscanf(item[at+1:], "%d,%d", &x, &y)
		seq := sx.encode(m, url, cols, rows)
		if seq == "" {
			continue
		}
		fmt.Fprintf(&out, "\x1b7\x1b[%d;%dH%s\x1b8", y+1, x+1, seq)
	}
	sx.painted = true
	return tea.Raw(out.String())
}

func (sx *sixelState) encode(m *Model, url string, cols, rows int) string {
	key := fmt.Sprintf("%s|%d|%d", url, cols, rows)
	if s, ok := sx.cache[key]; ok {
		return s
	}
	src, ok := m.d.Img.Image(url)
	if !ok {
		return ""
	}
	// stay a little short of the last pixel row so the terminal never scrolls
	scaled := img.Scale(src, cols*sx.cellW, rows*sx.cellH-sx.cellH/2, true)
	var b bytes.Buffer
	if err := sixel.NewEncoder(&b).Encode(scaled); err != nil {
		return ""
	}
	sx.cache[key] = b.String()
	return b.String()
}
