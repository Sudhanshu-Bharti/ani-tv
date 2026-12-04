package ui

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/library"
	"ani-tv/internal/match"
)

// findMsg carries ani-cli's search results for a show about to play.
type findMsg struct {
	p       playMsg
	query   string
	results []anicli.Result
	err     error
}

type pickedMsg struct {
	p  playMsg
	mt library.Match
}

// msgScreen is a plain message page. locked pages (now playing) ignore keys
// and block global shortcuts so mpv can't be orphaned by accident.
// cancelable pages (finding a show) accept only esc, which cancels.
type msgScreen struct {
	text       string
	locked     bool
	cancelable bool
}

func (s *msgScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && s.cancelable && k.String() == "esc" {
		return s, func() tea.Msg { return popMsg{} }
	}
	return s, nil
}

func (s *msgScreen) View(w, h int) string { return "\n" + s.text }
func (s *msgScreen) Capturing() bool      { return s.locked || s.cancelable }
func (s *msgScreen) Hints() string {
	switch {
	case s.locked:
		return "close mpv to come back · ctrl+c force quit"
	case s.cancelable:
		return "esc cancel"
	}
	return "esc back · q quit"
}

func errScreen(s string) *msgScreen { return &msgScreen{text: errStyle.Render(s)} }

func (m *Model) startPlay(p playMsg) tea.Cmd {
	m.pending = &msgScreen{cancelable: true, text: dimStyle.Render("Finding " + p.Title + " on ani-cli…")}
	m.push(m.pending)
	if mt, ok := m.d.Lib.Matches[p.ID]; ok {
		return m.playWith(p, mt)
	}
	ani, dub := m.d.Ani, m.dubFor(p.ID)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		var lastErr error
		for _, q := range p.Titles {
			if q == "" {
				continue
			}
			rs, err := ani.Search(ctx, q, dub)
			if len(rs) > 0 {
				return findMsg{p: p, query: q, results: rs}
			}
			lastErr = err
		}
		return findMsg{p: p, err: lastErr}
	}
}

func (m *Model) handlePlay(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case findMsg:
		if m.top() != m.pending {
			return nil // user cancelled or navigated away
		}
		if len(msg.results) == 0 {
			text := "No match found for " + msg.p.Title + " on ani-cli.\n" +
				"Its source may have changed: run  ani-cli -U  to update it, then try again."
			if msg.err != nil {
				text += "\n\n" + msg.err.Error()
			}
			m.replace(errScreen(text))
			return nil
		}
		best, sure := match.Best(msg.p.Titles, msg.results)
		mt := library.Match{Query: msg.query, Index: best.Index, Title: best.Title, Episodes: best.Episodes}
		if sure {
			return m.playWith(msg.p, mt)
		}
		m.replace(&picker{p: msg.p, query: msg.query, results: msg.results})
	case pickedMsg:
		return m.playWith(msg.p, msg.mt)
	case playDoneMsg:
		if msg.Err != nil {
			m.replace(errScreen("Playback failed: " + msg.Err.Error()))
			return nil
		}
		total := msg.p.Total
		if total == 0 {
			total = m.d.Lib.Matches[msg.p.ID].Episodes
		}
		m.d.Lib.MarkWatched(msg.p.ID, msg.p.Title, total, msg.p.Ep, time.Now())
		m.save()
		if len(m.stack) > 0 {
			m.stack = m.stack[:len(m.stack)-1]
		}
	}
	return nil
}

// playWith saves the match and runs ani-cli until mpv closes.
func (m *Model) playWith(p playMsg, mt library.Match) tea.Cmd {
	m.d.Lib.Matches[p.ID] = mt
	m.save()
	m.replace(&msgScreen{locked: true, text: titleStyle.Render("▶ Playing "+p.Title+" — episode "+fmt.Sprint(p.Ep)) +
		"\n\n" + dimStyle.Render("mpv opened in its own window. Close it to come back here;\nthe episode is then marked as watched.")})
	cmd := m.d.Ani.PlayCmd(mt.Query, mt.Index, p.Ep, m.dubFor(p.ID), m.d.Lib.Settings.Quality)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	return func() tea.Msg {
		err := cmd.Run()
		if err != nil {
			if l := lastLine(stderr.String()); l != "" {
				err = fmt.Errorf("%s (%w)", l, err)
			}
		}
		return playDoneMsg{ID: p.ID, Ep: p.Ep, Err: err, p: p}
	}
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// lastLine returns ani-cli's last non-empty stderr line without colour codes.
func lastLine(s string) string {
	s = ansiRe.ReplaceAllString(s, "")
	lines := strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' })
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return ""
}

// picker asks which ani-cli result is the show, when matching isn't sure.
type picker struct {
	p       playMsg
	query   string
	results []anicli.Result
	cur     int
}

func (s *picker) Update(msg tea.Msg) (screen, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	s.cur = listMove(k.String(), s.cur, len(s.results))
	if k.String() == "enter" {
		r := s.results[s.cur]
		mt := library.Match{Query: s.query, Index: r.Index, Title: r.Title, Episodes: r.Episodes}
		p := s.p
		return s, func() tea.Msg { return pickedMsg{p, mt} }
	}
	return s, nil
}

func (s *picker) View(w, h int) string {
	lines := []string{"", titleStyle.Render("Which one is it?"),
		dimStyle.Render("ani-cli found several matches for " + s.p.Title + ". Your pick is remembered."), ""}
	from, to := window(s.cur, len(s.results), h-len(lines))
	for i := from; i < to; i++ {
		lines = append(lines, row(i == s.cur, s.results[i].Title))
	}
	return strings.Join(lines, "\n")
}

func (s *picker) Hints() string { return "↑↓ move · enter pick · esc cancel" }
