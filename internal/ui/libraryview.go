package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

var libTabs = []string{"Watching", "Watch later", "Completed", "History"}

type libItem struct {
	id    int
	label string
}

type libraryView struct {
	m   *Model
	tab int
	cur int
}

func newLibraryView(m *Model) *libraryView { return &libraryView{m: m} }

func (v *libraryView) items() []libItem {
	lib := v.m.d.Lib
	title := func(id int) string {
		if s := lib.Shows[id]; s != nil {
			return s.Title
		}
		return fmt.Sprint(id)
	}
	var out []libItem
	switch v.tab {
	case 0:
		for _, s := range lib.ContinueWatching() {
			out = append(out, libItem{s.ID, fmt.Sprintf("%s · next ep %d", s.Title, s.LastEp+1)})
		}
	case 1:
		for _, id := range lib.WatchLater {
			out = append(out, libItem{id, title(id)})
		}
	case 2:
		for _, id := range lib.Completed {
			out = append(out, libItem{id, title(id)})
		}
	case 3:
		now := time.Now()
		for _, h := range slices.Backward(lib.History) {
			out = append(out, libItem{h.ShowID, fmt.Sprintf("%s · ep %d · %s", h.Title, h.Ep, ago(h.At, now))})
		}
	}
	return out
}

func (v *libraryView) Update(msg tea.Msg) (screen, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return v, nil
	}
	switch ks := k.String(); ks {
	case "left", "h":
		v.tab, v.cur = (v.tab+len(libTabs)-1)%len(libTabs), 0
	case "right", "l":
		v.tab, v.cur = (v.tab+1)%len(libTabs), 0
	case "enter":
		if items := v.items(); len(items) > 0 {
			id := items[v.cur].id
			return v, func() tea.Msg { return openShowMsg{id} }
		}
	default:
		v.cur = listMove(ks, v.cur, len(v.items()))
	}
	return v, nil
}

func (v *libraryView) View(w, h int) string {
	var tabs []string
	for i, t := range libTabs {
		if i == v.tab {
			tabs = append(tabs, navActive.Render("["+t+"]"))
		} else {
			tabs = append(tabs, navIdle.Render(" "+t+" "))
		}
	}
	lines := []string{"", strings.Join(tabs, " "), ""}
	items := v.items()
	if len(items) == 0 {
		lines = append(lines, dimStyle.Render("  Nothing here yet."))
	}
	from, to := window(v.cur, len(items), h-len(lines))
	for i := from; i < to; i++ {
		lines = append(lines, row(i == v.cur, items[i].label))
	}
	return strings.Join(lines, "\n")
}

func (v *libraryView) Hints() string {
	return "←→ tabs · ↑↓ move · enter open · tab switch · q quit"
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
