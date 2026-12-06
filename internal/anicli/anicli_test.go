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
	for _, want := range []string{"--start=595", "--script=", "--script-opts=anitv-out="} {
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
