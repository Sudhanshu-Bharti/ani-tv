package anicli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const menuFixture = "1 Frieren: Beyond Journey’s End\n2 Frieren: Beyond Journey’s End Season 2\n\n10 Rascal Does Not Dream of a Dear Friend (12 episodes)\n"

func TestParseMenu(t *testing.T) {
	rs := ParseMenu(menuFixture)
	if len(rs) != 3 {
		t.Fatalf("got %d results: %+v", len(rs), rs)
	}
	if rs[0].Title != "Frieren: Beyond Journey’s End" || rs[1].Index != 2 || rs[2].Index != 10 {
		t.Fatalf("got %+v", rs)
	}
	if rs[2].Title != "Rascal Does Not Dream of a Dear Friend" || rs[2].Episodes != 12 {
		t.Fatalf("got %+v", rs[2])
	}
}

func TestParseMenuCRLFAndJunk(t *testing.T) {
	rs := ParseMenu("1 A\r\nnot a line\r\n2 B\r\n")
	if len(rs) != 2 || rs[0].Title != "A" || rs[1].Title != "B" {
		t.Fatalf("got %+v", rs)
	}
}

func TestParseMenuEmpty(t *testing.T) {
	if rs := ParseMenu(""); len(rs) != 0 {
		t.Fatalf("got %+v", rs)
	}
}

func TestArgsPreserveSpecialChars(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: "/fake"}
	in := "JoJo's $HOME \"x\" `id`"
	args := d.Args("-S", "1", in)
	if args[len(args)-1] != in {
		t.Fatalf("last arg = %q", args[len(args)-1])
	}
	if args[0] != "-c" || strings.Contains(args[1], in) {
		t.Fatalf("user data leaked into script: %q", args)
	}
}

func TestPlayArgs(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: "/fake"}
	got := d.PlayCmd(PlayOpts{Query: "frieren", Index: 2, Ep: 13, Dub: true, Quality: "1080p"}).Args
	want := []string{"-S", "2", "-e", "13", "-q", "1080p", "--dub", "--exit-after-play", "frieren"}
	if !slices.Equal(got[len(got)-len(want):], want) {
		t.Fatalf("args = %q", got)
	}
	sub := d.PlayCmd(PlayOpts{Query: "frieren", Index: 1, Ep: 1, Quality: "best"}).Args
	if slices.Contains(sub, "--dub") {
		t.Fatalf("sub play has --dub: %q", sub)
	}
}

func TestPlayEnvForcesMpv(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: "/fake"}
	env := d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best"}).Env
	if !slices.Contains(env, "ANI_CLI_PLAYER="+MpvName) {
		t.Fatalf("no player in env")
	}
	paths := 0
	for _, kv := range env {
		if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "PATH") {
			paths++
			if !strings.HasPrefix(v, "/fake") {
				t.Fatalf("PATH = %q", v)
			}
		}
	}
	if paths != 1 {
		t.Fatalf("PATH entries = %d", paths)
	}
}

// ani-cli runs MpvName (mpv.exe on Windows); scoop's mpv dir also has an
// "mpv" folder that makes a bare `command -v mpv` fail in Git Bash.
func TestDepNamesUseMpvName(t *testing.T) {
	if !slices.Equal(depNames(), []string{"ani-cli", MpvName}) {
		t.Fatalf("got %v", depNames())
	}
}

// Programs installed after the terminal opened (e.g. `scoop install mpv`)
// must still be found: the registry PATH is appended for child processes.
func TestFreshPathAppended(t *testing.T) {
	old := freshPath
	freshPath = func() string { return "/fresh-from-registry" }
	defer func() { freshPath = old }()
	d := &Driver{Shell: "sh", FakeDir: "/fake"}
	for _, kv := range d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best"}).Env {
		if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "PATH") {
			if !strings.HasPrefix(v, "/fake") || !strings.HasSuffix(v, string(os.PathListSeparator)+"/fresh-from-registry") {
				t.Fatalf("PATH = %q", v)
			}
			return
		}
	}
	t.Fatal("no PATH")
}

func envVal(env []string, key string) string {
	for _, kv := range env {
		if k, v, _ := strings.Cut(kv, "="); k == key {
			return v
		}
	}
	return ""
}

func TestPlayResumeFlags(t *testing.T) {
	dir := t.TempDir()
	d := &Driver{Shell: "sh", FakeDir: dir, PosDir: dir}
	flags := envVal(d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 4, Quality: "best", Start: 600.7}).Env, "ANI_CLI_PLAYER_FLAGS")
	for _, want := range []string{"--start=595", "--scripts-append=", "--script-opts-append=anitv-out="} {
		if !strings.Contains(flags, want) {
			t.Fatalf("flags %q missing %q", flags, want)
		}
	}
	// ani-cli word-splits the flags, so each one must be a single word
	if n := len(strings.Fields(flags)); n != 3 {
		t.Fatalf("flags split into %d words: %q", n, flags)
	}
	flags = envVal(d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best"}).Env, "ANI_CLI_PLAYER_FLAGS")
	if strings.Contains(flags, "--start") {
		t.Fatalf("start offset on a fresh episode: %q", flags)
	}
}

func TestPlayWithoutPosDirHasNoScript(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: t.TempDir()}
	if f := envVal(d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best"}).Env, "ANI_CLI_PLAYER_FLAGS"); f != "" {
		t.Fatalf("flags = %q", f)
	}
}

func TestPosition(t *testing.T) {
	dir := t.TempDir()
	d := &Driver{PosDir: dir}
	if _, _, ok := d.Position(); ok {
		t.Fatal("no file should mean no position")
	}
	os.WriteFile(filepath.Join(dir, "position.txt"), []byte("612.5 1420.0\n"), 0o644)
	pos, dur, ok := d.Position()
	if !ok || pos != 612.5 || dur != 1420 {
		t.Fatalf("got %v %v %v", pos, dur, ok)
	}
	if _, _, ok := d.Position(); ok {
		t.Fatal("position file must be consumed")
	}
}

func TestPlayRemovesStalePosition(t *testing.T) {
	dir := t.TempDir()
	d := &Driver{Shell: "sh", FakeDir: dir, PosDir: dir}
	os.WriteFile(filepath.Join(dir, "position.txt"), []byte("1 2\n"), 0o644)
	d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best"})
	if _, _, ok := d.Position(); ok {
		t.Fatal("stale position from an earlier play survived")
	}
}

func TestPlaySkipIntro(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: t.TempDir()}
	args := d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best", Skip: true}).Args
	if !slices.Contains(args, "--skip") {
		t.Fatalf("args = %q", args)
	}
	if args := d.PlayCmd(PlayOpts{Query: "x", Index: 1, Ep: 1, Quality: "best"}).Args; slices.Contains(args, "--skip") {
		t.Fatalf("skip without asking: %q", args)
	}
}

func TestDownloadCmd(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: t.TempDir()}
	dir := filepath.Join(t.TempDir(), "My Show", "Episode 3")
	c := d.DownloadCmd(PlayOpts{Query: "my show", Index: 2, Ep: 3, Quality: "720p", Dub: true}, dir)
	want := []string{"-d", "-S", "2", "-e", "3", "-q", "720p", "--dub", "my show"}
	if !slices.Equal(c.Args[len(c.Args)-len(want):], want) {
		t.Fatalf("args = %q", c.Args)
	}
	if envVal(c.Env, "ANI_CLI_DOWNLOAD_DIR") != dir || envVal(c.Env, "ANI_CLI_TMP_DIR") != dir {
		t.Fatalf("dirs not set: %q", c.Env)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal("download dir not created")
	}
}

func TestPlayFileCmd(t *testing.T) {
	dir := t.TempDir()
	d := &Driver{Shell: "sh", FakeDir: dir, PosDir: dir}
	c := d.PlayFileCmd(`C:\Videos\My Show\Episode 3\My Show Episode 3.mp4`, 600, "My Show Episode 3")
	args := strings.Join(c.Args, "\n")
	for _, want := range []string{"--start=595", "--script=", "--force-media-title=My Show Episode 3", `C:\Videos\My Show\Episode 3\My Show Episode 3.mp4`} {
		if !strings.Contains(args, want) {
			t.Fatalf("args missing %q:\n%s", want, args)
		}
	}
}

func TestFindVideo(t *testing.T) {
	dir := t.TempDir()
	if _, ok := FindVideo(dir); ok {
		t.Fatal("empty dir has no video")
	}
	os.WriteFile(filepath.Join(dir, "x.vtt"), []byte("subs"), 0o644)
	os.WriteFile(filepath.Join(dir, "Show Episode 1.mp4"), []byte("video"), 0o644)
	if p, ok := FindVideo(dir); !ok || filepath.Base(p) != "Show Episode 1.mp4" {
		t.Fatalf("got %q %v", p, ok)
	}
}
