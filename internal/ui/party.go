package ui

import (
	"crypto/rand"
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"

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
