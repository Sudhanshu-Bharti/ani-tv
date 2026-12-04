package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var listTabs = []string{"Watching", "Watch later", "Completed", "History"}

const historyTab = 3

type myList struct {
	m    *Model
	tab  int
	cur  int
	cols int
}

func newMyList(m *Model) *myList { return &myList{m: m, cols: 1} }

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
			out = append(out, v.showCard(s.ID, fmt.Sprintf("next ep %d", s.LastEp+1)))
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
	return out
}

func (v *myList) Update(msg tea.Msg) (screen, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return v, nil
	}
	cards := v.cards()
	switch ks := k.String(); ks {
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
	head := names + "\n" + under + dimStyle.Render("   [ ] switch")
	cards := v.cards()
	v.cols = gridCols(w - 2)
	var body string
	switch {
	case len(cards) == 0:
		body = dimStyle.Render("Nothing here yet.")
	case v.tab == historyTab:
		body = v.history(cards, w-2, h-3)
	default:
		body = v.m.grid(cards, v.cur, w-2, h-3)
	}
	return lipgloss.NewStyle().PaddingLeft(1).Render(head + "\n\n" + body)
}

// history is a list: small cover, title, "ep N · when".
func (v *myList) history(cards []card, w, h int) string {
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
	}
	return strings.Join(rows, "\n")
}

func (v *myList) Hints() string {
	return "[ ] tabs · ←→↑↓ browse · enter open · tab switch · q quit"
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
