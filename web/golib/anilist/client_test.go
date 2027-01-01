package anilist

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestTrending(t *testing.T) {
	c := New(t.TempDir())
	ms, err := c.Trending(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 {
		t.Fatal("expected trending results")
	}
	if ms[0].ID == 0 {
		t.Fatal("expected non-zero ID")
	}
	if ms[0].Title.Romaji == "" && ms[0].Title.English == "" {
		t.Fatal("expected a title")
	}
}

func TestSearch(t *testing.T) {
	c := New(t.TempDir())
	ms, err := c.Search(context.Background(), "frieren")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 {
		t.Fatal("expected search results")
	}
	found := false
	for _, m := range ms {
		if m.Title.Romaji == "Sousou no Frieren" || m.Title.English == "Frieren: Beyond Journey's End" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Frieren in results")
	}
}

func TestSearch_popularFirst(t *testing.T) {
	ms, err := New(t.TempDir()).Search(context.Background(), "demon slayer")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 || ms[0].ID != 101922 {
		t.Fatal("expected Demon Slayer first")
	}
}

func TestGet_missing(t *testing.T) {
	if _, err := New(t.TempDir()).Get(context.Background(), 99999999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGet(t *testing.T) {
	c := New(t.TempDir())
	m, err := c.Get(context.Background(), 154587)
	if err != nil {
		t.Fatal(err)
	}
	if m.ID != 154587 {
		t.Fatalf("expected ID 154587, got %d", m.ID)
	}
	if m.Title.Romaji == "" {
		t.Fatal("expected romaji title")
	}
}

func TestCurrentSeason(t *testing.T) {
	tests := []struct {
		month int
		year  int
		want  string
		wantY int
	}{
		{1, 2026, "WINTER", 2026},
		{4, 2026, "SPRING", 2026},
		{7, 2026, "SUMMER", 2026},
		{10, 2026, "FALL", 2026},
		{12, 2025, "WINTER", 2026},
	}
	for _, tt := range tests {
		s, y := CurrentSeason(java(tt.year, tt.month))
		if s != tt.want || y != tt.wantY {
			t.Errorf("month %d %d: got %s %d, want %s %d", tt.month, tt.year, s, y, tt.want, tt.wantY)
		}
	}
}

func java(year, month int) time.Time {
	return time.Date(year, time.Month(month), 15, 0, 0, 0, 0, time.UTC)
}
