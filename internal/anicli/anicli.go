// Package anicli drives ani-cli non-interactively. A fake `rofi` placed first
// on PATH captures ani-cli's menu so its results can be shown in our own UI.
package anicli

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type Result struct {
	Index    int
	Title    string
	Episodes int
}

var (
	lineRe = regexp.MustCompile(`^(\d+)\s+(.+)$`)
	epsRe  = regexp.MustCompile(`\s*\((\d+) episodes?\)$`)
)

// ParseMenu parses ani-cli menu lines of the form "<n> <title>".
func ParseMenu(s string) []Result {
	var out []Result
	for _, line := range strings.Split(s, "\n") {
		m := lineRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		r := Result{Title: m[2]}
		r.Index, _ = strconv.Atoi(m[1])
		if e := epsRe.FindStringSubmatch(r.Title); e != nil {
			r.Episodes, _ = strconv.Atoi(e[1])
			r.Title = strings.TrimSpace(epsRe.ReplaceAllString(r.Title, ""))
		}
		out = append(out, r)
	}
	return out
}

type Driver struct {
	Shell   string
	FakeDir string
	// PosDir holds the mpv resume script and its position file. It must have
	// no spaces (ani-cli word-splits player flags); "" turns resume off.
	PosDir string
}

//go:embed resume.lua
var resumeLua []byte

const posFile = "position.txt"

const fakeRofi = "#!/bin/sh\ncat > \"$ANI_TV_MENU_OUT\"\n"

// NewDriver finds a POSIX shell and installs the fake rofi under cacheDir/bin.
// A missing shell is not an error here; CheckDeps reports it.
func NewDriver(cacheDir string) (*Driver, error) {
	d := &Driver{FakeDir: filepath.Join(cacheDir, "bin")}
	d.Shell, _ = findShell()
	if err := os.MkdirAll(d.FakeDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(d.FakeDir, "rofi"), []byte(fakeRofi), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(d.FakeDir, "resume.lua"), resumeLua, 0o644); err != nil {
		return nil, err
	}
	d.PosDir = noSpacePath(d.FakeDir)
	return d, nil
}

// Args builds shell argv that runs ani-cli with aniArgs passed verbatim
// (never interpolated into the script, so titles can't inject shell code).
func (d *Driver) Args(aniArgs ...string) []string {
	return append([]string{"-c", `exec ani-cli "$@"`, "ani-cli"}, aniArgs...)
}

func (d *Driver) cmd(ctx context.Context, extraEnv []string, aniArgs ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, d.Shell, d.Args(aniArgs...)...)
	c.Env = append(d.env(), extraEnv...)
	c.Stdin = nil // null device: ani-cli must never get a tty
	return c
}

// env is our environment with PATH = fake rofi dir + current PATH + the
// system's latest PATH (so tools installed after the terminal opened are found).
func (d *Driver) env() []string {
	env := []string{}
	path := ""
	for _, kv := range os.Environ() {
		if k, v, _ := strings.Cut(kv, "="); strings.EqualFold(k, "PATH") {
			path = v
			continue
		}
		env = append(env, kv)
	}
	path = d.FakeDir + string(os.PathListSeparator) + path
	if fresh := freshPath(); fresh != "" {
		path += string(os.PathListSeparator) + fresh
	}
	return append(env, "PATH="+path)
}

// Search returns ani-cli's results for query. ani-cli exits non-zero after
// the fake menu returns nothing; that is expected and ignored.
func (d *Driver) Search(ctx context.Context, query string, dub bool) ([]Result, error) {
	if d.Shell == "" {
		return nil, errors.New("no POSIX shell found to run ani-cli")
	}
	f, err := os.CreateTemp("", "ani-tv-menu-*.txt")
	if err != nil {
		return nil, err
	}
	f.Close()
	defer os.Remove(f.Name())
	args := []string{"--rofi"}
	if dub {
		args = append(args, "--dub")
	}
	args = append(args, query)
	c := d.cmd(ctx, []string{"ANI_CLI_PLAYER=debug", "ANI_TV_MENU_OUT=" + f.Name()}, args...)
	runErr := c.Run()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	b, err := os.ReadFile(f.Name())
	if err != nil {
		return nil, err
	}
	rs := ParseMenu(string(b))
	var ee *exec.ExitError
	if len(rs) == 0 && runErr != nil && !errors.As(runErr, &ee) {
		return nil, runErr // ani-cli could not start at all
	}
	return rs, nil
}

// PlayCmd plays one episode in mpv; Run() returns when mpv closes.
// start > 0 resumes a few seconds before that position.
func (d *Driver) PlayCmd(query string, index, ep int, dub bool, quality string, start float64) *exec.Cmd {
	args := []string{"-S", strconv.Itoa(index), "-e", strconv.Itoa(ep), "-q", quality}
	if dub {
		args = append(args, "--dub")
	}
	args = append(args, "--exit-after-play", query)
	env := []string{"ANI_CLI_PLAYER=" + MpvName}
	if d.PosDir != "" {
		os.Remove(filepath.Join(d.PosDir, posFile)) // never read a previous play's position
		dir := filepath.ToSlash(d.PosDir)
		flags := "--script=" + dir + "/resume.lua --script-opts=anitv-out=" + dir + "/" + posFile
		if start > 0 {
			flags += " --start=" + strconv.Itoa(max(0, int(start)-5))
		}
		env = append(env, "ANI_CLI_PLAYER_FLAGS="+flags)
	}
	return d.cmd(context.Background(), env, args...)
}

// Position reports where the last play stopped, consuming the report.
// ok is false when mpv couldn't run the script (e.g. built without Lua).
func (d *Driver) Position() (pos, dur float64, ok bool) {
	if d.PosDir == "" {
		return 0, 0, false
	}
	path := filepath.Join(d.PosDir, posFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return 0, 0, false
	}
	os.Remove(path)
	if n, _ := fmt.Sscanf(string(b), "%g %g", &pos, &dur); n != 2 {
		return 0, 0, false
	}
	return pos, dur, true
}

// depNames are checked under the exact names ani-cli will run.
func depNames() []string { return []string{"ani-cli", MpvName} }

// CheckDeps lists missing programs, looked up through the same shell ani-cli runs in.
func (d *Driver) CheckDeps() []string {
	if d.Shell == "" {
		return []string{shellName}
	}
	var missing []string
	for _, p := range depNames() {
		c := exec.Command(d.Shell, "-c", `command -v "$1" >/dev/null`, "sh", p)
		c.Env = d.env()
		if c.Run() != nil {
			missing = append(missing, p)
		}
	}
	return missing
}

// Update runs `ani-cli -U` and returns its last output line.
func (d *Driver) Update(ctx context.Context) (string, error) {
	if d.Shell == "" {
		return "", errors.New("no POSIX shell found to run ani-cli")
	}
	out, err := d.cmd(ctx, nil, "-U").CombinedOutput()
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(lines[len(lines)-1]), err
}
