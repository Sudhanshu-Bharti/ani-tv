package ui

import (
	"strings"
	"testing"

	"ani-tv/internal/library"
)

func TestRoomRoundTrip(t *testing.T) {
	id, ep, ok := parseRoom(newRoom(154587, 20))
	if !ok || id != 154587 || ep != 20 {
		t.Fatalf("got %d %d %v", id, ep, ok)
	}
	for _, bad := range []string{"", "anitv-1-2", "anitv-x-2-abc", "anitv-1-0-abc", "other-1-2-abc"} {
		if _, _, ok := parseRoom(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestHostWatchParty(t *testing.T) {
	d, fp := testDeps(t)
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	m := send(start(t, d), openShowMsg{frierenID})
	m = send(m, key("P"))
	mustContain(t, m, "Watch parties need Syncplay")
	if len(fp.opts) != 0 {
		t.Fatal("played without Syncplay")
	}

	d.CanParty = true
	m = send(start(t, d), openShowMsg{frierenID})
	send(m, key("P"))
	if len(fp.opts) != 1 || !strings.HasPrefix(fp.opts[0].Room, "anitv-154587-1-") || fp.opts[0].Name == "" {
		t.Fatalf("party not started: %+v", fp.opts)
	}
}

func TestJoinWatchParty(t *testing.T) {
	d, fp := testDeps(t)
	d.CanParty = true
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	d.Join = "anitv-154587-3-ab12c"
	start(t, d)
	if len(fp.opts) != 1 || fp.opts[0].Room != d.Join || fp.opts[0].Ep != 3 {
		t.Fatalf("did not join: %+v", fp.opts)
	}

	d.Join = "nonsense"
	mustContain(t, start(t, d), "That isn't an ani-tv invite")
}

func TestJoinFromHome(t *testing.T) {
	d, fp := testDeps(t)
	d.CanParty = true
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	m := send(start(t, d), key("J"))
	mustContain(t, m, "Join a watch party")
	m = send(typeText(m, "hello"), key("enter"))
	mustContain(t, m, "isn't an ani-tv invite")
	if len(fp.opts) != 0 {
		t.Fatal("played a bad invite")
	}
	m = send(start(t, d), key("J"))
	send(typeText(m, "ani-tv join anitv-154587-4-ab12c"), key("enter"))
	if len(fp.opts) != 1 || fp.opts[0].Room != "anitv-154587-4-ab12c" || fp.opts[0].Ep != 4 {
		t.Fatalf("did not join: %+v", fp.opts)
	}
}
