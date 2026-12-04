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

func (m *Model) coverOf(id int) string {
	if s := m.d.Lib.Shows[id]; s != nil {
		return s.Cover
	}
	return ""
}

func (m *Model) startPlay(p playMsg) tea.Cmd {
	m.pending = &msgModal{title: "Finding " + p.Title, text: dimStyle.Render("Looking it up on ani-cli…  esc to cancel")}
	m.modal = m.pending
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
		if m.modal == nil || m.modal != m.pending {
			return nil // user cancelled or something else took over
		}
		if len(msg.results) == 0 {
			text := "No match found for " + msg.p.Title + " on ani-cli.\n" +
				"Its source may have changed: run  ani-cli -U  to update it, then try again."
			if msg.err != nil {
				text += "\n\n" + msg.err.Error()
			}
			m.modal = errModal("Can't play this yet", text)
			return nil
		}
		best, sure := match.Best(msg.p.Titles, msg.results)
		mt := library.Match{Query: msg.query, Index: best.Index, Title: best.Title, Episodes: best.Episodes}
		if sure {
			return m.playWith(msg.p, mt)
		}
		m.modal = &pickerModal{p: msg.p, query: msg.query, results: msg.results}
	case pickedMsg:
		return tea.Batch(m.playWith(msg.p, msg.mt), m.notify("Matched: "+msg.mt.Title))
	case playDoneMsg:
		if msg.Err != nil {
			m.modal = errModal("Playback failed", "Playback failed: "+msg.Err.Error())
			return nil
		}
		total := msg.p.Total
		if total == 0 {
			total = m.d.Lib.Matches[msg.p.ID].Episodes
		}
		m.d.Lib.MarkWatched(msg.p.ID, msg.p.Title, total, msg.p.Ep, time.Now())
		m.save()
		m.modal = nil
		return m.notify(fmt.Sprintf("Watched ep %d ✓", msg.p.Ep))
	}
	return nil
}

// playWith saves the match and runs ani-cli until mpv closes.
func (m *Model) playWith(p playMsg, mt library.Match) tea.Cmd {
	m.d.Lib.Matches[p.ID] = mt
	m.save()
	m.modal = &msgModal{m: m, locked: true, cover: m.coverOf(p.ID),
		title: "▶ Playing " + p.Title,
		text: fmt.Sprintf("Episode %d\n\n", p.Ep) +
			dimStyle.Render("mpv opened in its own window.\nClose mpv to come back — the episode is then marked as watched.")}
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
