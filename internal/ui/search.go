package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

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
	// browse filters: index 0 = any
	genre, season int
	seasons       []browseSeason
	sig           string // what the latest request asked for; older replies are dropped
}

var genres = []string{"Action", "Adventure", "Comedy", "Drama", "Fantasy", "Horror", "Mahou Shoujo",
	"Mecha", "Music", "Mystery", "Psychological", "Romance", "Sci-Fi", "Slice of Life", "Sports",
	"Supernatural", "Thriller"}

type browseSeason struct {
	season string
	year   int
}

// recentSeasons is the current anime season and the 7 before it.
func recentSeasons(now time.Time) []browseSeason {
	order := []string{"WINTER", "SPRING", "SUMMER", "FALL"}
	s, y := anilist.CurrentSeason(now)
	i := slices.Index(order, s)
	var out []browseSeason
	for range 8 {
		out = append(out, browseSeason{order[i], y})
		if i--; i < 0 {
			i, y = 3, y-1
		}
	}
	return out
}

func seasonName(s string) string { return strings.ToUpper(s[:1]) + strings.ToLower(s[1:]) }

// run asks AniList for the current title + filters.
func (s *search) run() tea.Cmd {
	title := strings.TrimSpace(s.in.Value())
	genre, season, year := "", "", 0
	if s.genre > 0 {
		genre = genres[s.genre-1]
	}
	if s.season > 0 {
		season, year = s.seasons[s.season-1].season, s.seasons[s.season-1].year
	}
	if title == "" && genre == "" && season == "" {
		s.q, s.sig, s.results, s.loading = "", "", nil, false
		return nil
	}
	s.q, s.loading, s.err = title, true, nil
	sig := fmt.Sprintf("%s|%s|%s|%d", title, genre, season, year)
	s.sig = sig
	al := s.m.d.AL
	return func() tea.Msg {
		ms, err := al.Browse(context.Background(), title, genre, season, year)
		return searchResultsMsg{sig, ms, err}
	}
}

func newSearch(m *Model) *search {
	in := textinput.New()
	in.Placeholder = "Search anime…"
	in.Prompt = "🔍 "
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	return &search{m: m, in: in, seasons: recentSeasons(time.Now())}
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
		if msg.q != s.sig {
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
				return s, s.run()
			case "esc", "down":
				s.inList = true
				s.in.Blur()
				return s, nil
			}
			var cmd tea.Cmd
			s.in, cmd = s.in.Update(msg)
			return s, cmd
		}
		switch ks {
		case "g", "G", "y", "Y":
			n, cur := len(genres)+1, &s.genre
			if ks == "y" || ks == "Y" {
				n, cur = len(s.seasons)+1, &s.season
			}
			if ks == "g" || ks == "y" {
				*cur = (*cur + 1) % n
			} else {
				*cur = (*cur + n - 1) % n
			}
			s.cur = 0
			return s, s.run()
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
	genre, season := "Any genre", "Any season"
	if s.genre > 0 {
		genre = genres[s.genre-1]
	}
	if s.season > 0 {
		bs := s.seasons[s.season-1]
		season = fmt.Sprintf("%s %d", seasonName(bs.season), bs.year)
	}
	filters := dimStyle.Render("Genre ") + selStyle.Render("‹ "+genre+" ›") + dimStyle.Render(" g   Season ") +
		selStyle.Render("‹ "+season+" ›") + dimStyle.Render(" y")
	lines := []string{boxed, filters, ""}
	switch {
	case s.loading:
		lines = append(lines, spinView(s.m)+dimStyle.Render(" Searching…"))
	case s.err != nil:
		lines = append(lines, errStyle.Render("Search failed: "+s.err.Error()))
	case s.sig != "" && len(s.results) == 0:
		lines = append(lines, dimStyle.Render("Nothing found. Try another title or filter."))
	case s.sig == "":
		lines = append(lines, dimStyle.Render("Type a title and press enter, or press esc and then g / y to browse by genre or season."))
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
	return "←→↑↓ move · enter details · w My List · g/G genre · y/Y season · ↑ new search · q quit"
}
