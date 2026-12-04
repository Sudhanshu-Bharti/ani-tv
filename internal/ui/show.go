package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anilist"
)

type showMsg struct {
	id    int
	media anilist.Media
	err   error
}

type show struct {
	m      *Model
	id     int
	media  anilist.Media
	loaded bool
	err    error
	cur    int // selected episode index (0-based)
	cols   int
}

func newShow(m *Model, id int) (screen, tea.Cmd) {
	s := &show{m: m, id: id, cols: 10}
	s.cur = max(0, m.d.Lib.NextEp(id)-1)
	al := m.d.AL
	return s, func() tea.Msg {
		md, err := al.Get(context.Background(), id)
		return showMsg{id, md, err}
	}
}

// episodes is the best known count: AniList, else ani-cli's, else what was watched + 1.
func (s *show) episodes() int {
	if s.media.Episodes > 0 {
		return s.media.Episodes
	}
	if mt, ok := s.m.d.Lib.Matches[s.id]; ok && mt.Episodes > 0 {
		return mt.Episodes
	}
	return s.m.d.Lib.NextEp(s.id)
}

// next is the episode to play next, never past the last known episode.
func (s *show) next() int {
	n := s.m.d.Lib.NextEp(s.id)
	if s.media.Episodes > 0 {
		n = min(n, s.media.Episodes)
	}
	return n
}

func (s *show) title() string {
	if s.loaded {
		return s.media.Name()
	}
	if sh := s.m.d.Lib.Shows[s.id]; sh != nil {
		return sh.Title
	}
	return ""
}

func (s *show) play(ep int) tea.Cmd {
	p := playMsg{
		ID: s.id, Title: s.title(), Total: s.media.Episodes, Ep: ep,
		Titles: []string{s.media.Title.Romaji, s.media.Title.English},
	}
	if !s.loaded {
		p.Titles = []string{s.title()}
	}
	return func() tea.Msg { return p }
}

func (s *show) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case showMsg:
		if msg.id == s.id {
			s.media, s.err, s.loaded = msg.media, msg.err, msg.err == nil
			s.cur = s.next() - 1
		}
	case tea.KeyPressMsg:
		lib := s.m.d.Lib
		n := s.episodes()
		switch msg.String() {
		case "left", "h":
			s.cur = max(0, s.cur-1)
		case "right", "l":
			s.cur = min(n-1, s.cur+1)
		case "up", "k":
			s.cur = max(0, s.cur-s.cols)
		case "down", "j":
			s.cur = min(n-1, s.cur+s.cols)
		case "enter":
			return s, s.play(s.cur + 1)
		case "p":
			return s, s.play(s.next())
		case "w":
			lib.ToggleWatchLater(s.id, s.title())
			s.m.save()
		case "d":
			lib.Ensure(s.id, s.title()).Dub = !s.m.dubFor(s.id)
			delete(lib.Matches, s.id) // sub and dub search results differ
			s.m.save()
		case "r":
			delete(lib.Matches, s.id)
			s.m.save()
			s.m.status = ""
		}
	}
	return s, nil
}

func (s *show) View(w, h int) string {
	if s.err != nil && !s.loaded {
		return errStyle.Render("\n  Could not load show: " + s.err.Error())
	}
	if !s.loaded {
		return dimStyle.Render("\n  Loading…")
	}
	lib := s.m.d.Lib
	md := s.media
	width := min(w-4, 100)
	var b strings.Builder
	b.WriteString("\n" + titleStyle.Render(md.Name()) + "\n")
	if md.Title.English != "" && md.Title.Romaji != md.Title.English {
		b.WriteString(dimStyle.Render(md.Title.Romaji) + "\n")
	}
	var meta []string
	if md.AverageScore > 0 {
		meta = append(meta, fmt.Sprintf("★ %.1f", float64(md.AverageScore)/10))
	}
	if len(md.Genres) > 0 {
		meta = append(meta, strings.Join(md.Genres, ", "))
	}
	if md.Status != "" {
		meta = append(meta, strings.ReplaceAll(strings.ToLower(md.Status), "_", " "))
	}
	if md.Episodes > 0 {
		meta = append(meta, fmt.Sprintf("%d eps", md.Episodes))
	}
	mode := "sub"
	if s.m.dubFor(s.id) {
		mode = "dub"
	}
	meta = append(meta, mode)
	if lib.InWatchLater(s.id) {
		meta = append(meta, "♥ watch later")
	}
	b.WriteString(strings.Join(meta, "  ·  ") + "\n\n")

	// shortcut: description is cut at 6 lines, no scrolling; add a viewport if users want more.
	desc := lipgloss.NewStyle().Width(width).Render(md.Description)
	if lines := strings.Split(desc, "\n"); len(lines) > 6 {
		desc = strings.Join(lines[:6], "\n") + dimStyle.Render(" …")
	}
	b.WriteString(desc + "\n\n")

	n := s.episodes()
	b.WriteString(sectionStyle.Render(fmt.Sprintf("Episodes  (next: %d)", lib.NextEp(s.id))) + "\n")
	s.cols = max(1, width/7)
	var watched []int
	if sh := lib.Shows[s.id]; sh != nil {
		watched = sh.Watched
	}
	for i := range n {
		cell := fmt.Sprintf("%3d", i+1)
		if slices.Contains(watched, i+1) {
			cell = doneStyle.Render(cell + " ✓")
		} else {
			cell += "  "
		}
		if i == s.cur {
			cell = selStyle.Reverse(true).Render(fmt.Sprintf("%3d", i+1)) + strings.Repeat(" ", 2)
			if slices.Contains(watched, i+1) {
				cell = selStyle.Reverse(true).Render(fmt.Sprintf("%3d ✓", i+1))
			}
		}
		b.WriteString(cell + "  ")
		if (i+1)%s.cols == 0 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

func (s *show) Hints() string {
	return "←→↑↓ episode · enter play · p play next · w watch later · d sub/dub · r re-match · esc back"
}
