package ui

import (
	"context"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
	cols    int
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

func (s *search) Busy() bool { return s.loading }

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
		if (ks == "up" || ks == "k") && s.cur < s.cols {
			return s, s.focus()
		}
		s.cur = gridMove(ks, s.cur, len(s.results), s.cols)
		if len(s.results) == 0 {
			return s, nil
		}
		it := s.results[s.cur]
		switch ks {
		case "enter":
			return s, func() tea.Msg { return openShowMsg{it.ID} }
		case "w":
			lib := s.m.d.Lib
			lib.ToggleWatchLater(it.ID, it.Name())
			lib.SetArt(it.ID, it.CoverImage.Large, it.CoverImage.Color)
			s.m.save()
			if lib.InWatchLater(it.ID) {
				return s, s.m.notify("Added to My List")
			}
			return s, s.m.notify("Removed from My List")
		}
	}
	return s, nil
}

func (s *search) View(w, h int) string {
	s.in.SetWidth(min(60, w-8))
	s.cols = gridCols(w - 2)
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	if s.inList {
		box = box.BorderForeground(muted)
	} else {
		box = box.BorderForeground(accent)
	}
	boxed := box.Render(s.in.View())
	s.m.zone(1, 0, lipgloss.Width(boxed), lipgloss.Height(boxed), s.focus)
	lines := []string{boxed, ""}
	switch {
	case s.loading:
		lines = append(lines, spinView(s.m)+dimStyle.Render(" Searching…"))
	case s.err != nil:
		lines = append(lines, errStyle.Render("Search failed: "+s.err.Error()))
	case s.q != "" && len(s.results) == 0:
		lines = append(lines, dimStyle.Render("No results for “"+s.q+"”"))
	case s.q == "":
		lines = append(lines, dimStyle.Render("Type a title and press enter."))
	}
	var cards []card
	for _, md := range s.results {
		c := mediaCard(md)
		if md.SeasonYear > 0 {
			c.Sub = strings.TrimPrefix(c.Sub+fmt.Sprintf(" · %d", md.SeasonYear), " · ")
		}
		cards = append(cards, c)
	}
	cur := s.cur
	if !s.inList {
		cur = -1
	}
	if len(cards) > 0 {
		top := lipgloss.Height(strings.Join(lines, "\n"))
		lines = append(lines, s.m.grid(cards, cur, w-2, h-top, 1, top, func(i int) tea.Cmd {
			s.cur, s.inList = i, true
			s.in.Blur()
			id := s.results[i].ID
			return func() tea.Msg { return openShowMsg{id} }
		}))
	}
	return lipgloss.NewStyle().PaddingLeft(1).Render(strings.Join(lines, "\n"))
}

func (s *search) Hints() string {
	if !s.inList {
		return "type a show's name · enter search · ↓ results · tab switch page"
	}
	return "←→↑↓ move · enter details · w My List · ↑ new search · tab switch page · q quit"
}
