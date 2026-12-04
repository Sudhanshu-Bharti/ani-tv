package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/library"
)

// msgModal shows a message. locked (now playing) ignores every key so mpv
// can't be orphaned; otherwise esc closes it.
type msgModal struct {
	title, text string
	cover       string
	locked      bool
	m           *Model
}

func (d *msgModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && !d.locked && (k.String() == "esc" || k.String() == "enter") {
		return nil, nil
	}
	return d, nil
}

func (d *msgModal) View(w, h int) string {
	textW := min(70, w-4)
	body := titleStyle.Render(d.title) + "\n\n" + lipgloss.NewStyle().Width(textW).Render(d.text)
	if d.cover != "" && d.m != nil {
		return lipgloss.JoinHorizontal(lipgloss.Top, d.m.art(d.cover, artW, artH, true), "   ", body)
	}
	return body
}

func (d *msgModal) Hints() string {
	if d.locked {
		return "close mpv to come back · ctrl+c force quit"
	}
	return "esc close"
}

func errModal(title, text string) *msgModal {
	return &msgModal{title: title, text: errStyle.Render(text)}
}

// pickerModal asks which ani-cli result is the show when matching isn't sure.
type pickerModal struct {
	p       playMsg
	query   string
	results []anicli.Result
	cur     int
}

func (s *pickerModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch k.String() {
	case "esc":
		return nil, nil
	case "enter":
		r := s.results[s.cur]
		mt := library.Match{Query: s.query, Index: r.Index, Title: r.Title, Episodes: r.Episodes}
		p := s.p
		return s, func() tea.Msg { return pickedMsg{p, mt} }
	}
	s.cur = listMove(k.String(), s.cur, len(s.results))
	return s, nil
}

func (s *pickerModal) View(w, h int) string {
	lines := []string{titleStyle.Render("Which one is it?"),
		dimStyle.Render("ani-cli found several matches for " + s.p.Title + ". Your pick is remembered."), ""}
	from, to := window(s.cur, len(s.results), max(3, h-6))
	for i := from; i < to; i++ {
		lines = append(lines, row(i == s.cur, fit(s.results[i].Title, min(70, w-6))))
	}
	return strings.Join(lines, "\n")
}

func (s *pickerModal) Hints() string { return "↑↓ move · enter pick · esc cancel" }

// helpModal lists every key.
type helpModal struct{}

var helpKeys = [][2]string{
	{"tab / 1 2 3", "Home · Search · My List"},
	{"/", "search"},
	{"←→↑↓  hjkl", "browse"},
	{"enter", "play (Continue watching) or open"},
	{"o", "open show page"},
	{"w", "add / remove from My List"},
	{"p", "play next episode (show page)"},
	{"d", "switch sub / dub for a show"},
	{"r", "re-match: wrong show played"},
	{"J / K", "scroll synopsis"},
	{"[ ]", "switch My List tabs"},
	{"s", "settings"},
	{"esc", "back / close"},
	{"q", "quit"},
}

func (helpModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && slices.Contains([]string{"esc", "?", "q", "enter"}, k.String()) {
		return nil, nil
	}
	return helpModal{}, nil
}

func (helpModal) View(w, h int) string {
	lines := []string{titleStyle.Render("Keys"), ""}
	for _, k := range helpKeys {
		lines = append(lines, selStyle.Render(fmt.Sprintf("%-13s", k[0]))+"  "+k[1])
	}
	return strings.Join(lines, "\n")
}

func (helpModal) Hints() string { return "esc close" }

// settingsModal edits defaults; every change is saved immediately.
type settingsModal struct {
	m   *Model
	row int
}

var qualities = []string{"best", "1080p", "720p", "480p"}

func (s *settingsModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	set := &s.m.d.Lib.Settings
	switch ks := k.String(); ks {
	case "esc", "s", "enter":
		return nil, nil
	case "up", "k", "down", "j":
		s.row = 1 - s.row
	case "left", "h", "right", "l":
		step := 1
		if ks == "left" || ks == "h" {
			step = len(qualities) - 1
		}
		if s.row == 0 {
			set.Dub = !set.Dub
		} else {
			i := max(0, slices.Index(qualities, set.Quality))
			set.Quality = qualities[(i+step)%len(qualities)]
		}
		s.m.save()
	}
	return s, nil
}

func (s *settingsModal) View(w, h int) string {
	set := s.m.d.Lib.Settings
	opt := func(names []string, cur string) string {
		var parts []string
		for _, n := range names {
			if n == cur {
				parts = append(parts, button(n, true, accent))
			} else {
				parts = append(parts, dimStyle.Render(" "+n+" "))
			}
		}
		return strings.Join(parts, " ")
	}
	audio := "sub"
	if set.Dub {
		audio = "dub"
	}
	label := func(i int, s2 string) string {
		if i == s.row {
			return selStyle.Render("▸ " + s2)
		}
		return "  " + s2
	}
	return strings.Join([]string{
		titleStyle.Render("Settings"), "",
		label(0, fmt.Sprintf("%-15s", "Default audio")) + opt([]string{"sub", "dub"}, audio),
		"",
		label(1, fmt.Sprintf("%-15s", "Quality")) + opt(qualities, set.Quality),
		"", dimStyle.Render("Per-show sub/dub: press d on a show page."),
	}, "\n")
}

func (s *settingsModal) Hints() string { return "↑↓ choose · ←→ change · esc close" }
