package ui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
)

type showMsg struct {
	id    int
	media anilist.Media
	err   error
}

type episodesMsg struct {
	id  int
	eps []anicli.Episode
}

// fetchEpisodes asks the streaming site for episode titles AniList lacks.
func (s *show) fetchEpisodes() tea.Cmd {
	if !s.missingTitles() {
		return nil
	}
	ani, id, titles := s.m.d.Ani, s.id, []string{s.media.Title.English, s.media.Title.Romaji}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		for _, q := range titles {
			if q == "" {
				continue
			}
			if eps, err := ani.Episodes(ctx, q, id); err == nil && len(eps) > 0 {
				return episodesMsg{id, eps}
			}
		}
		return nil
	}
}

// missingTitles reports an aired episode AniList has no title for; it often stops part way through a season.
func (s *show) missingTitles() bool {
	for ep := 1; ep <= s.episodes() && s.aired(ep); ep++ {
		if s.media.EpisodeTitle(ep) == "" {
			return true
		}
	}
	return false
}

type show struct {
	m      *Model
	id     int
	media  anilist.Media
	loaded bool
	err    error
	cur    int // focused episode index (0-based)
	desc   viewport.Model
	going  bool     // typing an episode number after g
	jump   string   // the digits typed so far
	party  *playMsg // joining a watch party: play this once the show has loaded
}

func (s *show) Busy() bool { return !s.loaded && s.err == nil }

// Capturing: while typing an episode number, digits mustn't switch tabs.
func (s *show) Capturing() bool { return s.going }

func newShow(m *Model, id int) (screen, tea.Cmd) {
	s := &show{m: m, id: id, desc: viewport.New()}
	s.cur = max(0, m.d.Lib.NextEp(id)-1)
	al := m.d.AL
	return s, func() tea.Msg {
		md, err := al.Get(context.Background(), id)
		return showMsg{id, md, err}
	}
}

// episodes is the best known count: AniList's total, else the most of what has
// aired, what ani-cli found and what was watched + 1.
func (s *show) episodes() int {
	if s.media.Episodes > 0 {
		return s.media.Episodes
	}
	n := s.m.d.Lib.NextEp(s.id)
	if mt, ok := s.m.d.Lib.Matches[s.id]; ok {
		n = max(n, mt.Episodes)
	}
	if na := s.media.NextAiringEpisode; na != nil { // airing: AniList has no total, but knows what's out
		n = max(n, na.Episode-1)
	}
	return n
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

// aired reports whether episode ep is out yet, as far as AniList knows.
func (s *show) aired(ep int) bool {
	if s.media.Status == "NOT_YET_RELEASED" {
		return false
	}
	na := s.media.NextAiringEpisode
	return na == nil || ep < na.Episode || na.AiringAt <= time.Now().Unix()
}

// notOut says when episode ep airs, in place of a lookup that can only fail.
func (s *show) notOut(ep int) tea.Cmd {
	if na := s.media.NextAiringEpisode; na != nil && na.Episode == ep {
		return s.m.notify(fmt.Sprintf("Episode %d airs in %s.", ep, countdown(time.Until(time.Unix(na.AiringAt, 0)))))
	}
	return s.m.notify(fmt.Sprintf("Episode %d isn't out yet.", ep))
}

func (s *show) play(ep int) tea.Cmd {
	if !s.aired(ep) {
		return s.notOut(ep)
	}
	return s.playOrSave(ep, false)
}

func (s *show) partyPlay(ep int, room string) tea.Cmd {
	p := s.playOrSave(ep, false)().(playMsg)
	p.Room = room
	return func() tea.Msg { return p }
}

// playOrSave plays episode ep, or downloads it when save is set.
func (s *show) playOrSave(ep int, save bool) tea.Cmd {
	p := playMsg{Download: save,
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
			if !s.loaded {
				return s, nil
			}
			if s.party != nil {
				p := s.party
				s.party, s.cur = nil, p.Ep-1
				return s, tea.Batch(s.partyPlay(p.Ep, p.Room), s.fetchEpisodes())
			}
			return s, s.fetchEpisodes()
		}
	case episodesMsg:
		if msg.id == s.id {
			for _, e := range msg.eps { // in AniList's form, so EpisodeTitle and EpisodeThumb read them
				if s.media.EpisodeTitle(e.Number) != "" {
					continue // AniList's own title wins
				}
				s.media.StreamingEpisodes = append(s.media.StreamingEpisodes,
					anilist.StreamingEpisode{Title: fmt.Sprintf("Episode %d - %s", e.Number, e.Title), Thumbnail: e.Image})
			}
		}
	case tea.KeyPressMsg:
		lib := s.m.d.Lib
		n := s.episodes()
		if s.going {
			switch ks := msg.String(); {
			case len(ks) == 1 && ks[0] >= '0' && ks[0] <= '9' && len(s.jump) < 5:
				s.jump += ks
			case ks == "backspace" && s.jump != "":
				s.jump = s.jump[:len(s.jump)-1]
			case ks == "enter":
				if ep, err := strconv.Atoi(s.jump); err == nil && ep > 0 {
					s.cur = min(n, ep) - 1
				}
				s.going, s.jump = false, ""
			case ks == "esc":
				s.going, s.jump = false, ""
			}
			return s, nil
		}
		switch msg.String() {
		case "g":
			s.going, s.jump = true, ""
		case "home":
			s.cur = 0
		case "end":
			s.cur = n - 1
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
		case "P", "shift+p":
			if !s.aired(s.cur + 1) {
				return s, s.notOut(s.cur + 1)
			}
			if s.m.canParty() {
				return s, s.partyPlay(s.cur+1, newRoom(s.id, s.cur+1))
			}
		case "[", "]":
			prev, next := s.media.Seasons()
			to := next
			if msg.String() == "[" {
				to = prev
			}
			if to != nil {
				return newShow(s.m, to.ID) // in place: esc still goes back to where you came from
			}
		case "D":
			if !s.aired(s.cur + 1) {
				return s, s.notOut(s.cur + 1)
			}
			return s, s.playOrSave(s.cur+1, true)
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
			return s, s.m.notify("Now: " + audioName(s.m.dubFor(s.id)))
		case "r":
			delete(lib.Matches, s.id)
			s.m.save()
			return s, s.m.notify("Okay: you'll pick the right show next time you press play")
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
		return "\n  " + spinView(s.m) + dimStyle.Render(" Loading…")
	}
	md, lib := s.media, s.m.d.Lib
	ac := accentFor(md.CoverImage.Color)
	w -= 2 // left padding
	var top []string
	if md.BannerImage != "" && h >= 40 {
		top = append(top, s.m.art(md.BannerImage, w, 6, true), "")
	}
	// cover shrinks on short terminals, keeping ~2:3
	coverH := max(8, min(20, h-len(top)-10, h/2))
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
	meta = append(meta, audioName(s.m.dubFor(s.id)))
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
	other := "English dub  d"
	if s.m.dubFor(s.id) {
		other = "Japanese audio  d"
	}
	play := fmt.Sprintf("▶ Play ep %d", s.next())
	if l := leftLabel(lib.ResumeAt(s.id, s.next())); l != "" {
		play = fmt.Sprintf("▶ Resume ep %d · %s", s.next(), l)
	}
	btns := []struct {
		label string
		key   string
	}{{play + "  p", "p"}, {"Watch party  P", "P"}, {fmt.Sprintf("⤓ Download ep %d  D", s.cur+1), "D"},
		{list, "w"}, {other, "d"}, {"Wrong show?  r", "r"}}
	if prev, next := s.media.Seasons(); prev != nil || next != nil {
		var seasons []struct {
			label string
			key   string
		}
		if prev != nil {
			seasons = append(seasons, struct{ label, key string }{"◀ " + strings.TrimRight(fit(prev.Name(), 32), " ") + "  [", "["})
		}
		if next != nil {
			seasons = append(seasons, struct{ label, key string }{strings.TrimRight(fit(next.Name(), 32), " ") + " ▶  ]", "]"})
		}
		btns = append(btns[:len(btns)-1], append(seasons, btns[len(btns)-1])...)
	}
	if !s.aired(s.next()) {
		btns = btns[3:] // nothing to play yet: the list comes first
	} else if !s.aired(s.cur + 1) {
		btns = append(btns[:2], btns[3:]...)
	}

	// the actions sit right under the title, wrapping when the row is too wide
	by := lipgloss.Height(strings.Join(info, "\n"))
	if len(top) > 0 {
		by += lipgloss.Height(strings.Join(top, "\n"))
	}
	var rows []string
	row, x0 := "", 1+coverW+3
	bx := x0
	for i, b := range btns {
		r := button(b.label, i == 0, ac)
		bw := lipgloss.Width(r)
		if row != "" && bx-x0+bw > textW {
			rows, row, bx, by = append(rows, row), "", x0, by+1
		}
		if row != "" {
			row += " "
		}
		row += r
		k := tea.KeyPressMsg{Code: rune(b.key[0]), Text: b.key}
		s.m.zone(bx, by, bw, 1, func() tea.Cmd { return s.m.press(k) })
		bx += bw + 1
	}
	rows = append(rows, row)
	info = append(info, strings.Join(rows, "\n"), "")

	descH := max(2, coverH-lipgloss.Height(strings.Join(info, "\n")))
	s.desc.SetWidth(textW)
	s.desc.SetHeight(descH)
	s.desc.SetContent(lipgloss.NewStyle().Width(textW).Render(md.Description))
	info = append(info, s.desc.View())
	right := strings.Join(info, "\n")
	top = append(top, lipgloss.JoinHorizontal(lipgloss.Top, cover, "   ", right))

	head := strings.Join(top, "\n")
	listH := max(3, h-lipgloss.Height(head)-2)
	n := s.episodes()
	header := lipgloss.NewStyle().Bold(true).Render("Episodes") + "  "
	if md.Episodes > 0 {
		header += progressBar(16, float64(s.watchedCount())/float64(md.Episodes)) + " "
	}
	header += dimStyle.Render(fmt.Sprintf("%d of %d watched · next %d", s.watchedCount(), n, s.next()))
	if s.going {
		header += "   " + keyStyle.Render("Go to episode: "+s.jump+"▌")
	} else if n > listH-1 {
		from, to := window(s.cur, n, listH-1)
		header += dimStyle.Render(fmt.Sprintf("   showing %d–%d · g go to episode", from+1, to))
	}
	top = append(top, "", header)
	listY := lipgloss.Height(strings.Join(top, "\n"))
	const prevW, prevH = 32, 9 // 16:9 thumbnail
	if thumb := s.media.EpisodeThumb(s.cur + 1); thumb != "" && w >= 110 && listH-1 >= prevH+1 {
		caption := fmt.Sprintf("Ep %d · %s", s.cur+1, s.media.EpisodeTitle(s.cur+1))
		preview := s.m.art(thumb, prevW, prevH, true) + "\n" + lipgloss.NewStyle().Bold(true).Render(fit(caption, prevW))
		top = append(top, lipgloss.JoinHorizontal(lipgloss.Top, s.episodeList(w-prevW-4, listH-1, listY), "   ", preview))
	} else {
		top = append(top, s.episodeList(w, listH-1, listY))
	}
	return lipgloss.NewStyle().PaddingLeft(1).Render(strings.Join(top, "\n"))
}

func (s *show) watchedCount() int {
	if sh := s.m.d.Lib.Shows[s.id]; sh != nil {
		return len(sh.Watched)
	}
	return 0
}

func (s *show) episodeList(w, h, oy int) string {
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
		switch {
		case s.m.downloading[dlKey(s.id, ep)]:
			t = "… " + t
		case s.m.d.Lib.DownloadPath(s.id, ep) != "":
			t = "⤓ " + t
		}
		line := fmt.Sprintf("%3d   %s", ep, fit(t, max(10, w-12)))
		if i == s.cur {
			line = selStyle.Reverse(true).Render(line)
		}
		lines = append(lines, mark+line)
		s.m.zone(1, oy+i-from, w, 1, func() tea.Cmd {
			s.cur = i
			return s.play(i + 1)
		})
	}
	return strings.Join(lines, "\n")
}

func (s *show) Hints() string {
	if s.going {
		return "type a number · enter go · esc cancel"
	}
	if prev, next := s.media.Seasons(); prev != nil || next != nil {
		return "esc back · ↑↓ episode · enter play it · [ ] season · g go to ep · ? all keys"
	}
	return "esc back · ↑↓ episode · enter play it · g go to ep · J/K scroll summary · ? all keys"
}
