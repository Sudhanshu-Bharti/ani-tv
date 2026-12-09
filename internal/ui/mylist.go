package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var listTabs = []string{"Watching", "Watch later", "Completed", "History"}

const historyTab = 3

type myList struct {
	m         *Model
	tab       int
	cur       int
	cols      int
	filter    textinput.Model
	filtering bool // the filter box has the keyboard
}

func newMyList(m *Model) *myList {
	in := textinput.New()
	in.Prompt = "🔎 "
	in.Placeholder = "type part of a name…"
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	return &myList{m: m, cols: 1, filter: in}
}

func (v *myList) Capturing() bool { return v.filtering }

func (v *myList) showCard(id int, sub string) card {
	c := card{ID: id, Sub: sub, Title: fmt.Sprint(id)}
	if s := v.m.d.Lib.Shows[id]; s != nil {
		c.URL, c.Color, c.Title = s.Cover, s.Color, s.Title
	}
	return c
}

func (v *myList) cards() []card {
	lib := v.m.d.Lib
	var out []card
	switch v.tab {
	case 0:
		for _, s := range lib.ContinueWatching() {
			c := v.showCard(s.ID, fmt.Sprintf("next ep %d", lib.NextEp(s.ID)))
			if s.Total > 0 {
				c.Pct = float64(len(s.Watched)) / float64(s.Total)
			}
			out = append(out, c)
		}
	case 1:
		for _, id := range lib.WatchLater {
			out = append(out, v.showCard(id, ""))
		}
	case 2:
		for _, id := range lib.Completed {
			out = append(out, v.showCard(id, "✓ completed"))
		}
	case historyTab:
		now := time.Now()
		for _, h := range slices.Backward(lib.History) {
			c := v.showCard(h.ShowID, fmt.Sprintf("ep %d · %s", h.Ep, ago(h.At, now)))
			c.Title = h.Title
			out = append(out, c)
		}
	}
	if q := strings.ToLower(strings.TrimSpace(v.filter.Value())); q != "" {
		out = slices.DeleteFunc(out, func(c card) bool { return !strings.Contains(strings.ToLower(c.Title), q) })
	}
	return out
}

func (v *myList) Update(msg tea.Msg) (screen, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return v, nil
	}
	if v.filtering {
		switch k.String() {
		case "enter", "down":
			v.filtering = false
			v.filter.Blur()
		case "esc":
			v.filtering = false
			v.filter.Blur()
			v.filter.SetValue("")
		default:
			var cmd tea.Cmd
			v.filter, cmd = v.filter.Update(k)
			v.cur = 0
			return v, cmd
		}
		return v, nil
	}
	cards := v.cards()
	switch ks := k.String(); ks {
	case "f":
		v.filtering = true
		return v, v.filter.Focus()
	case "esc":
		v.filter.SetValue("")
		v.cur = 0
	case "[":
		v.tab, v.cur = (v.tab+len(listTabs)-1)%len(listTabs), 0
	case "]":
		v.tab, v.cur = (v.tab+1)%len(listTabs), 0
	case "enter":
		if len(cards) > 0 {
			id := cards[v.cur].ID
			return v, func() tea.Msg { return openShowMsg{id} }
		}
	default:
		cols := v.cols
		if v.tab == historyTab {
			cols = 1
		}
		v.cur = gridMove(ks, v.cur, len(cards), cols)
	}
	return v, nil
}

func (v *myList) View(w, h int) string {
	names, under := tabs(listTabs, v.tab)
	x := 1
	for i, n := range listTabs {
		cw := lipgloss.Width(n) + 2
		v.m.zone(x, 0, cw, 2, func() tea.Cmd {
			v.tab, v.cur = i, 0
			return nil
		})
		x += cw + 1
	}
	head := names + "\n" + under
	if v.filtering || v.filter.Value() != "" {
		v.filter.SetWidth(min(40, w-8))
		head += "\n" + v.filter.View()
	}
	top := lipgloss.Height(head) + 1
	cards := v.cards()
	v.cols = gridCols(w - 2)
	open := func(i int) tea.Cmd {
		v.cur = i
		id := cards[i].ID
		return func() tea.Msg { return openShowMsg{id} }
	}
	var body string
	switch {
	case len(cards) == 0 && v.filter.Value() != "":
		body = dimStyle.Render("No shows match “" + v.filter.Value() + "”. esc clears the filter.")
	case len(cards) == 0:
		body = dimStyle.Render("Nothing here yet. " + emptyTips[v.tab])
	case v.tab == historyTab:
		body = v.history(cards, w-2, h-top, top, open)
	default:
		body = v.m.grid(cards, v.cur, w-2, h-top, 1, top, open)
	}
	return lipgloss.NewStyle().PaddingLeft(1).Render(head + "\n\n" + body)
}

// history is a list: small cover, title, "ep N · when".
func (v *myList) history(cards []card, w, h, top int, onClick func(int) tea.Cmd) string {
	const thumbW, thumbH = 6, 4
	from, to := window(v.cur, len(cards), max(1, h/(thumbH+1)))
	var rows []string
	for i := from; i < to; i++ {
		c := cards[i]
		title := lipgloss.NewStyle().Bold(true)
		if i == v.cur {
			title = title.Foreground(accentFor(c.Color))
		}
		// the ▸ marker sits right of the thumbnail: changes left of an image would erase it
		marker := "  "
		if i == v.cur {
			marker = selStyle.Render("▸ ")
		}
		text := marker + title.Render(fit(c.Title, w-thumbW-6)) + "\n  " + dimStyle.Render(c.Sub)
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, "  ", v.m.art(c.URL, thumbW, thumbH, true), "  ", text))
		v.m.zone(1, top+(i-from)*thumbH, w, thumbH, func() tea.Cmd { return onClick(i) })
	}
	return strings.Join(rows, "\n")
}

func (v *myList) Hints() string {
	if v.filtering {
		return "type to filter · enter done · esc clear"
	}
	return "[ ] switch tab · ←→↑↓ move · enter details · f filter · tab switch page · q quit"
}

// emptyTips say how a show gets onto each tab, in listTabs order.
var emptyTips = []string{
	"Play any episode and the show appears here. Press / to find one.",
	"Press w on a show to save it for later.",
	"Shows you finish appear here.",
	"Every episode you play is listed here.",
}

func ago(t, now time.Time) string {
	d := now.Sub(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}
