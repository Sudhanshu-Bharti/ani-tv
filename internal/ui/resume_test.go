package ui

import (
	"slices"
	"testing"

	"ani-tv/internal/library"
)

func playFrieren(t *testing.T, fp *fakePlayer, d Deps, ep int) {
	t.Helper()
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	p := frierenPlay
	p.Ep = ep
	send(start(t, d), p)
}

func TestEarlyQuitSavesPosition(t *testing.T) {
	d, fp := testDeps(t)
	fp.pos, fp.dur, fp.posOK = 600, 1400, true
	playFrieren(t, fp, d, 4)
	if pos, _ := d.Lib.ResumeAt(frierenID, 4); pos != 600 {
		t.Fatalf("position not saved: %v", pos)
	}
	if d.Lib.NextEp(frierenID) != 4 {
		t.Fatalf("NextEp = %d, want 4 (unfinished)", d.Lib.NextEp(frierenID))
	}
	if len(d.Lib.History) != 0 {
		t.Fatal("unfinished episode went into History")
	}
}

func TestNearEndMarksWatched(t *testing.T) {
	d, fp := testDeps(t)
	fp.pos, fp.dur, fp.posOK = 1350, 1420, true // credits: last 70 s
	playFrieren(t, fp, d, 4)
	if d.Lib.NextEp(frierenID) != 5 {
		t.Fatalf("NextEp = %d, want 5", d.Lib.NextEp(frierenID))
	}
}

func TestNoPositionFallsBackToWatched(t *testing.T) {
	d, fp := testDeps(t) // posOK false: mpv without Lua
	playFrieren(t, fp, d, 4)
	if d.Lib.NextEp(frierenID) != 5 {
		t.Fatalf("NextEp = %d, want 5", d.Lib.NextEp(frierenID))
	}
}

func TestResumePassesStart(t *testing.T) {
	d, fp := testDeps(t)
	d.Lib.SavePosition(frierenID, "Frieren", 28, 4, 600, 1400, t0)
	playFrieren(t, fp, d, 4)
	playFrieren(t, fp, d, 5) // other episodes start from the top
	if !slices.Equal(fp.starts, []float64{600, 0}) {
		t.Fatalf("starts = %v", fp.starts)
	}
}

func TestResumeShownOnHome(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.MarkWatched(7, "Dandadan", 12, 3, t0)
	d.Lib.SavePosition(7, "Dandadan", 12, 4, 600, 1400, t0)
	m := start(t, d)
	mustContain(t, m, "▶ Resume ep 4", "13:20 left")
}

func TestLeftLabel(t *testing.T) {
	for _, c := range []struct {
		pos, dur float64
		want     string
	}{{600, 1400, "13:20 left"}, {0, 3725, "1:02:05 left"}, {10, 0, ""}} {
		if got := leftLabel(c.pos, c.dur); got != c.want {
			t.Errorf("leftLabel(%v,%v) = %q, want %q", c.pos, c.dur, got, c.want)
		}
	}
}

func TestResumeShownOnShowPage(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.SavePosition(frierenID, "Frieren", 28, 1, 600, 1400, t0)
	mustContain(t, openShow(t, d), "▶ Resume ep 1 · 13:20 left")
}
