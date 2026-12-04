package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anilist"
)

type searchResultsMsg struct {
	q     string
	media []anilist.Media
	err   error
}

type search struct {
	m       *Model
	in      textinput.Model
	results []anilist.Media
	cur     int
	inList  bool
	loading bool
	err     error
	q       string
}

func newSearch(m *Model) *search {
	in := textinput.New()
	in.Placeholder = "Search anime…"
	in.Prompt = "🔍 "
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	return &search{m: m, in: in}
}

func (s *search) Capturing() bool { return !s.inList }

func (s *search) focus() tea.Cmd {
	s.inList = false
	return s.in.Focus()
}

func (s *search) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case searchResultsMsg:
		if msg.q != s.q {
			return s, nil // stale response
		}
		s.loading, s.results, s.err, s.cur = false, msg.media, msg.err, 0
		if len(s.results) > 0 {
			s.inList = true
			s.in.Blur()
		}
	case tea.KeyPressMsg:
		ks := msg.String()
		if !s.inList {
			switch ks {
			case "enter":
				q := strings.TrimSpace(s.in.Value())
				if q == "" {
					return s, nil
				}
				s.q, s.loading, s.err = q, true, nil
				al := s.m.d.AL
				return s, func() tea.Msg {
					ms, err := al.Search(context.Background(), q)
					return searchResultsMsg{q, ms, err}
				}
			case "esc", "down":
				s.inList = true
				s.in.Blur()
				return s, nil
			}
			var cmd tea.Cmd
			s.in, cmd = s.in.Update(msg)
			return s, cmd
		}
		if (ks == "up" || ks == "k") && s.cur == 0 {
			return s, s.focus()
		}
		s.cur = listMove(ks, s.cur, len(s.results))
		if len(s.results) == 0 {
			return s, nil
		}
		it := s.results[s.cur]
		switch ks {
		case "enter", "right", "l":
			return s, func() tea.Msg { return openShowMsg{it.ID} }
		case "w":
			s.m.d.Lib.ToggleWatchLater(it.ID, it.Name())
			s.m.save()
		}
	}
	return s, nil
}

func (s *search) View(w, h int) string {
	s.in.SetWidth(min(60, w-6))
	lines := []string{"", s.in.View(), ""}
	switch {
	case s.loading:
		lines = append(lines, dimStyle.Render("  Searching…"))
	case s.err != nil:
		lines = append(lines, errStyle.Render("  Search failed: "+s.err.Error()))
	case s.q != "" && len(s.results) == 0:
		lines = append(lines, dimStyle.Render("  No results for “"+s.q+"”"))
	}
	var rows []string
	for i, md := range s.results {
		extra := ""
		if md.Episodes > 0 {
			extra += fmt.Sprintf("  %d eps", md.Episodes)
		}
		if md.AverageScore > 0 {
			extra += fmt.Sprintf("  ★ %.1f", float64(md.AverageScore)/10)
		}
		if md.SeasonYear > 0 {
			extra += fmt.Sprintf("  %d", md.SeasonYear)
		}
		rows = append(rows, row(s.inList && i == s.cur, md.Name()+dimStyle.Render(extra)))
	}
	from, to := window(s.cur, len(rows), h-len(lines))
	return strings.Join(append(lines, rows[from:to]...), "\n")
}

func (s *search) Hints() string {
	if !s.inList {
		return "type to search · enter search · ↓/esc results · tab switch"
	}
	return "↑↓ move · enter open · w watch later · / new search · tab switch · q quit"
}
