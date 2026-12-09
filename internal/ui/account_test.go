package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anilist"
	"ani-tv/internal/discord"
	"ani-tv/internal/library"
)

// linkable turns AniList linking on, against a fake AniList whose token is "good".
// It returns the progress writes the fake received.
func linkable(t *testing.T, d *Deps) *[]string {
	t.Helper()
	old, oldOpen := anilist.ClientID, openURL
	anilist.ClientID, openURL = "test", func(string) tea.Cmd { return nil }
	t.Cleanup(func() { anilist.ClientID, openURL = old, oldOpen })

	var saves []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		q, auth := string(b), r.Header.Get("Authorization")
		switch {
		case auth == "":
			w.Write([]byte(alShow))
		case auth != "Bearer good":
			w.WriteHeader(http.StatusUnauthorized)
		case strings.Contains(q, "Viewer"):
			w.Write([]byte(`{"data":{"Viewer":{"name":"frieren_fan"}}}`))
		case strings.Contains(q, "mediaListEntry"):
			w.Write([]byte(`{"data":{"Media":{"mediaListEntry":null}}}`))
		case strings.Contains(q, "SaveMediaListEntry"):
			saves = append(saves, q[strings.Index(q, `"variables"`):])
			w.Write([]byte(`{"data":{"SaveMediaListEntry":{"id":1}}}`))
		}
	}))
	t.Cleanup(s.Close)
	d.AL.Endpoint = s.URL
	d.AccountPath = filepath.Join(t.TempDir(), "anilist.json")
	return &saves
}

func TestLinkAniListThenSync(t *testing.T) {
	d, fp := testDeps(t)
	saves := linkable(t, &d)
	m := start(t, d)
	m = send(m, key("s"))
	m = send(m, key("up")) // the AniList row is last
	mustContain(t, m, "AniList", "Not linked")
	m = send(m, key("right"))
	mustContain(t, m, "Link AniList", "paste the token")
	m = typeText(m, "bad")
	m = send(m, key("enter"))
	mustContain(t, m, "didn't accept that token")

	for range 3 {
		m = send(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	}
	m = typeText(m, "good")
	m = send(m, key("enter"))
	if a := anilist.LoadAccount(d.AccountPath); a.Token != "good" || a.Name != "frieren_fan" {
		t.Fatalf("saved account = %+v", a)
	}
	m = send(m, key("s"))
	mustContain(t, m, "Linked as frieren_fan")
	m = send(m, key("esc"))

	fp.results = frierenResults
	send(m, frierenPlay)
	if len(*saves) != 1 || !strings.Contains((*saves)[0], `"p":1`) || !strings.Contains((*saves)[0], `"CURRENT"`) {
		t.Fatalf("saves = %v", *saves)
	}
}

func TestExpiredAniListUnlinks(t *testing.T) {
	d, fp := testDeps(t)
	linkable(t, &d)
	(anilist.Account{Token: "expired", Name: "frieren_fan"}).Save(d.AccountPath)
	fp.results = frierenResults
	m := send(start(t, d), frierenPlay)
	mustContain(t, m, "sign-in expired")
	if a := anilist.LoadAccount(d.AccountPath); a.Token != "" {
		t.Fatalf("expired account kept: %+v", a)
	}
}

func TestNoAniListRowWithoutClientID(t *testing.T) {
	old := anilist.ClientID
	anilist.ClientID = ""
	t.Cleanup(func() { anilist.ClientID = old })
	d, _ := testDeps(t)
	d.AccountPath = filepath.Join(t.TempDir(), "anilist.json")
	m := send(start(t, d), key("s"))
	if strings.Contains(view(m), "AniList") {
		t.Fatal("AniList row shown with no client id")
	}
}

func TestDiscordStatus(t *testing.T) {
	d, _ := testDeps(t)
	d.Lib.Matches[1] = library.Match{Query: "a", Index: 1}
	var shown []discord.Activity
	stopped := 0
	old, oldID := discordShow, discord.AppID
	discordShow = func(a discord.Activity) func() { shown = append(shown, a); return func() { stopped++ } }
	t.Cleanup(func() { discordShow, discord.AppID = old, oldID })

	discord.AppID = ""
	m := send(start(t, d), key("s"))
	if strings.Contains(view(m), "Discord") {
		t.Fatal("offered Discord status without an app id")
	}
	discord.AppID = "test"
	m = send(start(t, d), key("s"))
	mustContain(t, m, "Discord status")
	send(start(t, d), playMsg{ID: 1, Title: "A", Titles: []string{"A"}, Ep: 2, Total: 12})
	if len(shown) != 0 {
		t.Fatal("shown while the setting is off")
	}
	for range 3 {
		m = send(m, key("down"))
	}
	m = send(m, key("right"))
	if !d.Lib.Settings.Discord {
		t.Fatal("not turned on")
	}
	send(send(m, key("esc")), playMsg{ID: 1, Title: "A", Titles: []string{"A"}, Ep: 2, Total: 12})
	if len(shown) != 1 || shown[0].Title != "A" || shown[0].State != "Episode 2 of 12" || stopped != 1 {
		t.Fatalf("shown %+v, stopped %d", shown, stopped)
	}
}

func TestFailedSyncIsRetried(t *testing.T) {
	d, fp := testDeps(t)
	saves := linkable(t, &d)
	(anilist.Account{Token: "expired", Name: "frieren_fan"}).Save(d.AccountPath)
	fp.results = frierenResults
	m := send(start(t, d), frierenPlay)
	if len(d.Lib.Unsynced) != 1 || d.Lib.Unsynced[0] != frierenID {
		t.Fatalf("failed show not kept: %v", d.Lib.Unsynced)
	}

	// linking again sends it
	m = send(m, key("esc")) // not now to "Up next"
	m = send(send(m, key("s")), key("up"))
	m = send(m, key("right"))
	m = send(typeText(m, "good"), key("enter"))
	if len(*saves) != 1 || len(d.Lib.Unsynced) != 0 {
		t.Fatalf("not resent after linking: saves %v, unsynced %v", *saves, d.Lib.Unsynced)
	}

	// and so does starting ani-tv
	d.Lib.Unsynced = []int{frierenID}
	start(t, d)
	if len(*saves) != 2 || len(d.Lib.Unsynced) != 0 {
		t.Fatalf("not resent at start-up: saves %v, unsynced %v", *saves, d.Lib.Unsynced)
	}
}
