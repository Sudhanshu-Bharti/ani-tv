package anilist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// fakeAccount serves an AniList that holds one list entry and records every mutation.
func fakeAccount(t *testing.T, entry string) (*Client, *[]map[string]any) {
	t.Helper()
	var saved []map[string]any
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer good" {
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"errors":[{"message":"Invalid token","status":401}]}`))
			return
		}
		var req struct {
			Query     string
			Variables map[string]any
		}
		json.NewDecoder(r.Body).Decode(&req)
		switch {
		case strings.Contains(req.Query, "Viewer"):
			w.Write([]byte(`{"data":{"Viewer":{"name":"frieren_fan"}}}`))
		case strings.Contains(req.Query, "mediaListEntry"):
			w.Write([]byte(`{"data":{"Media":{"mediaListEntry":` + entry + `}}}`))
		case strings.Contains(req.Query, "SaveMediaListEntry"):
			saved = append(saved, req.Variables)
			w.Write([]byte(`{"data":{"SaveMediaListEntry":{"id":1}}}`))
		}
	}))
	t.Cleanup(s.Close)
	c := New(t.TempDir())
	c.Endpoint = s.URL
	return c, &saved
}

func TestViewer(t *testing.T) {
	c, _ := fakeAccount(t, "null")
	if name, err := c.Viewer(context.Background(), "good"); err != nil || name != "frieren_fan" {
		t.Fatalf("Viewer = %q, %v", name, err)
	}
	if _, err := c.Viewer(context.Background(), "bad"); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("bad token: err = %v, want ErrSignedOut", err)
	}
}

func TestSyncProgress(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, entry string
		ep          int
		done        bool
		want        string // "" = no write
	}{
		{"new show", "null", 1, false, "CURRENT 1"},
		{"ahead of AniList", `{"progress":4,"status":"CURRENT"}`, 5, false, "CURRENT 5"},
		{"never backwards", `{"progress":12,"status":"CURRENT"}`, 3, false, ""},
		{"finishing", `{"progress":27,"status":"CURRENT"}`, 28, true, "COMPLETED 28"},
		{"already completed", `{"progress":28,"status":"COMPLETED"}`, 28, true, ""},
		{"same progress, now done", `{"progress":28,"status":"CURRENT"}`, 28, true, "COMPLETED 28"},
		{"rewatch stays a rewatch", `{"progress":2,"status":"REPEATING"}`, 3, false, "REPEATING 3"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, saved := fakeAccount(t, tc.entry)
			if err := c.SyncProgress(ctx, "good", 154587, tc.ep, tc.done); err != nil {
				t.Fatal(err)
			}
			got := ""
			if len(*saved) > 0 {
				v := (*saved)[0]
				got = fmt.Sprint(v["s"], " ", v["p"])
			}
			if got != tc.want {
				t.Fatalf("wrote %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSyncSignedOut(t *testing.T) {
	c, _ := fakeAccount(t, "null")
	if err := c.SyncProgress(context.Background(), "expired", 1, 1, false); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("err = %v, want ErrSignedOut", err)
	}
}

func TestAccountFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ani-tv", "anilist.json")
	if a := LoadAccount(path); a.Token != "" {
		t.Fatalf("missing file loaded %+v", a)
	}
	if err := (Account{Token: "good", Name: "frieren_fan"}).Save(path); err != nil {
		t.Fatal(err)
	}
	if a := LoadAccount(path); a.Token != "good" || a.Name != "frieren_fan" {
		t.Fatalf("loaded %+v", a)
	}
	if err := (Account{}).Save(path); err != nil {
		t.Fatal(err)
	}
	if a := LoadAccount(path); a.Token != "" {
		t.Fatalf("unlinked file still loads %+v", a)
	}
	if err := (Account{}).Save(path); err != nil {
		t.Fatalf("unlinking twice: %v", err)
	}
}
