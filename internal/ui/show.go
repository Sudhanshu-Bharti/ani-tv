package ui

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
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
	cur    int // focused episode index (0-based)
	desc   viewport.Model
}

func newShow(m *Model, id int) (screen, tea.Cmd) {
	s := &show{m: m, id: id, desc: viewport.New()}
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
			if s.loaded && s.m.d.Lib.Shows[s.id] != nil {
				s.m.d.Lib.SetArt(s.id, s.media.CoverImage.Large, s.media.CoverImage.Color)
			}
		}
	case tea.KeyPressMsg:
		lib := s.m.d.Lib
		n := s.episodes()
		switch msg.String() {
		case "up", "k":
			s.cur = max(0, s.cur-1)
		case "down", "j":
			s.cur = min(n-1, s.cur+1)
		case "pgup":
			s.cur = max(0, s.cur-10)
		case "pgdown":
			s.cur = min(n-1, s.cur+10)
		case "K", "shift+k":
			s.desc.ScrollUp(1)
		case "J", "shift+j":
			s.desc.ScrollDown(1)
		case "enter":
			return s, s.play(s.cur + 1)
		case "p":
			return s, s.play(s.next())
		case "w":
			lib.ToggleWatchLater(s.id, s.title())
			lib.SetArt(s.id, s.media.CoverImage.Large, s.media.CoverImage.Color)
			s.m.save()
			if lib.InWatchLater(s.id) {
				return s, s.m.notify("Added to My List")
			}
			return s, s.m.notify("Removed from My List")
		case "d":
			lib.Ensure(s.id, s.title()).Dub = !s.m.dubFor(s.id)
			delete(lib.Matches, s.id) // sub and dub search results differ
			s.m.save()
			if s.m.dubFor(s.id) {
				return s, s.m.notify("Switched to dub")
			}
			return s, s.m.notify("Switched to sub")
		case "r":
			delete(lib.Matches, s.id)
			s.m.save()
			return s, s.m.notify("Will re-match on next play")
		}
	}
	return s, nil
}

func countdown(d time.Duration) string {
	d = d.Round(time.Minute)
	days, hours, mins := int(d.Hours())/24, int(d.Hours())%24, int(d.Minutes())%60
	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	return fmt.Sprintf("%dh %dm", hours, mins)
}

func (s *show) View(w, h int) string {
	if s.err != nil && !s.loaded {
		return errStyle.Render("\n  Could not load show: " + s.err.Error())
	}
	if !s.loaded {
		return dimStyle.Render("\n  Loading…")
	}
	md, lib := s.media, s.m.d.Lib
	ac := accentFor(md.CoverImage.Color)
	w -= 2 // left padding
	var top []string
	if md.BannerImage != "" && h >= 40 {
		top = append(top, s.m.art(md.BannerImage, w, 6, true), "")
	}
	// cover shrinks on short terminals, keeping ~2:3
	coverH := max(8, min(20, h-len(top)-10))
	coverW := coverH * 28 / 20
	cover := s.m.art(md.CoverImage.Large, coverW, coverH, true)

	textW := max(20, w-coverW-3)
	var info []string
	info = append(info, lipgloss.NewStyle().Bold(true).Foreground(ac).Render(fit(strings.ToUpper(md.Name()), textW)))
	if md.Title.English != "" && md.Title.Romaji != md.Title.English {
		info = append(info, dimStyle.Render(fit(md.Title.Romaji, textW)))
	}
	var meta []string
	if sc := score(md); sc != "" {
		meta = append(meta, sc)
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
	info = append(info, fit(strings.Join(meta, "  ·  "), textW))
	if na := md.NextAiringEpisode; na != nil && na.AiringAt > time.Now().Unix() {
		info = append(info, lipgloss.NewStyle().Foreground(ac).Render(
			fmt.Sprintf("Next: ep %d in %s", na.Episode, countdown(time.Until(time.Unix(na.AiringAt, 0))))))
	}
	info = append(info, "")

	list := "+ My List  w"
	if lib.InWatchLater(s.id) {
		list = "✓ In My List  w"
	}
	buttons := button(fmt.Sprintf("▶ Play ep %d  p", s.next()), true, ac) + " " +
		button(list, false, ac) + " " + button("Sub/Dub  d", false, ac) + " " + button("Re-match  r", false, ac)

	descH := max(2, coverH-len(info)-2)
	s.desc.SetWidth(textW)
	s.desc.SetHeight(descH)
	s.desc.SetContent(lipgloss.NewStyle().Width(textW).Render(md.Description))
	info = append(info, s.desc.View(), "", buttons)
	right := strings.Join(info, "\n")
	top = append(top, lipgloss.JoinHorizontal(lipgloss.Top, cover, "   ", right))

	head := strings.Join(top, "\n")
	listH := max(3, h-lipgloss.Height(head)-2)
	top = append(top, "", lipgloss.NewStyle().Bold(true).Render("Episodes")+
		dimStyle.Render(fmt.Sprintf("  %d watched · next %d", s.watchedCount(), s.next())))
	top = append(top, s.episodeList(w, listH-1))
	return lipgloss.NewStyle().PaddingLeft(1).Render(strings.Join(top, "\n"))
}

func (s *show) watchedCount() int {
	if sh := s.m.d.Lib.Shows[s.id]; sh != nil {
		return len(sh.Watched)
	}
	return 0
}

func (s *show) episodeList(w, h int) string {
	n := s.episodes()
	s.cur = max(0, min(s.cur, n-1))
	var watched []int
	if sh := s.m.d.Lib.Shows[s.id]; sh != nil {
		watched = sh.Watched
	}
	next := s.next()
	from, to := window(s.cur, n, h)
	var lines []string
	for i := from; i < to; i++ {
		ep := i + 1
		t := s.media.EpisodeTitle(ep)
		if t == "" {
			t = fmt.Sprintf("Episode %d", ep)
		}
		mark := "  "
		switch {
		case slices.Contains(watched, ep):
			mark = doneStyle.Render("✓ ")
		case ep == next:
			mark = selStyle.Render("▶ ")
		}
		line := fmt.Sprintf("%3d   %s", ep, fit(t, max(10, w-12)))
		if i == s.cur {
			line = selStyle.Reverse(true).Render(line)
		}
		lines = append(lines, mark+line)
	}
	return strings.Join(lines, "\n")
}

func (s *show) Hints() string {
	return "↑↓ episode · enter play · p play next · w My List · d sub/dub · r re-match · J/K scroll synopsis · esc back"
}
