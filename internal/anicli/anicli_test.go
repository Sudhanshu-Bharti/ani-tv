package anicli

import (
	"os"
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
	got := d.PlayCmd("frieren", 2, 13, true, "1080p").Args
	want := []string{"-S", "2", "-e", "13", "-q", "1080p", "--dub", "--exit-after-play", "frieren"}
	if !slices.Equal(got[len(got)-len(want):], want) {
		t.Fatalf("args = %q", got)
	}
	sub := d.PlayCmd("frieren", 1, 1, false, "best").Args
	if slices.Contains(sub, "--dub") {
		t.Fatalf("sub play has --dub: %q", sub)
	}
}

func TestPlayEnvForcesMpv(t *testing.T) {
	d := &Driver{Shell: "sh", FakeDir: "/fake"}
	env := d.PlayCmd("x", 1, 1, false, "best").Env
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
	for _, kv := range d.PlayCmd("x", 1, 1, false, "best").Env {
		if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "PATH") {
			if !strings.HasPrefix(v, "/fake") || !strings.HasSuffix(v, string(os.PathListSeparator)+"/fresh-from-registry") {
				t.Fatalf("PATH = %q", v)
			}
			return
		}
	}
	t.Fatal("no PATH")
}
