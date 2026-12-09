package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// tick is tea.Tick, swappable so tests never sleep.
var tick = tea.Tick

// overlay is a dialog drawn over the dimmed page; it receives all keys.
// Returning a nil overlay from Update closes it.
type overlay interface {
	Update(tea.Msg) (overlay, tea.Cmd)
	View(w, h int) string
	Hints() string
}

type toastExpireMsg struct{ seq int }

type imgLoadedMsg struct{ url string }

// notify shows a short message in the top-right corner for 2 seconds.
func (m *Model) notify(text string) tea.Cmd {
	m.toastSeq++
	m.toast = text
	seq := m.toastSeq
	return tick(2*time.Second, func(time.Time) tea.Msg { return toastExpireMsg{seq} })
}

func (m *Model) loadImg(url string) tea.Cmd {
	st := m.d.Img
	return func() tea.Msg {
		st.Load(context.Background(), url) // failure keeps the placeholder; not retried
		return imgLoadedMsg{url}
	}
}

// clicker is a dialog that takes clicks; x, y are relative to its content.
type clicker interface {
	Click(x, y int) (overlay, tea.Cmd)
}

// okCancel is a dialog's clickable button row; okCancelAt maps a click on it to a key.
func okCancel(ok string) string {
	return button(ok, true, accent) + "  " + button("Cancel", false, accent)
}

func okCancelAt(x int, ok string) (tea.KeyPressMsg, bool) {
	okW := lipgloss.Width(button(ok, true, accent))
	switch {
	case x >= 0 && x < okW:
		return keyEnter, true
	case x >= okW+2 && x < okW+2+lipgloss.Width(button("Cancel", false, accent)):
		return keyEsc, true
	}
	return tea.KeyPressMsg{}, false
}

var modalStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).BorderForeground(accent).
	Padding(1, 2)

var toastStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).BorderForeground(success).
	Padding(0, 1).Foreground(success)

// compose draws the modal (centred, page dimmed behind) and toast over base.
func (m *Model) compose(base string, w, h int) string {
	layers := []*lipgloss.Layer{}
	if m.modal != nil {
		base = dimStyle.Render(ansi.Strip(base))
		box := modalStyle.Render(m.modal.View(w-8, h-6))
		x := max(0, (w-lipgloss.Width(box))/2)
		y := max(0, (h-lipgloss.Height(box))/2)
		m.modalBox = [4]int{x, y, lipgloss.Width(box), lipgloss.Height(box)}
		layers = append(layers, lipgloss.NewLayer(box).X(x).Y(y).Z(1))
	}
	if m.toast != "" {
		t := toastStyle.Render(m.toast)
		layers = append(layers, lipgloss.NewLayer(t).X(max(0, w-lipgloss.Width(t)-1)).Y(2).Z(2))
	}
	if len(layers) == 0 {
		return base
	}
	all := append([]*lipgloss.Layer{lipgloss.NewLayer(base)}, layers...)
	return lipgloss.NewCompositor(all...).Render()
}
