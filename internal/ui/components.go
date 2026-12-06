package ui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/img"
)

// Poster geometry: 14×10 art + 2 caption lines, inside a 1-cell border.
const (
	artW, artH = 14, 10
	cardW      = artW + 2
	cardH      = artH + 2 + 2
	cardGap    = 1
)

type card struct {
	ID         int
	URL, Color string
	Title, Sub string
	Pct        float64 // watched share; > 0 draws a progress bar in the caption
}

// progressBar is a thin watched-progress bar (Bubbles progress, static).
func progressBar(w int, pct float64) string {
	if w < 2 {
		return ""
	}
	p := progress.New(progress.WithWidth(w), progress.WithoutPercentage(),
		progress.WithColors(accent, violet), progress.WithFillCharacters('━', '─'))
	p.EmptyColor = surface
	return p.ViewAs(min(1, pct))
}

// art returns the half-block render of url, or a placeholder while it loads.
// Unrendered urls are remembered so Update can fetch them.
func (m *Model) art(url string, cols, rows int, crop bool) string {
	if g := m.gfx; g.mode != "blocks" && m.modal == nil && url != "" && g.ready(url) {
		return g.slot(url, cols, rows) // dialogs keep half-blocks: Sixel would draw over them
	}
	if url == "" || m.d.Img == nil {
		return img.Placeholder(cols, rows)
	}
	if r, ok := m.d.Img.Render(url, cols, rows, crop); ok {
		return r
	}
	if !m.requested[url] {
		m.want[url] = true
	}
	return img.Placeholder(cols, rows)
}

func fit(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

func (m *Model) posterCard(c card, focused bool) string {
	ac := accentFor(c.Color)
	title := lipgloss.NewStyle().Bold(true)
	if focused {
		title = title.Foreground(ac)
	}
	// Focus shows only on the top/bottom frame lines and the caption: lines that
	// hold cover art must not change, or the renderer erases Sixel images.
	top, bottom := strings.Repeat(" ", cardW), strings.Repeat(" ", cardW)
	if focused {
		edge := lipgloss.NewStyle().Foreground(ac)
		top = edge.Render("╭" + strings.Repeat("─", artW) + "╮")
		bottom = edge.Render("╰" + strings.Repeat("─", artW) + "╯")
	}
	lines := []string{top}
	for _, l := range strings.Split(m.art(c.URL, artW, artH, true), "\n") {
		lines = append(lines, " "+l+" ")
	}
	sub := dimStyle.Render(fit(c.Sub, artW))
	if c.Pct > 0 { // caption lines hold no art, so this redraws safely next to Sixel covers
		label := ansi.Truncate(c.Sub, artW-4, "")
		sub = progressBar(artW-lipgloss.Width(label)-1, c.Pct) + " " + dimStyle.Render(label)
	}
	lines = append(lines,
		" "+title.Render(fit(c.Title, artW))+" ",
		" "+sub+" ",
		bottom)
	return strings.Join(lines, "\n")
}

// slots is how many cards fit across w columns.
func slots(w int) int { return max(1, (w+cardGap)/(cardW+cardGap)) }

func gridCols(w int) int { return slots(w) }

func joinCards(cards []string) string {
	var parts []string
	for i, c := range cards {
		if i > 0 {
			parts = append(parts, strings.Repeat(" ", cardGap))
		}
		parts = append(parts, c)
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, parts...)
}

// rowStrip is a titled horizontal shelf of posters scrolled so cur is visible.
// Its top-left sits at screen-body cell (ox, oy); clicking card i runs onClick(i).
func (m *Model) rowStrip(title string, cards []card, cur int, focused bool, w, ox, oy int, onClick func(int) tea.Cmd) string {
	n := slots(w)
	start := 0
	if cur >= n {
		start = cur - n + 1
	}
	end := min(len(cards), start+n)
	left, right := dimStyle.Render("‹"), dimStyle.Render("›")
	if start > 0 {
		left = selStyle.Render("‹")
	}
	if end < len(cards) {
		right = selStyle.Render("›")
	}
	head, bar := lipgloss.NewStyle().Bold(true), dimStyle
	if focused {
		head, bar = head.Foreground(accent), selStyle
	}
	label := bar.Render("▍") + head.Render(title) + dimStyle.Render(fmt.Sprintf("  %d ", len(cards)))
	line := dimStyle.Render(strings.Repeat("─", max(0, w-lipgloss.Width(label)-4)))
	var rendered []string
	for i := start; i < end; i++ {
		rendered = append(rendered, m.posterCard(cards[i], focused && i == cur))
		m.zone(ox+(i-start)*(cardW+cardGap), oy+1, cardW, cardH, func() tea.Cmd { return onClick(i) })
	}
	return label + line + " " + left + " " + right + "\n" + joinCards(rendered)
}

// grid lays cards out in wrapped rows, scrolled so the row holding cur is visible.
// Its top-left sits at screen-body cell (ox, oy); clicking card i runs onClick(i).
func (m *Model) grid(cards []card, cur int, w, h, ox, oy int, onClick func(int) tea.Cmd) string {
	cols := gridCols(w)
	rows := (len(cards) + cols - 1) / cols
	from, to := window(cur/cols, rows, max(1, h/cardH))
	var lines []string
	for r := from; r < to; r++ {
		var rendered []string
		for i := r * cols; i < min(len(cards), (r+1)*cols); i++ {
			rendered = append(rendered, m.posterCard(cards[i], i == cur))
			m.zone(ox+(i-r*cols)*(cardW+cardGap), oy+(r-from)*cardH, cardW, cardH, func() tea.Cmd { return onClick(i) })
		}
		lines = append(lines, joinCards(rendered))
	}
	return strings.Join(lines, "\n")
}

func button(label string, focused bool, ac color.Color) string {
	st := lipgloss.NewStyle().Padding(0, 1).Bold(true)
	if focused {
		return st.Background(ac).Foreground(lipgloss.Color("#111111")).Render(label)
	}
	return st.Background(surface).Foreground(ac).Render(label)
}

// tabs renders names on one line and an underline under the active one.
func tabs(names []string, cur int) (string, string) {
	var top, under []string
	for i, n := range names {
		cell := " " + n + " "
		w := lipgloss.Width(cell)
		if i == cur {
			top = append(top, pillActive.Render(cell))
			under = append(under, selStyle.Render(strings.Repeat("━", w)))
		} else {
			top = append(top, navIdle.Render(cell))
			under = append(under, strings.Repeat(" ", w))
		}
	}
	return strings.Join(top, " "), strings.Join(under, " ")
}

// gridMove moves cur in a grid of n items laid out cols wide.
func gridMove(ks string, cur, n, cols int) int {
	cols = max(1, cols)
	switch ks {
	case "left", "h":
		cur--
	case "right", "l":
		cur++
	case "up", "k":
		cur -= cols
	case "down", "j":
		if cur+cols < n {
			cur += cols
		}
	}
	return max(0, min(cur, n-1))
}
