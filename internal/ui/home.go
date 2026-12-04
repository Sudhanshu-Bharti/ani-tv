package ui

import (
	"context"
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anilist"
)

type trendingMsg struct {
	media []anilist.Media
	err   error
}

func loadTrending(c *anilist.Client) tea.Cmd {
	return func() tea.Msg {
		ms, err := c.Trending(context.Background())
		return trendingMsg{ms, err}
	}
}

type homeItem struct {
	section string
	label   string
	id      int
	title   string
	play    *playMsg // non-nil: Enter plays directly
}

type home struct {
	m        *Model
	cur      int
	trending []anilist.Media
	trendErr error
	loaded   bool
}

func newHome(m *Model) *home { return &home{m: m} }

func (h *home) items() []homeItem {
	lib := h.m.d.Lib
	var out []homeItem
	for _, s := range lib.ContinueWatching() {
		ep := lib.NextEp(s.ID)
		total := "?"
		if s.Total > 0 {
			total = fmt.Sprint(s.Total)
		}
		out = append(out, homeItem{
			section: "Continue watching", id: s.ID, title: s.Title,
			label: fmt.Sprintf("%s  ·  ep %d / %s  ▶", s.Title, ep, total),
			play:  &playMsg{ID: s.ID, Title: s.Title, Titles: []string{s.Title}, Total: s.Total, Ep: ep},
		})
	}
	for _, id := range lib.WatchLater {
		t := ""
		if s := lib.Shows[id]; s != nil {
			t = s.Title
		}
		out = append(out, homeItem{section: "Watch later", id: id, title: t, label: t})
	}
	for _, md := range h.trending {
		label := md.Name()
		if md.AverageScore > 0 {
			label += dimStyle.Render(fmt.Sprintf("  ★ %.1f", float64(md.AverageScore)/10))
		}
		out = append(out, homeItem{section: "Trending", id: md.ID, title: md.Name(), label: label})
	}
	return out
}

func (h *home) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch msg := msg.(type) {
	case trendingMsg:
		h.trending, h.trendErr, h.loaded = msg.media, msg.err, true
	case tea.KeyPressMsg:
		items := h.items()
		ks := msg.String()
		h.cur = listMove(ks, h.cur, len(items))
		if len(items) == 0 {
			return h, nil
		}
		it := items[h.cur]
		switch ks {
		case "enter":
			if it.play != nil {
				p := *it.play
				return h, func() tea.Msg { return p }
			}
			return h, func() tea.Msg { return openShowMsg{it.id} }
		case "o", "right", "l":
			return h, func() tea.Msg { return openShowMsg{it.id} }
		case "w":
			h.m.d.Lib.ToggleWatchLater(it.id, it.title)
			h.m.save()
		}
	}
	return h, nil
}

func (h *home) View(w, height int) string {
	items := h.items()
	h.cur = max(0, min(h.cur, len(items)-1))
	var lines []string
	section := func(name string) {
		lines = append(lines, sectionStyle.Render(name))
	}
	idx, focus := 0, 0
	for _, name := range []string{"Continue watching", "Watch later", "Trending"} {
		section(name)
		n := 0
		for idx < len(items) && items[idx].section == name {
			if idx == h.cur {
				focus = len(lines)
			}
			lines = append(lines, row(idx == h.cur, items[idx].label))
			idx++
			n++
		}
		if n > 0 {
			continue
		}
		switch {
		case name == "Continue watching":
			lines = append(lines, dimStyle.Render("  Nothing in progress — pick something below or press / to search"))
		case name == "Watch later":
			lines = append(lines, dimStyle.Render("  Empty — press w on any show to save it here"))
		case h.trendErr != nil:
			lines = append(lines, errStyle.Render("  offline — your lists still work"))
		case !h.loaded:
			lines = append(lines, dimStyle.Render("  Loading…"))
		}
	}
	from, to := window(focus, len(lines), height)
	return strings.Join(lines[from:to], "\n")
}

func (h *home) Hints() string {
	return "↑↓ move · enter play/open · o open · w watch later · / search · tab switch · q quit"
}
