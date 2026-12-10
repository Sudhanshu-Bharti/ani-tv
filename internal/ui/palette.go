package ui

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/library"
)

// command is one palette entry. key is what it presses; on lists the pages
// it works on ("" = anywhere). Global ones have do instead, since pressing
// their key while a text box has focus would type it.
type command struct {
	name, key, on string
	do            func(m *Model) tea.Cmd
}

var commands = []command{
	{name: "Home", key: "1", do: func(m *Model) tea.Cmd { return m.switchNav(0) }},
	{name: "Search", key: "2", do: func(m *Model) tea.Cmd { return m.switchNav(1) }},
	{name: "My List", key: "3", do: func(m *Model) tea.Cmd { return m.switchNav(2) }},
	{name: "Play the next episode", key: "p", on: "show"},
	{name: "Go to episode…", key: "g", on: "show"},
	{name: "Download this episode", key: "D", on: "show"},
	{name: "Start a watch party", key: "P", on: "show"},
	{name: "Join a watch party", key: "J", on: "home"},
	{name: "Add to / remove from My List", key: "w", on: "home show search"},
	{name: "Switch sub / dub for this show", key: "d", on: "show"},
	{name: "Wrong show played: re-match", key: "r", on: "show"},
	{name: "Previous season", key: "[", on: "show"},
	{name: "Next season", key: "]", on: "show"},
	{name: "Browse by genre", key: "g", on: "search"},
	{name: "Browse by season", key: "y", on: "search"},
	{name: "Previous My List tab", key: "[", on: "mylist"},
	{name: "Next My List tab", key: "]", on: "mylist"},
	{name: "Filter My List by name", key: "f", on: "mylist"},
	{name: "Settings", key: "s", do: func(m *Model) tea.Cmd { m.modal = &settingsModal{m: m}; return nil }},
	{name: "All keys", key: "?", do: func(m *Model) tea.Cmd { m.modal = helpModal{}; return nil }},
	{name: "Quit", key: "q", do: func(*Model) tea.Cmd { return tea.Quit }},
}

// paletteItem is a row: a command, a show to open, or a search to run.
type paletteItem struct {
	name, right string
	run         tea.Msg // sent once the palette has closed
}

type paletteRunMsg struct{ c command }
type paletteSearchMsg struct{ q string }

type paletteModal struct {
	m     *Model
	in    textinput.Model
	items []paletteItem // everything on offer here, before filtering
	shown []paletteItem
	cur   int
}

func (m *Model) openPalette() tea.Cmd {
	in := textinput.New()
	in.Placeholder = "Type a command or a show…"
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	focus := in.Focus()
	p := &paletteModal{m: m, in: in, items: m.paletteItems()}
	p.filter()
	m.modal = p
	return focus
}

// paletteItems are the commands that work here, then your shows, latest first.
func (m *Model) paletteItems() []paletteItem {
	page := pageKind(m.top())
	capturing := false
	if c, ok := m.top().(capturer); ok {
		capturing = c.Capturing()
	}
	var out []paletteItem
	for _, c := range commands {
		if c.do == nil && (capturing || !slices.Contains(strings.Fields(c.on), page)) {
			continue
		}
		out = append(out, paletteItem{c.name, c.key, paletteRunMsg{c}})
	}
	if m.newVersion != "" {
		out = append(out, paletteItem{"How to update to " + m.newVersion, "U", paletteRunMsg{command{key: "U", do: func(m *Model) tea.Cmd {
			m.modal = &msgModal{m: m, title: "ani-tv " + m.newVersion + " is out", text: upgradeText(m.d.UpgradeCmd), copyText: m.d.UpgradeCmd}
			return nil
		}}}})
	}
	shows := slices.SortedFunc(maps.Values(m.d.Lib.Shows), func(a, b *library.Show) int {
		return cmp.Or(b.UpdatedAt.Compare(a.UpdatedAt), strings.Compare(a.Title, b.Title))
	})
	for _, s := range shows {
		out = append(out, paletteItem{s.Title, "show", openShowMsg{s.ID}})
	}
	return out
}

// pageKind names the page s for the commands' on lists.
func pageKind(s screen) string {
	switch s.(type) {
	case *home:
		return "home"
	case *show:
		return "show"
	case *search:
		return "search"
	case *myList:
		return "mylist"
	}
	return ""
}

// filter keeps the rows holding every typed word, then offers an AniList search.
func (p *paletteModal) filter() {
	q := strings.TrimSpace(p.in.Value())
	words := strings.Fields(strings.ToLower(q))
	p.shown = p.shown[:0]
	for _, it := range p.items {
		name := strings.ToLower(it.name)
		if !slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(name, w) }) {
			p.shown = append(p.shown, it)
		}
	}
	if q != "" {
		p.shown = append(p.shown, paletteItem{"Search AniList for “" + q + "”", "enter", paletteSearchMsg{q}})
	}
	p.cur = min(p.cur, max(0, len(p.shown)-1))
}

func (p *paletteModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch ks := k.String(); ks {
		case "esc", "ctrl+k":
			return nil, nil
		case "enter":
			if len(p.shown) == 0 {
				return p, nil
			}
			run := p.shown[p.cur].run
			return nil, func() tea.Msg { return run }
		case "up", "ctrl+p":
			p.cur = listMove("up", p.cur, len(p.shown))
			return p, nil
		case "down", "ctrl+n":
			p.cur = listMove("down", p.cur, len(p.shown))
			return p, nil
		}
	}
	var cmd tea.Cmd
	p.in, cmd = p.in.Update(msg)
	p.filter()
	return p, cmd
}

func (p *paletteModal) View(w, h int) string {
	width := min(64, w-8)
	p.in.SetWidth(width - 4)
	lines := []string{p.in.View(), ""}
	from, to := window(p.cur, len(p.shown), max(3, min(12, h-8)))
	for i := from; i < to; i++ {
		it := p.shown[i]
		right := dimStyle.Render(it.right)
		lines = append(lines, row(i == p.cur, fit(it.name, width-4-len(it.right)))+" "+right)
	}
	if len(p.shown) == 0 {
		lines = append(lines, dimStyle.Render("Nothing matches."))
	}
	return strings.Join(lines, "\n")
}

func (p *paletteModal) Hints() string {
	return "type to filter · ↑↓ choose · enter run · esc close"
}
