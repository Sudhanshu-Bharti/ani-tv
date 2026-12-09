package ui

// Sharp cover art via Sixel, drawn on top of Bubble Tea's text frame.
//
// Image areas are rendered as invisible non-blank cells (top-left U+2800,
// the rest NBSP). After every frame we locate those areas, work out which
// images the renderer just erased (it rewrites each changed line from its
// first to its last changed cell), and repaint only those a moment later.

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-sixel"

	"ani-tv/internal/img"
)

const (
	sixelMark = "⠀" // braille blank: invisible, width 1, marks an image's top-left cell
	nbsp      = " " // invisible and non-blank, so the renderer never "clears" over images
)

// detectImageMode picks "sixel" on terminals known to support it, else "blocks".
func detectImageMode(getenv func(string) string) string {
	switch getenv("ANI_TV_IMAGES") {
	case "sixel":
		return "sixel"
	case "kitty":
		return "kitty"
	case "blocks":
		return "blocks"
	}
	if getenv("TMUX") != "" {
		return "blocks" // tmux drops Sixel unless specially configured
	}
	if getenv("KITTY_WINDOW_ID") != "" || getenv("TERM") == "xterm-kitty" ||
		getenv("TERM") == "xterm-ghostty" || getenv("TERM_PROGRAM") == "ghostty" {
		return "kitty"
	}
	term := getenv("TERM")
	switch {
	case getenv("WT_SESSION") != "",
		getenv("TERM_PROGRAM") == "WezTerm",
		getenv("TERM_PROGRAM") == "iTerm.app",
		strings.HasPrefix(term, "foot"),
		strings.HasPrefix(term, "mlterm"):
		return "sixel"
	}
	return "blocks"
}

type imgSlot struct {
	url        string
	cols, rows int
}

type placement struct {
	url        string
	x, y       int
	cols, rows int
}

func (p placement) key() string {
	return fmt.Sprintf("%s@%d,%d,%dx%d", p.url, p.x, p.y, p.cols, p.rows)
}

type graphics struct {
	mode         string
	cellW, cellH int
	ready        func(url string) bool // image decoded and available
	order        []imgSlot             // image areas in render order for the current frame
	prev         []placement
	prevFrame    string
	pending      map[string]placement
	gen          int
	// dirty is, per line, the bounding span of every change since the last
	// paint landed. Several updates can reach one screen flush, and the
	// renderer then rewrites their combined span, not each one separately.
	dirty map[int][2]int
	// kitty: placements to delete, and image ids the terminal already has
	removed map[string]placement
	sent    map[uint32]bool

	mu    sync.Mutex
	cache map[string]string // placement size key → Sixel sequence
}

type gfxPaintMsg struct {
	gen    int
	settle bool // safety repaint after things went quiet; never schedules another
}

type gfxRawMsg struct {
	gen    int
	seq    string
	done   []string // pending keys painted
	settle bool
	// kitty: placements deleted and image ids uploaded by this write
	gone     []string
	uploaded []uint32
}

func newGraphics(getenv func(string) string) *graphics {
	return &graphics{mode: detectImageMode(getenv), cellW: 10, cellH: 20,
		pending: map[string]placement{}, cache: map[string]string{}, dirty: map[int][2]int{},
		removed: map[string]placement{}, sent: map[uint32]bool{}}
}

// slot returns the placeholder for a Sixel image, recording it for this frame.
func (g *graphics) slot(url string, cols, rows int) string {
	g.order = append(g.order, imgSlot{url, cols, rows})
	line := strings.Repeat(nbsp, cols)
	lines := make([]string, rows)
	for i := range lines {
		lines[i] = line
	}
	lines[0] = sixelMark + strings.Repeat(nbsp, cols-1)
	return strings.Join(lines, "\n")
}

// findPlacements maps each marker in frame to the image recorded for it.
func (g *graphics) findPlacements(frame string) []placement {
	var ps []placement
	k := 0
	for y, l := range strings.Split(frame, "\n") {
		plain := ansi.Strip(l)
		for k < len(g.order) {
			i := strings.Index(plain, sixelMark)
			if i < 0 {
				break
			}
			s := g.order[k]
			ps = append(ps, placement{url: s.url, x: ansi.StringWidth(plain[:i]), y: y, cols: s.cols, rows: s.rows})
			k++
			plain = plain[:i] + " " + plain[i+len(sixelMark):]
		}
	}
	return ps
}

func cellsEqual(a, b *uv.Cell) bool {
	if a == nil || b == nil {
		blank := func(c *uv.Cell) bool {
			return c == nil || (c.Content == " " && c.Style.IsZero() && c.Link == uv.Link{})
		}
		return blank(a) && blank(b)
	}
	return a.Content == b.Content && a.Width == b.Width && a.Style.Equal(&b.Style) && a.Link == b.Link
}

func parseLine(s string) uv.Line {
	if s == "" {
		return nil
	}
	ls := uv.NewStyledString(s).Lines(ansi.GraphemeWidth)
	if len(ls) == 0 {
		return nil
	}
	return ls[0]
}

// changedSpan returns the first and last cell that differ between two frame
// lines — the range Bubble Tea's renderer rewrites.
func changedSpan(old, new string) (int, int, bool) {
	if old == new {
		return 0, 0, false
	}
	a, b := parseLine(old), parseLine(new)
	n := max(len(a), len(b))
	at := func(l uv.Line, i int) *uv.Cell {
		if i < len(l) {
			return l.At(i)
		}
		return nil
	}
	from := -1
	for i := range n {
		if !cellsEqual(at(a, i), at(b, i)) {
			from = i
			break
		}
	}
	if from < 0 {
		return 0, 0, false
	}
	to := from
	for i := n - 1; i > from; i-- {
		if !cellsEqual(at(a, i), at(b, i)) {
			to = i
			break
		}
	}
	return from, to, true
}

// needPaint lists images that are new/moved or were erased by changed spans.
func (g *graphics) needPaint(frame string, ps []placement) []placement {
	prevKeys := map[string]bool{}
	for _, p := range g.prev {
		prevKeys[p.key()] = true
	}
	oldLines, newLines := strings.Split(g.prevFrame, "\n"), strings.Split(frame, "\n")
	line := func(ls []string, y int) string {
		if y < len(ls) {
			return ls[y]
		}
		return ""
	}
	// hit: lines this frame changed, widened by earlier changes not yet painted
	// over. Unchanged lines erased nothing new; what they hit before is pending.
	hit := map[int][2]int{}
	for y := range max(len(oldLines), len(newLines)) {
		from, to, ok := changedSpan(line(oldLines, y), line(newLines, y))
		if !ok {
			continue
		}
		if d, seen := g.dirty[y]; seen {
			from, to = min(from, d[0]), max(to, d[1])
		}
		g.dirty[y] = [2]int{from, to}
		hit[y] = g.dirty[y]
	}
	var out []placement
	for _, p := range ps {
		if !prevKeys[p.key()] {
			out = append(out, p)
			continue
		}
		for y := p.y; y < p.y+p.rows; y++ {
			if d, ok := hit[y]; ok && d[0] <= p.x+p.cols-1 && d[1] >= p.x {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// placementsGone reports an image in old that isn't in new at the same place.
func placementsGone(old, new []placement) bool {
	live := map[string]bool{}
	for _, p := range new {
		live[p.key()] = true
	}
	for _, p := range old {
		if !live[p.key()] {
			return true
		}
	}
	return false
}

// afterRender schedules a repaint for images the new frame needs.
func (m *Model) gfxAfterRender(frame string) tea.Cmd {
	g := m.gfx
	if g.mode == "kitty" {
		return m.kittyAfterRender(frame)
	}
	if g.mode != "sixel" {
		return nil
	}
	ps := g.findPlacements(frame)
	g.order = g.order[:0]
	gone := placementsGone(g.prev, ps)
	need := g.needPaint(frame, ps)
	g.prev, g.prevFrame = ps, frame
	live := map[string]bool{}
	for _, p := range ps {
		live[p.key()] = true
	}
	for k := range g.pending {
		if !live[k] {
			delete(g.pending, k)
		}
	}
	for _, p := range need {
		g.pending[p.key()] = p
	}
	// Only a frame that needs new paints, or drops an image, restarts the cycle.
	// Paint/raw messages re-render an unchanged frame; bumping gen for them made
	// every paint stale. A dropped image must bump it: a paint already encoding
	// still holds it, and landing on the next screen it would never be erased.
	if len(need) == 0 && !gone {
		return nil
	}
	g.gen++
	if len(g.pending) == 0 {
		return nil
	}
	gen := g.gen
	// paint after the renderer has flushed this frame (one frame ≈ 16 ms)
	return tick(25*time.Millisecond, func(time.Time) tea.Msg { return gfxPaintMsg{gen: gen} })
}

// paint encodes pending images off the UI goroutine.
func (m *Model) gfxPaint(msg gfxPaintMsg) tea.Cmd {
	g := m.gfx
	gen := msg.gen
	if g.mode == "kitty" {
		if gen != g.gen {
			return nil
		}
		return m.kittyPaint(gen)
	}
	if gen != g.gen {
		return nil
	}
	if msg.settle { // nothing changed since the last paint: paint it all again
		for _, p := range g.prev {
			g.pending[p.key()] = p
		}
	}
	if len(g.pending) == 0 {
		return nil
	}
	var hidden func(placement) bool = func(placement) bool { return false }
	if m.toast != "" { // don't draw over a toast; repaint when it goes away
		tw := lipgloss.Width(toastStyle.Render(m.toast))
		tx, ty, th := m.w-tw-1, 2, 3
		hidden = func(p placement) bool {
			return p.x < tx+tw && p.x+p.cols > tx && p.y < ty+th && p.y+p.rows > ty
		}
	}
	var todo []placement
	for _, p := range g.pending {
		if !hidden(p) {
			todo = append(todo, p)
		}
	}
	store, cw, ch := m.d.Img, g.cellW, g.cellH
	return func() tea.Msg {
		var b strings.Builder
		var done []string
		for _, p := range todo {
			seq := g.encode(store, p, cw, ch)
			if seq == "" {
				continue
			}
			// save cursor, jump to the image cell, draw, restore cursor
			fmt.Fprintf(&b, "\x1b7\x1b[%d;%dH%s\x1b8", p.y+1, p.x+1, seq)
			done = append(done, p.key())
		}
		return gfxRawMsg{gen: gen, seq: b.String(), done: done, settle: msg.settle}
	}
}

func (m *Model) gfxRaw(msg gfxRawMsg) tea.Cmd {
	if m.gfx.mode == "kitty" {
		return m.kittyRaw(msg)
	}
	g := m.gfx
	if msg.gen != g.gen || msg.seq == "" {
		return nil // a newer frame moved things; its own paint follows
	}
	for _, k := range msg.done {
		delete(g.pending, k)
	}
	clear(g.dirty)
	if msg.settle {
		return tea.Raw(msg.seq)
	}
	// Safety net: if the screen stays quiet, paint everything once more. Drawing
	// an image over itself doesn't flicker, and it heals any erase we missed.
	gen := g.gen
	return tea.Batch(tea.Raw(msg.seq),
		tick(300*time.Millisecond, func(time.Time) tea.Msg { return gfxPaintMsg{gen: gen, settle: true} }))
}

func (g *graphics) encode(store *img.Store, p placement, cw, ch int) string {
	key := fmt.Sprintf("%s|%dx%d|%dx%d", p.url, p.cols, p.rows, cw, ch)
	g.mu.Lock()
	s, ok := g.cache[key]
	g.mu.Unlock()
	if ok {
		return s
	}
	src, ok := store.Image(p.url)
	if !ok {
		return ""
	}
	// Sixel draws in 6-pixel bands; round down so the image never spills into the next row
	h := (p.rows * ch) / 6 * 6
	var b bytes.Buffer
	if err := sixel.NewEncoder(&b).Encode(img.Scale(src, p.cols*cw, h, true)); err != nil {
		return ""
	}
	g.mu.Lock()
	g.cache[key] = b.String()
	g.mu.Unlock()
	return b.String()
}

// setCellSize applies the terminal's reported cell size; all images repaint.
func (g *graphics) setCellSize(w, h int) {
	if w <= 0 || h <= 0 || (w == g.cellW && h == g.cellH) {
		return
	}
	g.cellW, g.cellH = w, h
	if g.mode == "kitty" { // image ids include the cell size: drop old placements
		for _, p := range g.prev {
			g.removed[p.key()] = p
		}
	}
	g.prev = nil
}

// cellSizeQuery asks the terminal for its cell size in pixels (reply: CSI 6;h;w t).
func (g *graphics) cellSizeQuery() tea.Cmd {
	if g.mode == "blocks" {
		return nil
	}
	return tea.Raw("\x1b[16t")
}
