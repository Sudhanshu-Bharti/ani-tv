package ui

import (
	"crypto/rand"
	"fmt"
	"os"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anicli"
)

// A room names the show and episode, so `ani-tv join <room>` knows what to play:
// anitv-<anilist id>-<episode>-<random>.
func newRoom(id, ep int) string {
	return fmt.Sprintf("anitv-%d-%d-%s", id, ep, strings.ToLower(rand.Text()[:5]))
}

func parseRoom(room string) (id, ep int, ok bool) {
	parts := strings.Split(strings.TrimSpace(room), "-")
	if len(parts) != 4 || parts[0] != "anitv" || parts[3] == "" {
		return 0, 0, false
	}
	id, err1 := strconv.Atoi(parts[1])
	ep, err2 := strconv.Atoi(parts[2])
	return id, ep, err1 == nil && err2 == nil && id > 0 && ep > 0
}

// canParty shows why a watch party can't start, or returns true.
func (m *Model) canParty() bool {
	if m.d.CanParty {
		return true
	}
	m.modal = errModal("Watch parties need Syncplay",
		"Syncplay keeps everyone's video in sync. Install it from syncplay.pl, then try again.")
	return false
}

// partyName is what the others in the room see.
func (m *Model) partyName() string {
	if m.account.Name != "" {
		return m.account.Name
	}
	for _, k := range []string{"USERNAME", "USER"} {
		if v := os.Getenv(k); v != "" {
			return v
		}
	}
	return "ani-tv"
}

func partyText(p playMsg) string {
	return fmt.Sprintf("Episode %d · watch party\n\n", p.Ep) +
		"Send this to your friends (it's copied):\n" + selStyle.Render("ani-tv join "+p.Room) + "\n\n" +
		dimStyle.Render("No ani-tv? In Syncplay, join room "+p.Room+" on "+anicli.SyncplayServer+".\n"+
			"Chat: press enter in mpv. Close mpv to leave.")
}

type joinMsg struct{ room string }

// join opens the room's show; play starts once it has loaded.
func (m *Model) join(room string) tea.Cmd {
	id, ep, ok := parseRoom(room)
	if !ok {
		m.modal = errModal("That isn't an ani-tv invite", "Invites look like: ani-tv join anitv-154587-20-x7k2")
		return nil
	}
	if !m.canParty() {
		return nil
	}
	s, cmd := newShow(m, id)
	s.(*show).party = &playMsg{Room: room, Ep: ep}
	m.push(s)
	return cmd
}

// joinModal takes an invite pasted inside ani-tv.
type joinModal struct {
	m       *Model
	in      textinput.Model
	problem string
	btnY    int // line of the Join / Cancel buttons, for clicks
}

func (m *Model) openJoin() tea.Cmd {
	in := textinput.New()
	in.Placeholder = "ani-tv join anitv-…"
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	focus := in.Focus() // before the copy below, or the dialog's input isn't focused
	m.modal = &joinModal{m: m, in: in}
	return focus
}

func (d *joinModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch k.String() {
		case "esc":
			return nil, nil
		case "enter":
			f := strings.Fields(d.in.Value()) // the whole "ani-tv join <room>" line works too
			if len(f) == 0 {
				return d, nil
			}
			room := f[len(f)-1]
			if _, _, ok := parseRoom(room); !ok {
				d.problem = "That isn't an ani-tv invite. Paste the line your friend sent."
				return d, nil
			}
			return nil, func() tea.Msg { return joinMsg{room} }
		}
	}
	var cmd tea.Cmd
	d.in, cmd = d.in.Update(msg)
	return d, cmd
}

func (d *joinModal) View(w, h int) string {
	textW := min(70, w-4)
	d.in.SetWidth(textW - 4)
	text := lipgloss.NewStyle().Width(textW).Render
	rows := []string{titleStyle.Render("Join a watch party"), "",
		text("Paste the invite your friend sent. The episode starts in sync with theirs."), "", d.in.View()}
	if d.problem != "" {
		rows = append(rows, "", errStyle.Render(text(d.problem)))
	}
	rows = append(rows, "")
	d.btnY = lipgloss.Height(strings.Join(rows, "\n"))
	rows = append(rows, okCancel("Join"))
	return strings.Join(rows, "\n")
}

func (d *joinModal) Click(x, y int) (overlay, tea.Cmd) {
	if k, ok := okCancelAt(x, "Join"); ok && y == d.btnY {
		return d.Update(k)
	}
	return d, nil
}

func (d *joinModal) Hints() string { return "enter join · esc cancel" }
