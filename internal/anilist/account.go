package anilist

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// ClientID is ani-tv's AniList API client. Its redirect is AniList's own pin page, which
// shows the token for the user to paste, so no server is needed. Empty hides linking.
var ClientID = "59507"

// AuthURL is where the user signs in to give ani-tv a token (valid for a year).
func AuthURL() string {
	return "https://anilist.co/api/v2/oauth/authorize?client_id=" + ClientID + "&response_type=token"
}

// ErrSignedOut means AniList refused the token: it expired or was revoked.
var ErrSignedOut = errors.New("anilist: the sign-in expired")

// Account is a linked AniList user, kept in its own file so the library stays shareable.
type Account struct {
	Token string
	Name  string
}

// LoadAccount reads path; a missing or damaged file means not linked.
func LoadAccount(path string) Account {
	var a Account
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, &a)
	}
	return a
}

// Save writes the account readable only by the user; an empty token removes the file.
func (a Account) Save(path string) error {
	if a.Token == "" {
		if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(a)
	return os.WriteFile(path, b, 0o600)
}

// Viewer checks a token and returns the AniList user name it belongs to.
func (c *Client) Viewer(ctx context.Context, token string) (string, error) {
	var out struct {
		Data struct{ Viewer struct{ Name string } } `json:"data"`
	}
	if err := c.authed(ctx, token, `{Viewer{name}}`, nil, &out); err != nil {
		return "", err
	}
	if out.Data.Viewer.Name == "" {
		return "", ErrSignedOut
	}
	return out.Data.Viewer.Name, nil
}

// SyncProgress sets the user's progress on a show to ep episodes watched, marking it
// completed when done. It never moves AniList backwards, so rewatching ep 3 locally
// doesn't undo ep 12 watched elsewhere.
func (c *Client) SyncProgress(ctx context.Context, token string, id, ep int, done bool) error {
	var cur struct {
		Data struct {
			Media struct {
				MediaListEntry *struct {
					Progress int
					Status   string
				}
			}
		} `json:"data"`
	}
	if err := c.authed(ctx, token, `query($id:Int){Media(id:$id){mediaListEntry{progress status}}}`, map[string]any{"id": id}, &cur); err != nil {
		return err
	}
	status := "CURRENT"
	if done {
		status = "COMPLETED"
	}
	if e := cur.Data.Media.MediaListEntry; e != nil {
		if e.Progress >= ep && (e.Status == "COMPLETED" || !done) {
			return nil
		}
		if e.Status == "REPEATING" && !done {
			status = "REPEATING" // a rewatch the user marked on AniList stays one
		}
	}
	q := `mutation($id:Int,$p:Int,$s:MediaListStatus){SaveMediaListEntry(mediaId:$id,progress:$p,status:$s){id}}`
	return c.authed(ctx, token, q, map[string]any{"id": id, "p": ep, "s": status}, nil)
}

// ListEntry is one show on a user's AniList anime list.
type ListEntry struct {
	Status    string // CURRENT, PLANNING, COMPLETED, DROPPED, PAUSED, REPEATING
	Progress  int
	UpdatedAt int64
	Media     Media
}

// List returns every entry on the user's anime list, private ones included.
func (c *Client) List(ctx context.Context, token, user string) ([]ListEntry, error) {
	q := `query($n:String,$c:Int){MediaListCollection(userName:$n,type:ANIME,chunk:$c,perChunk:500){hasNextChunk lists{isCustomList entries{status progress updatedAt media{id title{romaji english} episodes coverImage{large color}}}}}}`
	var all []ListEntry
	for chunk := 1; ; chunk++ {
		var out struct {
			Data struct {
				MediaListCollection struct {
					HasNextChunk bool
					Lists        []struct {
						IsCustomList bool
						Entries      []ListEntry
					}
				}
			} `json:"data"`
		}
		if err := c.authed(ctx, token, q, map[string]any{"n": user, "c": chunk}, &out); err != nil {
			return nil, err
		}
		col := out.Data.MediaListCollection
		for _, l := range col.Lists {
			if !l.IsCustomList { // custom lists repeat shows already in a status list
				all = append(all, l.Entries...)
			}
		}
		if !col.HasNextChunk {
			return all, nil
		}
	}
}

// authed runs a signed-in query; it never reads or writes the cache.
func (c *Client) authed(ctx context.Context, token, q string, vars map[string]any, out any) error {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	b, err := c.fetch(ctx, body, token)
	if err != nil {
		return err
	}
	var res struct {
		Errors []struct {
			Message string
			Status  int
		}
	}
	if json.Unmarshal(b, &res) == nil && len(res.Errors) > 0 {
		if res.Errors[0].Status == 401 || res.Errors[0].Message == "Invalid token" {
			return ErrSignedOut
		}
		return fmt.Errorf("anilist: %s", res.Errors[0].Message)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(b, out)
}
