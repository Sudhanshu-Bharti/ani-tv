package library

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

func newLib(t *testing.T) (*Library, string) {
	t.Helper()
	p := filepath.Join(t.TempDir(), "sub", "library.json")
	l, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	return l, p
}

func TestRoundTrip(t *testing.T) {
	l, p := newLib(t)
	l.MarkWatched(1, "A", 12, 3, t0)
	if err := l.Save(); err != nil {
		t.Fatal(err)
	}
	l2, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if l2.Shows[1].LastEp != 3 || len(l2.History) != 1 {
		t.Fatalf("got %+v history=%d", l2.Shows[1], len(l2.History))
	}
	if l2.Settings.Quality != "best" {
		t.Fatalf("default quality = %q", l2.Settings.Quality)
	}
}

func TestMarkWatchedCompletes(t *testing.T) {
	l, _ := newLib(t)
	l.MarkWatched(1, "A", 12, 12, t0)
	if len(l.Completed) != 1 || l.Completed[0] != 1 {
		t.Fatalf("completed = %v", l.Completed)
	}
	if n := len(l.ContinueWatching()); n != 0 {
		t.Fatalf("continue watching has %d", n)
	}
}

func TestNoCompleteWhenTotalUnknown(t *testing.T) {
	l, _ := newLib(t)
	l.MarkWatched(1, "A", 0, 50, t0)
	if len(l.Completed) != 0 {
		t.Fatalf("completed = %v", l.Completed)
	}
	if n := len(l.ContinueWatching()); n != 1 {
		t.Fatalf("continue watching has %d", n)
	}
}

func TestWatchLaterRemovedOnPlay(t *testing.T) {
	l, _ := newLib(t)
	l.ToggleWatchLater(1, "A")
	if !l.InWatchLater(1) {
		t.Fatal("not added")
	}
	l.MarkWatched(1, "A", 12, 1, t0)
	if l.InWatchLater(1) {
		t.Fatal("still in watch later")
	}
}

func TestNextEp(t *testing.T) {
	l, _ := newLib(t)
	if l.NextEp(9) != 1 {
		t.Fatal("unknown show should start at 1")
	}
	l.MarkWatched(9, "A", 12, 3, t0)
	if l.NextEp(9) != 4 {
		t.Fatalf("NextEp = %d", l.NextEp(9))
	}
}

func TestContinueWatchingOrder(t *testing.T) {
	l, _ := newLib(t)
	l.MarkWatched(1, "Old", 12, 1, t0)
	l.MarkWatched(2, "New", 12, 1, t0.Add(time.Hour))
	cw := l.ContinueWatching()
	if len(cw) != 2 || cw[0].ID != 2 {
		t.Fatalf("order wrong: %v", cw)
	}
}

func TestLoadCorruptBacksUp(t *testing.T) {
	p := filepath.Join(t.TempDir(), "library.json")
	os.WriteFile(p, []byte("{garbage"), 0o644)
	l, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Shows) != 0 {
		t.Fatal("expected empty")
	}
	b, err := os.ReadFile(p + ".bad")
	if err != nil || string(b) != "{garbage" {
		t.Fatalf("backup = %q, %v", b, err)
	}
}

func TestEnsureUsesDefaultDub(t *testing.T) {
	l, _ := newLib(t)
	l.Settings.Dub = true
	if s := l.Ensure(3, "X"); !s.Dub || s.Title != "X" {
		t.Fatalf("got %+v", s)
	}
}

func TestSetArt(t *testing.T) {
	l, p := newLib(t)
	l.SetArt(4, "http://c.jpg", "#abcdef")
	l.SetArt(4, "", "")
	l.Save()
	l2, _ := Load(p)
	if s := l2.Shows[4]; s == nil || s.Cover != "http://c.jpg" || s.Color != "#abcdef" {
		t.Fatalf("got %+v", s)
	}
}

func TestContinueWatchingStableOnTies(t *testing.T) {
	l, _ := newLib(t)
	for id := 1; id <= 8; id++ {
		l.MarkWatched(id, "S", 12, 1, t0)
	}
	for range 20 {
		cw := l.ContinueWatching()
		for i := range cw {
			if cw[i].ID != i+1 {
				t.Fatalf("order not stable: %d at %d", cw[i].ID, i)
			}
		}
	}
}

func TestSavePositionResumes(t *testing.T) {
	l, p := newLib(t)
	l.ToggleWatchLater(1, "A")
	l.SavePosition(1, "A", 12, 1, 600, 1400, t0) // first episode, never finished one
	if l.NextEp(1) != 1 {
		t.Fatalf("NextEp = %d, want the unfinished ep 1", l.NextEp(1))
	}
	if cw := l.ContinueWatching(); len(cw) != 1 || cw[0].ID != 1 {
		t.Fatal("partly watched show missing from Continue watching")
	}
	if l.InWatchLater(1) {
		t.Fatal("started show still in Watch later")
	}
	l.Save()
	l2, _ := Load(p)
	if pos, dur := l2.ResumeAt(1, 1); pos != 600 || dur != 1400 {
		t.Fatalf("after reload: %v / %v", pos, dur)
	}
	if pos, _ := l2.ResumeAt(1, 2); pos != 0 {
		t.Fatal("position leaked to another episode")
	}
}

func TestWatchedClearsResume(t *testing.T) {
	l, _ := newLib(t)
	l.MarkWatched(1, "A", 12, 3, t0)
	l.SavePosition(1, "A", 12, 4, 600, 1400, t0)
	if l.NextEp(1) != 4 {
		t.Fatalf("NextEp = %d", l.NextEp(1))
	}
	l.MarkWatched(1, "A", 12, 4, t0)
	if l.NextEp(1) != 5 {
		t.Fatalf("NextEp = %d", l.NextEp(1))
	}
	if pos, _ := l.ResumeAt(1, 4); pos != 0 {
		t.Fatal("resume kept after the episode was watched")
	}
}

func TestRewatchKeepsPlace(t *testing.T) {
	l, _ := newLib(t)
	for ep := 1; ep <= 9; ep++ {
		l.MarkWatched(1, "A", 12, ep, t0)
	}
	l.MarkWatched(1, "A", 12, 2, t0) // rewatch an old one
	if l.NextEp(1) != 10 {
		t.Fatalf("NextEp = %d, want 10", l.NextEp(1))
	}
}

func TestDownloads(t *testing.T) {
	l, p := newLib(t)
	if l.DownloadPath(1, 3) != "" {
		t.Fatal("nothing downloaded yet")
	}
	l.SetDownload(1, "A", 3, "/v/A/Episode 3/A Episode 3.mp4")
	l.Save()
	l2, _ := Load(p)
	if l2.DownloadPath(1, 3) != "/v/A/Episode 3/A Episode 3.mp4" || l2.DownloadPath(1, 4) != "" {
		t.Fatal("download not remembered")
	}
}
