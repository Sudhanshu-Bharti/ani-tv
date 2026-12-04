package ui

import (
	"testing"
	"time"
)

func TestMyListTabs(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.MarkWatched(1, "Done Show", 12, 12, t0)
	d.Lib.MarkWatched(2, "Mid Show", 12, 3, t0)
	m := send(start(t, d), key("3"))
	wantNav(t, m, 2)
	mustContain(t, m, "Watching", "Mid Show", "next ep 4")
	m = send(m, key("]"))
	m = send(m, key("]"))
	mustContain(t, m, "Done Show")
	m = send(m, key("]"))
	mustContain(t, m, "Mid Show", "ep 3 · ")
	m = send(m, key("["))
	mustContain(t, m, "Done Show")
}

func TestMyListEnterOpensShow(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.MarkWatched(frierenID, "Frieren", 28, 3, t0)
	m := send(start(t, d), key("3"))
	m = send(m, key("enter"))
	mustContain(t, m, "★ 9.0", "Killing Magic")
}

func TestMyListEmptyTab(t *testing.T) {
	d, _ := testDeps(t)
	m := send(start(t, d), key("3"))
	mustContain(t, m, "Nothing here yet")
}

func TestAgo(t *testing.T) {
	now := t0.Add(3 * time.Hour)
	for in, want := range map[time.Time]string{
		now.Add(-30 * time.Second): "just now",
		now.Add(-5 * time.Minute):  "5m ago",
		now.Add(-3 * time.Hour):    "3h ago",
		now.Add(-50 * time.Hour):   "2d ago",
	} {
		if got := ago(in, now); got != want {
			t.Errorf("ago(%v) = %q, want %q", now.Sub(in), got, want)
		}
	}
}
