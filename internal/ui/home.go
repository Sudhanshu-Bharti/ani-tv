package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/anilist"
)

type trendingMsg struct {
	media []anilist.Media
	err   error
}

type popularMsg struct {
	media []anilist.Media
	err   error
}

// homeMediaMsg brings AniList details for a library show shown in the hero.
type homeMediaMsg struct {
	id    int
	media anilist.Media
	err   error
}

func loadTrending(c *anilist.Client) tea.Cmd {
	return func() tea.Msg {
		ms, err := c.Trending(context.Background())
		return trendingMsg{ms, err}
	}
}

func loadPopular(c *anilist.Client) tea.Cmd {
	return func() tea.Msg {
		s, y := anilist.CurrentSeason(time.Now())
		ms, err := c.Popular(context.Background(), s, y)
		return popularMsg{ms, err}
	}
}

type homeRow struct {
	title string
	cards []card
	cw    bool // Continue watching: Enter plays
}

type home struct {
	m                  *Model
	row, col           int
	trending, popular  []anilist.Media
	trendErr, popErr   error
	trendDone, popDone bool
	media              map[int]anilist.Media // everything AniList told us, by id
	fetching, failed   map[int]bool
}

func newHome(m *Model) *home {
	return &home{m: m, media: map[int]anilist.Media{}, fetching: map[int]bool{}, failed: map[int]bool{}}
}

// Busy: the shelves are loading, or the featured show's details are.
func (h *home) Busy() bool {
	if _, c, ok := h.focused(); ok {
		_, known := h.media[c.ID]
		return !known && h.fetching[c.ID]
	}
	return !h.trendDone || !h.popDone
}

func (h *home) remember(ms []anilist.Media) {
	lib := h.m.d.Lib
	for _, md := range ms {
		h.media[md.ID] = md
		if lib.Shows[md.ID] != nil {
			lib.SetArt(md.ID, md.CoverImage.Large, md.CoverImage.Color)
		}
	}
}

func score(md anilist.Media) string {
	if md.AverageScore == 0 {
		return ""
	}
	return fmt.Sprintf("★ %.1f", float64(md.AverageScore)/10)
}

func mediaCard(md anilist.Media) card {
	return card{ID: md.ID, URL: md.CoverImage.Large, Color: md.CoverImage.Color, Title: md.Name(), Sub: score(md)}
}

// rows lists the non-empty shelves in display order.
func (h *home) rows() []homeRow {
	lib := h.m.d.Lib
	var rows []homeRow
	var cw []card
	for _, s := range lib.ContinueWatching() {
		total := "?"
		if s.Total > 0 {
			total = fmt.Sprint(s.Total)
		}
		c := card{ID: s.ID, URL: s.Cover, Color: s.Color, Title: s.Title,
			Sub: fmt.Sprintf("ep %d/%s", lib.NextEp(s.ID), total)}
		if n, ok := newEpBadge(h.media[s.ID], lib.NextEp(s.ID), time.Now()); ok {
			c.Sub = fmt.Sprintf("● New ep %d", n)
		}
		if s.Total > 0 {
			c.Pct = float64(len(s.Watched)) / float64(s.Total)
		}
		cw = append(cw, c)
	}
	var later []card
	for _, id := range lib.WatchLater {
		c := card{ID: id}
		if s := lib.Shows[id]; s != nil {
			c.URL, c.Color, c.Title = s.Cover, s.Color, s.Title
		}
		if md, ok := h.media[id]; ok {
			c = mediaCard(md)
			if n, ok := newEpBadge(md, lib.NextEp(id), time.Now()); ok {
				c.Sub = fmt.Sprintf("● New ep %d", n)
			}
		}
		later = append(later, c)
	}
	var trend, pop []card
	for _, md := range h.trending {
		trend = append(trend, mediaCard(md))
	}
	for _, md := range h.popular {
		pop = append(pop, mediaCard(md))
	}
	for _, r := range []homeRow{
		{"Continue watching", cw, true},
		{"My List", later, false},
		{"Trending now", trend, false},
		{"Popular this season", pop, false},
	} {
		if len(r.cards) > 0 {
			rows = append(rows, r)
		}
	}
	return rows
}

// focused returns the current row and card, clamping the cursor first.
func (h *home) focused() (homeRow, card, bool) {
	rows := h.rows()
	if len(rows) == 0 {
		return homeRow{}, card{}, false
	}
	h.row = max(0, min(h.row, len(rows)-1))
	r := rows[h.row]
	h.col = max(0, min(h.col, len(r.cards)-1))
	return r, r.cards[h.col], true
}

func (h *home) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case trendingMsg:
		h.trending, h.trendErr, h.trendDone = msg.media, msg.err, true
		h.remember(msg.media)
	case popularMsg:
		h.popular, h.popErr, h.popDone = msg.media, msg.err, true
		h.remember(msg.media)
	case homeMediaMsg:
		h.fetching[msg.id] = false
		if msg.err != nil {
			h.failed[msg.id] = true // offline or unknown: stop asking, stop spinning
		} else {
			h.remember([]anilist.Media{msg.media})
			h.media[msg.id] = msg.media // under the id we asked for, or it's never "known" and we'd ask forever
		}
	case tea.KeyPressMsg:
		return h, h.key(msg.String())
	}
	return h, tea.Batch(h.fetchHero(), h.fetchFollowed())
}

// fetchFollowed loads AniList details for shows you follow (for "New ep"
// badges), each once; airing shows come from a 3-hour cache.
func (h *home) fetchFollowed() tea.Cmd {
	lib := h.m.d.Lib
	ids := lib.WatchLater
	for _, s := range lib.ContinueWatching() {
		ids = append(ids, s.ID)
	}
	var cmds []tea.Cmd
	for _, id := range ids {
		if _, known := h.media[id]; known || h.fetching[id] || h.failed[id] || len(cmds) >= 20 {
			continue
		}
		h.fetching[id] = true
		al, id := h.m.d.AL, id
		cmds = append(cmds, func() tea.Msg {
			md, err := al.Get(context.Background(), id)
			return homeMediaMsg{id, md, err}
		})
	}
	return tea.Batch(cmds...)
}

// newEpBadge reports an aired, unwatched episode from the last week.
// shortcut: assumes weekly airing (last air = next air - 7 days); fine for TV anime.
func newEpBadge(md anilist.Media, nextEp int, now time.Time) (int, bool) {
	na := md.NextAiringEpisode
	if na == nil {
		return 0, false
	}
	aired := na.Episode - 1
	lastAir := time.Unix(na.AiringAt, 0).Add(-7 * 24 * time.Hour)
	if aired < 1 || aired < nextEp || now.Sub(lastAir) > 7*24*time.Hour {
		return 0, false
	}
	return aired, true
}

// fetchHero loads AniList details for a focused library-only show, once.
func (h *home) fetchHero() tea.Cmd {
	_, c, ok := h.focused()
	if !ok || c.ID == 0 || h.fetching[c.ID] || h.failed[c.ID] {
		return nil
	}
	if _, known := h.media[c.ID]; known {
		return nil
	}
	h.fetching[c.ID] = true
	al, id := h.m.d.AL, c.ID
	return func() tea.Msg {
		md, err := al.Get(context.Background(), id)
		return homeMediaMsg{id, md, err}
	}
}

func (h *home) key(ks string) tea.Cmd {
	if ks == "J" || ks == "shift+j" {
		return h.m.openJoin()
	}
	r, c, ok := h.focused()
	if !ok {
		return nil
	}
	switch ks {
	case "up", "k":
		h.row--
		h.col = 0
	case "down", "j":
		h.row++
		h.col = 0
	case "left", "h":
		h.col--
	case "right", "l":
		h.col++
	case "enter":
		if r.cw {
			p := h.playFor(c)
			return func() tea.Msg { return p }
		}
		return func() tea.Msg { return openShowMsg{c.ID} }
	case "o":
		return func() tea.Msg { return openShowMsg{c.ID} }
	case "w":
		lib := h.m.d.Lib
		lib.ToggleWatchLater(c.ID, c.Title)
		lib.SetArt(c.ID, c.URL, c.Color)
		h.m.save()
		if lib.InWatchLater(c.ID) {
			return h.m.notify("Added to My List")
		}
		return h.m.notify("Removed from My List")
	}
	h.focused() // clamp
	return h.fetchHero()
}

func (h *home) playFor(c card) playMsg {
	lib := h.m.d.Lib
	p := playMsg{ID: c.ID, Title: c.Title, Titles: []string{c.Title}, Ep: lib.NextEp(c.ID)}
	if s := lib.Shows[c.ID]; s != nil {
		p.Total = s.Total
	}
	if md, ok := h.media[c.ID]; ok {
		p.Titles = []string{md.Title.Romaji, md.Title.English}
		if md.Episodes > 0 {
			p.Total = md.Episodes
		}
	}
	return p
}

const heroH = 17

// hero is the featured show; (ox, oy) is its top-left in the screen body.
func (h *home) hero(c card, cw bool, w, ox, oy int) string {
	md, known := h.media[c.ID]
	ac := accentFor(c.Color)
	url := c.URL
	if known {
		ac = accentFor(md.CoverImage.Color)
		if md.CoverImage.Large != "" {
			url = md.CoverImage.Large
		}
	}
	cover := h.m.art(url, 24, heroH, true)
	textW := max(20, w-24-4)
	var b []string
	b = append(b, gradient(fit(strings.ToUpper(c.Title), textW), ac, violet))
	if known && md.Title.English != "" && md.Title.Romaji != md.Title.English {
		b = append(b, dimStyle.Render(fit(md.Title.Romaji, textW)))
	}
	if known {
		var meta []string
		if s := score(md); s != "" {
			meta = append(meta, lipgloss.NewStyle().Bold(true).Foreground(gold).Render(s))
		}
		if md.Episodes > 0 {
			meta = append(meta, fmt.Sprintf("%d eps", md.Episodes))
		}
		chip := lipgloss.NewStyle().Foreground(ac).Background(surface).Padding(0, 1)
		for _, g := range md.Genres[:min(3, len(md.Genres))] {
			meta = append(meta, chip.Render(g))
		}
		b = append(b, ansi.Truncate(strings.Join(meta, "  "), textW, "…"), "")
		desc := lipgloss.NewStyle().Width(textW).Render(strings.ReplaceAll(md.Description, "\n", " "))
		lines := strings.Split(desc, "\n")
		if len(lines) > 4 {
			lines = append(lines[:4], dimStyle.Render("…"))
		}
		b = append(b, dimStyle.Render(strings.Join(lines, "\n")))
	} else if h.failed[c.ID] {
		b = append(b, "", dimStyle.Render("Details aren't available right now."))
	} else {
		b = append(b, "", spinView(h.m)+dimStyle.Render(" Loading details…"))
	}
	lib := h.m.d.Lib
	play := fmt.Sprintf("▶ Play ep %d", lib.NextEp(c.ID))
	if cw {
		play = fmt.Sprintf("▶ Resume ep %d", lib.NextEp(c.ID))
		if l := leftLabel(lib.ResumeAt(c.ID, lib.NextEp(c.ID))); l != "" {
			play += " · " + l
		}
	}
	list := "+ My List"
	if lib.InWatchLater(c.ID) {
		list = "✓ In My List"
	}
	playBtn, listBtn, joinBtn := button(play, true, ac), button(list, false, ac), button("Join party", false, ac)
	if y := lipgloss.Height(strings.Join(b, "\n")) + 1; y < heroH {
		x := ox + 24 + 3
		p := h.playFor(c)
		h.m.zone(x, oy+y, lipgloss.Width(playBtn), 1, func() tea.Cmd { return func() tea.Msg { return p } })
		h.m.zone(x+lipgloss.Width(playBtn)+2, oy+y, lipgloss.Width(listBtn), 1, func() tea.Cmd { return h.key("w") })
		h.m.zone(x+lipgloss.Width(playBtn+listBtn)+4, oy+y, lipgloss.Width(joinBtn), 1, h.m.openJoin)
	}
	b = append(b, "", playBtn+"  "+listBtn+"  "+joinBtn)
	right := lipgloss.NewStyle().Height(heroH).MaxHeight(heroH).Render(strings.Join(b, "\n"))
	return lipgloss.JoinHorizontal(lipgloss.Top, cover, "   ", right)
}

func (h *home) View(w, height int) string {
	r, c, ok := h.focused()
	if !ok {
		switch {
		case h.trendErr != nil && h.popErr != nil:
			return "\n " + errStyle.Render("offline — your lists still work") +
				dimStyle.Render("\n\n Nothing saved yet. Press / to search once you're back online.")
		case !h.trendDone || !h.popDone:
			return "\n " + spinView(h.m) + dimStyle.Render(" Loading shows…")
		}
		return "\n " + dimStyle.Render("Nothing here yet — press / to search.")
	}
	rows := h.rows()
	rowH := 1 + cardH
	var parts []string
	y := 0 // body line where the next part starts, for click zones
	add := func(s string) {
		parts = append(parts, s)
		y += lipgloss.Height(s)
	}
	avail := height
	if height >= heroH+2+rowH {
		add(h.hero(c, r.cw, w-2, 1, 0))
		add("")
		avail -= heroH + 1
	}
	if h.trendErr != nil || h.popErr != nil {
		add(errStyle.Render("offline — your lists still work"))
		avail--
	}
	fits := max(1, avail/rowH)
	from, to := window(h.row, len(rows), fits)
	if h.row >= fits { // keep the focused row as the last visible one
		from, to = h.row-fits+1, h.row+1
	}
	for i := from; i < to; i++ {
		col := -1
		if i == h.row {
			col = h.col
		}
		add(h.m.rowStrip(rows[i].title, rows[i].cards, max(col, 0), i == h.row, w-2, 1, y, func(j int) tea.Cmd {
			h.row, h.col = i, j
			return h.key("enter")
		}))
	}
	if to < len(rows) && avail-(to-from)*rowH >= 2 { // peek at the next shelf so users know to scroll
		parts = append(parts, "", dimStyle.Render(rows[to].title+" ↓"))
	}
	return lipgloss.NewStyle().PaddingLeft(1).Render(strings.Join(parts, "\n"))
}

func (h *home) Hints() string {
	return "←→↑↓ move · enter select · o details · w My List · J join party · / search · s settings · ? help · q quit"
}
