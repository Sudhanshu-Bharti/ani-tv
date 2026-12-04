// Package ui is the Bubble Tea front end: a website-like nav bar over a stack of screens.
package ui

import (
	"context"
	"os"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
	"ani-tv/internal/img"
	"ani-tv/internal/library"
)

// player is the part of anicli.Driver the UI uses; tests substitute a fake.
type player interface {
	Search(ctx context.Context, q string, dub bool) ([]anicli.Result, error)
	PlayCmd(q string, idx, ep int, dub bool, quality string) *exec.Cmd
}

type Deps struct {
	Lib     *library.Library
	AL      *anilist.Client
	Ani     player
	Missing []string
	Img     *img.Store
}

// screen is one page. Pages receive every non-key message so async results
// reach whoever asked; each page ignores messages that are not its own.
type screen interface {
	Update(tea.Msg) (screen, tea.Cmd)
	View(w, h int) string
	Hints() string
}

// capturer is implemented by screens that are taking text input, so global
// single-letter shortcuts must not fire.
type capturer interface{ Capturing() bool }

type openShowMsg struct{ ID int }

type playMsg struct {
	ID     int
	Title  string   // display title
	Titles []string // ani-cli search order: romaji, then English
	Total  int      // 0 = unknown
	Ep     int
}

type playDoneMsg struct {
	ID  int
	Ep  int
	Err error
	p   playMsg
}

// popMsg closes the top pushed screen.
type popMsg struct{}

var navNames = []string{"Home", "Search", "My List"}

type Model struct {
	d       Deps
	w, h    int
	nav     int
	roots   []screen
	stack   []screen // pages opened on top of the current nav root
	status  string   // last error worth showing (e.g. save failed)
	pending overlay  // "Finding…" dialog awaiting ani-cli results

	modal     overlay
	toast     string
	toastSeq  int
	want      map[string]bool // cover urls seen in the last render, not yet requested
	requested map[string]bool
	gfx       *graphics
}

func New(d Deps) *Model {
	m := &Model{d: d, want: map[string]bool{}, requested: map[string]bool{}, gfx: newGraphics(os.Getenv)}
	m.gfx.ready = func(url string) bool {
		if d.Img == nil {
			return false
		}
		_, ok := d.Img.Image(url)
		return ok
	}
	m.roots = []screen{newHome(m), newSearch(m), newMyList(m)}
	return m
}

func (m *Model) Init() tea.Cmd {
	if len(m.d.Missing) > 0 {
		return nil
	}
	return tea.Batch(loadTrending(m.d.AL), loadPopular(m.d.AL), m.gfx.cellSizeQuery())
}

func (m *Model) save() {
	if err := m.d.Lib.Save(); err != nil {
		m.status = "Could not save library: " + err.Error()
	}
}

func (m *Model) dubFor(id int) bool {
	if s := m.d.Lib.Shows[id]; s != nil {
		return s.Dub
	}
	return m.d.Lib.Settings.Dub
}

func (m *Model) top() screen {
	if n := len(m.stack); n > 0 {
		return m.stack[n-1]
	}
	return m.roots[m.nav]
}

func (m *Model) setTop(s screen) {
	if n := len(m.stack); n > 0 {
		m.stack[n-1] = s
	} else {
		m.roots[m.nav] = s
	}
}

func (m *Model) push(s screen) { m.stack = append(m.stack, s) }

func (m *Model) switchNav(i int) tea.Cmd {
	m.stack = nil
	m.nav = i
	if r, ok := m.roots[i].(interface{ focus() tea.Cmd }); ok {
		return r.focus()
	}
	return nil
}

// Update handles msg, then renders once to discover covers the new frame
// needs and starts loading them (View can't return commands).
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	if len(m.d.Missing) > 0 || m.d.Img == nil {
		return m, cmd
	}
	frame := m.render()
	cmds := []tea.Cmd{cmd, m.gfxAfterRender(frame)}
	for url := range m.want {
		m.requested[url] = true
		cmds = append(cmds, m.loadImg(url))
	}
	clear(m.want)
	return m, tea.Batch(cmds...)
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case toastExpireMsg:
		if msg.seq == m.toastSeq {
			m.toast = ""
		}
		return nil
	case gfxPaintMsg:
		return m.gfxPaint(msg)
	case gfxRawMsg:
		return m.gfxRaw(msg)
	case uv.CellSizeEvent:
		m.gfx.setCellSize(msg.Width, msg.Height)
		return nil
	case imgLoadedMsg:
		return nil // re-render picks the image up
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m.gfx.cellSizeQuery() // font size may have changed too
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case popMsg:
		if len(m.stack) > 0 {
			m.stack = m.stack[:len(m.stack)-1]
		}
		return nil
	case openShowMsg:
		s, cmd := newShow(m, msg.ID)
		m.push(s)
		return cmd
	case playMsg:
		return m.startPlay(msg)
	case findMsg, pickedMsg, playDoneMsg:
		return m.handlePlay(msg)
	}
	// broadcast async results to every live screen
	var cmds []tea.Cmd
	for i, r := range m.roots {
		var c tea.Cmd
		m.roots[i], c = r.Update(msg)
		cmds = append(cmds, c)
	}
	for i, s := range m.stack {
		var c tea.Cmd
		m.stack[i], c = s.Update(msg)
		cmds = append(cmds, c)
	}
	if m.modal != nil {
		var c tea.Cmd
		m.modal, c = m.modal.Update(msg)
		cmds = append(cmds, c)
	}
	return tea.Batch(cmds...)
}

func (m *Model) handleKey(k tea.KeyPressMsg) tea.Cmd {
	ks := k.String()
	if ks == "ctrl+c" {
		return tea.Quit
	}
	if len(m.d.Missing) > 0 {
		if ks == "q" || ks == "esc" {
			return tea.Quit
		}
		return nil
	}
	if m.modal != nil {
		var cmd tea.Cmd
		m.modal, cmd = m.modal.Update(k)
		return cmd
	}
	// Tab never types anything, so it switches tabs even while the search box has focus.
	switch ks {
	case "tab":
		return m.switchNav((m.nav + 1) % len(navNames))
	case "shift+tab":
		return m.switchNav((m.nav + len(navNames) - 1) % len(navNames))
	}
	capturing := false
	if c, ok := m.top().(capturer); ok {
		capturing = c.Capturing()
	}
	if !capturing {
		switch ks {
		case "q":
			return tea.Quit
		case "1", "2", "3":
			return m.switchNav(int(ks[0] - '1'))
		case "/":
			return m.switchNav(1)
		case "?":
			m.modal = helpModal{}
			return nil
		case "s":
			m.modal = &settingsModal{m: m}
			return nil
		case "esc":
			if len(m.stack) > 0 {
				m.stack = m.stack[:len(m.stack)-1]
				return nil
			}
		}
	}
	s, cmd := m.top().Update(k)
	m.setTop(s)
	return cmd
}

func (m *Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	v.WindowTitle = "ani-tv"
	return v
}

const minW, minH = 80, 24

func (m *Model) render() string {
	m.gfx.order = m.gfx.order[:0]
	w, h := m.w, m.h
	if len(m.d.Missing) > 0 {
		return setupView(m.d.Missing, max(w, 40))
	}
	if w < minW || h < minH {
		return lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center,
			dimStyle.Render("Make the window bigger (80×24)"))
	}
	names, under := tabs(navNames, m.nav)
	left := logoStyle.Render(" ani-tv") + "   "
	mode := "sub"
	if m.d.Lib.Settings.Dub {
		mode = "dub"
	}
	right := dimStyle.Render(mode+" · "+m.d.Lib.Settings.Quality+"   ? help") + " "
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(names)-lipgloss.Width(right))
	header := left + names + strings.Repeat(" ", gap) + right
	underline := strings.Repeat(" ", lipgloss.Width(left)) + under
	underline += dimStyle.Render(strings.Repeat("─", max(0, w-lipgloss.Width(underline))))

	hints := m.top().Hints()
	if m.modal != nil {
		hints = m.modal.Hints()
	}
	footer := " " + dimStyle.Render(ansi.Truncate(hints, w-2, "…"))
	if m.status != "" {
		footer = " " + errStyle.Render(m.status) + "\n" + footer
	}
	bodyH := h - 3 - strings.Count(footer, "\n")
	body := m.top().View(w, bodyH)
	body = lipgloss.NewStyle().Width(w).MaxWidth(w).Height(bodyH).MaxHeight(bodyH).Render(body)
	return m.compose(strings.Join([]string{header, underline, body, footer}, "\n"), w, h)
}

// listMove applies up/down keys to a cursor over n items.
func listMove(ks string, cur, n int) int {
	switch ks {
	case "up", "k":
		cur--
	case "down", "j":
		cur++
	}
	return max(0, min(cur, n-1))
}

// window returns the [from,to) slice of n rows to show so cur stays visible.
func window(cur, n, height int) (int, int) {
	if height <= 0 || n <= height {
		return 0, n
	}
	from := max(0, min(cur-height/2, n-height))
	return from, from + height
}
