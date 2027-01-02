package anilist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTrending(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the internet")
	}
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
	if testing.Short() {
		t.Skip("needs the internet")
	}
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
	if testing.Short() {
		t.Skip("needs the internet")
	}
	ms, err := New(t.TempDir()).Search(context.Background(), "demon slayer")
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) == 0 || ms[0].ID != 101922 {
		t.Fatal("expected Demon Slayer first")
	}
}

func TestGet_missing(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the internet")
	}
	if _, err := New(t.TempDir()).Get(context.Background(), 99999999); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGet(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the internet")
	}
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

func TestSchedule(t *testing.T) {
	now := time.Date(2027, 1, 1, 15, 0, 0, 0, time.UTC)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct{ Variables struct{ P, From, To int64 } }
		json.NewDecoder(r.Body).Decode(&body)
		v := body.Variables
		if v.From != time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC).Unix()-1 || v.To != time.Date(2027, 1, 9, 0, 0, 0, 0, time.UTC).Unix() {
			t.Errorf("asked for %d to %d", v.From, v.To)
		}
		fmt.Fprintf(w, `{"data":{"Page":{"pageInfo":{"hasNextPage":%t},"airingSchedules":[{"episode":%d,"airingAt":5,"media":{"id":1}},{"episode":9,"airingAt":6,"media":{"id":2,"isAdult":true}}]}}}`, v.P == 1, v.P)
	}))
	defer srv.Close()
	c := New(t.TempDir())
	c.Endpoint = srv.URL
	got, err := c.Schedule(context.Background(), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Episode != 1 || got[1].Episode != 2 || got[1].AiringAt != 5 || got[0].Media.ID != 1 {
		t.Fatalf("expected both pages without adult shows, got %+v", got)
	}
}
