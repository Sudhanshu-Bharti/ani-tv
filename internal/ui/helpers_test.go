package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
	"ani-tv/internal/img"
	"ani-tv/internal/library"
)

// fakePlayer stands in for ani-cli.
type fakePlayer struct {
	results  []anicli.Result
	searches []string
	played   []string // "query#index#ep"
	starts   []float64
	opts     []anicli.PlayOpts
	fail     bool
	// position reported after play; zero value = mpv couldn't report (no Lua)
	pos, dur float64
	posOK    bool
	// ani-cli -U: count, failure, and the search results it "fixes"
	updates      int
	updateErr    error
	afterUpdate  []anicli.Result
	downloads    []string // download dirs requested
	downloadFail bool
	filePlays    []string // local files played
	episodes     []anicli.Episode
}

func (f *fakePlayer) Episodes(ctx context.Context, q string, id int) ([]anicli.Episode, error) {
	return f.episodes, nil
}

func (f *fakePlayer) Position() (float64, float64, bool) { return f.pos, f.dur, f.posOK }

// DownloadCmd "downloads" by creating the file ani-cli would have saved.
func (f *fakePlayer) DownloadCmd(o anicli.PlayOpts, dir string) *exec.Cmd {
	f.downloads = append(f.downloads, dir)
	if f.downloadFail {
		return exec.Command("ani-tv-no-such-program")
	}
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, fmt.Sprintf("Show Episode %d.mp4", o.Ep)), []byte("video"), 0o644)
	return exec.Command(os.Args[0], "-test.run=^$")
}

func (f *fakePlayer) PlayFileCmd(path string, start float64, title string) *exec.Cmd {
	f.filePlays = append(f.filePlays, path)
	return exec.Command(os.Args[0], "-test.run=^$")
}

func (f *fakePlayer) Update(ctx context.Context) (string, error) {
	f.updates++
	if f.updateErr != nil {
		return "patch failed", f.updateErr
	}
	f.results = f.afterUpdate
	return "Script has been updated", nil
}

func (f *fakePlayer) Search(ctx context.Context, q string, dub bool) ([]anicli.Result, error) {
	f.searches = append(f.searches, q)
	return f.results, nil
}

func (f *fakePlayer) PlayCmd(o anicli.PlayOpts) *exec.Cmd {
	f.played = append(f.played, fmt.Sprintf("%s#%d#%d", o.Query, o.Index, o.Ep))
	f.starts = append(f.starts, o.Start)
	f.opts = append(f.opts, o)
	if f.fail {
		return exec.Command("ani-tv-no-such-program")
	}
	return exec.Command(os.Args[0], "-test.run=^$") // exits 0 immediately
}

const alTrending = `{"data":{"Page":{"media":[{"id":5,"title":{"romaji":"Trendy","english":"Trendy Show"},"episodes":12,"averageScore":82,"genres":["Comedy"],"description":"A trendy synopsis.","coverImage":{"color":"#e45d50"}}]}}}`
const alPopular = `{"data":{"Page":{"media":[{"id":6,"title":{"romaji":"Popular Show"},"episodes":24,"averageScore":77}]}}}`
const alSearch = `{"data":{"Page":{"media":[{"id":154587,"title":{"romaji":"Sousou no Frieren","english":"Frieren: Beyond Journey's End"},"episodes":28,"averageScore":90}]}}}`
const alShow = `{"data":{"Media":{"id":154587,"title":{"romaji":"Sousou no Frieren","english":"Frieren: Beyond Journey's End"},"description":"An elf mage.","episodes":28,"averageScore":90,"genres":["Adventure","Drama"],"status":"FINISHED","bannerImage":"","streamingEpisodes":[{"title":"Episode 1 - The Journey's End"},{"title":"Episode 2 - It Didn't Have to Be Magic..."},{"title":"Episode 3 - Killing Magic"}]}}}`

// fakeAniList answers by sniffing the GraphQL query.
func fakeAniList(t *testing.T) *anilist.Client { return fakeAniListShow(t, alShow) }

// fakeAniListShow is fakeAniList with a custom Media(id) response.
func fakeAniListShow(t *testing.T, show string) *anilist.Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b := make([]byte, 4096)
		n, _ := r.Body.Read(b)
		q := string(b[:n])
		switch {
		case strings.Contains(q, "TRENDING_DESC"):
			w.Write([]byte(alTrending))
		case strings.Contains(q, "POPULARITY_DESC"):
			w.Write([]byte(alPopular))
		case strings.Contains(q, "search:"):
			w.Write([]byte(alSearch))
		default:
			w.Write([]byte(show))
		}
	}))
	t.Cleanup(s.Close)
	c := anilist.New(t.TempDir())
	c.Endpoint = s.URL
	return c
}

func testDeps(t *testing.T) (Deps, *fakePlayer) {
	t.Helper()
	lib, err := library.Load(filepath.Join(t.TempDir(), "library.json"))
	if err != nil {
		t.Fatal(err)
	}
	lib.Settings.Welcomed = true // tests start past the first-run welcome
	fp := &fakePlayer{}
	return Deps{Lib: lib, AL: fakeAniList(t), Ani: fp, Img: img.NewStore(t.TempDir())}, fp
}

// send feeds msg to m and synchronously runs every resulting command.
func send(m tea.Model, msg tea.Msg) tea.Model {
	queue := []tea.Msg{msg}
	for len(queue) > 0 {
		msg, queue = queue[0], queue[1:]
		if b, ok := msg.(tea.BatchMsg); ok {
			for _, c := range b {
				if c != nil {
					queue = append(queue, c())
				}
			}
			continue
		}
		if msg == nil {
			continue
		}
		var cmd tea.Cmd
		m, cmd = m.Update(msg)
		if cmd != nil {
			queue = append(queue, cmd())
		}
	}
	return m
}

func start(t *testing.T, d Deps) tea.Model {
	t.Helper()
	var m tea.Model = New(d)
	m = send(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	if c := m.Init(); c != nil {
		m = send(m, c())
	}
	return m
}

func key(s string) tea.KeyPressMsg {
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "tab":
		return tea.KeyPressMsg{Code: tea.KeyTab}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "left":
		return tea.KeyPressMsg{Code: tea.KeyLeft}
	case "right":
		return tea.KeyPressMsg{Code: tea.KeyRight}
	}
	r := []rune(s)[0]
	return tea.KeyPressMsg{Code: r, Text: s}
}

func typeText(m tea.Model, s string) tea.Model {
	for _, r := range s {
		m = send(m, key(string(r)))
	}
	return m
}

func view(m tea.Model) string { return ansi.Strip(m.View().Content) }

func mustContain(t *testing.T, m tea.Model, subs ...string) {
	t.Helper()
	v := view(m)
	for _, s := range subs {
		if !strings.Contains(v, s) {
			t.Fatalf("view missing %q:\n%s", s, v)
		}
	}
}

func TestMain(m *testing.M) {
	tick = func(time.Duration, func(time.Time) tea.Msg) tea.Cmd { return nil } // never sleep in tests
	os.Exit(m.Run())
}

func wantNav(t *testing.T, m tea.Model, i int) {
	t.Helper()
	if got := m.(*Model).nav; got != i {
		t.Fatalf("nav = %d, want %d", got, i)
	}
}

var t0 = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)
