// Package ui is the Bubble Tea front end: a website-like nav bar over a stack of screens.
package ui

import (
	"context"
	"os/exec"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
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

var navNames = []string{"Home", "Search", "Library"}

type Model struct {
	d       Deps
	w, h    int
	nav     int
	roots   []screen
	stack   []screen // pages opened on top of the current nav root
	status  string   // last error worth showing (e.g. save failed)
	pending screen   // "Finding…" page awaiting ani-cli results
}

func New(d Deps) *Model {
	m := &Model{d: d}
	m.roots = []screen{newHome(m), newSearch(m), newLibraryView(m)}
	return m
}

func (m *Model) Init() tea.Cmd {
	if len(m.d.Missing) > 0 {
		return nil
	}
	return loadTrending(m.d.AL)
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

// replace swaps the top pushed screen (e.g. "Finding show…" → "Now playing").
func (m *Model) replace(s screen) {
	if len(m.stack) > 0 {
		m.stack = m.stack[:len(m.stack)-1]
	}
	m.push(s)
}

func (m *Model) switchNav(i int) tea.Cmd {
	m.stack = nil
	m.nav = i
	if r, ok := m.roots[i].(interface{ focus() tea.Cmd }); ok {
		return r.focus()
	}
	return nil
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m, nil
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	case popMsg:
		if len(m.stack) > 0 {
			m.stack = m.stack[:len(m.stack)-1]
		}
		return m, nil
	case openShowMsg:
		s, cmd := newShow(m, msg.ID)
		m.push(s)
		return m, cmd
	case playMsg:
		return m, m.startPlay(msg)
	case findMsg, pickedMsg, playDoneMsg:
		return m, m.handlePlay(msg)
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
	return m, tea.Batch(cmds...)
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
	capturing := false
	if c, ok := m.top().(capturer); ok {
		capturing = c.Capturing()
	}
	if !capturing {
		switch ks {
		case "q":
			return tea.Quit
		case "tab":
			return m.switchNav((m.nav + 1) % len(navNames))
		case "shift+tab":
			return m.switchNav((m.nav + len(navNames) - 1) % len(navNames))
		case "1", "2", "3":
			return m.switchNav(int(ks[0] - '1'))
		case "/":
			return m.switchNav(1)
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

func (m *Model) render() string {
	w, h := max(m.w, 40), max(m.h, 10)
	if len(m.d.Missing) > 0 {
		return setupView(m.d.Missing, w)
	}
	var nav []string
	for i, n := range navNames {
		if i == m.nav {
			nav = append(nav, navActive.Render("["+n+"]"))
		} else {
			nav = append(nav, navIdle.Render(" "+n+" "))
		}
	}
	left := logoStyle.Render("ani-tv") + "   " + strings.Join(nav, " ")
	mode := "sub"
	if m.d.Lib.Settings.Dub {
		mode = "dub"
	}
	right := dimStyle.Render(mode + " · " + m.d.Lib.Settings.Quality)
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(right))
	header := left + strings.Repeat(" ", gap) + right
	rule := dimStyle.Render(strings.Repeat("─", w))

	footer := dimStyle.Render(m.top().Hints())
	if m.status != "" {
		footer = errStyle.Render(m.status) + "\n" + footer
	}
	bodyH := h - 4 - strings.Count(footer, "\n")
	body := m.top().View(w, bodyH)
	body = lipgloss.NewStyle().Height(bodyH).MaxHeight(bodyH).Render(body)
	return strings.Join([]string{header, rule, body, rule, footer}, "\n")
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
