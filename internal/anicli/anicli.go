// Package anicli drives ani-cli non-interactively. A fake `rofi` placed first
// on PATH captures ani-cli's menu so its results can be shown in our own UI.
package anicli

import (
	"cmp"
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
	"time"
)

type Result struct {
	Index    int
	Title    string
	Episodes int
	AniList  int // 0 when unknown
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
	// VLC is VLC's path ("" = not installed); UseVLC says the user picked it.
	VLC    string
	UseVLC func() bool
}

// vlc reports whether plays go to VLC instead of mpv.
func (d *Driver) vlc() bool { return d.VLC != "" && d.UseVLC != nil && d.UseVLC() }

// findVLC returns VLC's path: on PATH, else where its installer puts it.
func findVLC() string {
	for _, p := range append([]string{"vlc"}, vlcPaths...) {
		if p, err := exec.LookPath(p); err == nil {
			return p
		}
	}
	return ""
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
	if err := os.WriteFile(filepath.Join(d.FakeDir, "syncplay-mpv"), []byte(syncplayMpv), 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(d.FakeDir, "resume.lua"), resumeLua, 0o644); err != nil {
		return nil, err
	}
	d.PosDir = noSpacePath(d.FakeDir)
	d.VLC = findVLC()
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
	if shows, err := search(ctx, query); err == nil && len(shows) > 0 { // same list ani-cli shows; it doesn't depend on dub
		rs := make([]Result, len(shows))
		for i, s := range shows {
			rs[i] = Result{Index: i + 1, Title: s.title, AniList: s.anilist}
		}
		return rs, nil
	}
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
// PlayOpts says what to play and how.
type PlayOpts struct {
	Query   string // the ani-cli search the saved match index belongs to
	Index   int
	Ep      int
	Dub     bool
	Quality string
	Start   float64 // > 0: resume a few seconds before this position
	Skip    bool    // skip intros (needs ani-skip)
	Room    string  // set: a watch party, played through Syncplay in this room
	Name    string  // what the others in the room see
	Title   string  // shown in mpv's window
	AniList int     // the show's AniList id, to find it exactly
}

// PlayCmd plays one episode in mpv; Run() returns when mpv closes. It looks the
// stream up itself first (seconds, over the network, so call it off the UI
// thread) and falls back to running ani-cli when that fails.
func (d *Driver) PlayCmd(o PlayOpts) *exec.Cmd {
	if c := d.nativePlay(o); c != nil {
		return c
	}
	// shortcut: the ani-cli fallback always uses mpv (ani-cli runs VLC in the background, so we couldn't tell when it closes); fails without mpv
	args := []string{"-S", strconv.Itoa(o.Index), "-e", strconv.Itoa(o.Ep), "-q", o.Quality}
	if o.Dub {
		args = append(args, "--dub")
	}
	if o.Skip {
		args = append(args, "--skip")
	}
	args = append(args, "--exit-after-play", o.Query)
	start := o.Start
	env := []string{"ANI_CLI_PLAYER=" + MpvName}
	if o.Room != "" {
		env = d.partyEnv(o.Room, o.Name)
		start = 0 // Syncplay puts everyone at the room's spot
	}
	if d.PosDir != "" {
		os.Remove(filepath.Join(d.PosDir, posFile)) // never read a previous play's position
		dir := filepath.ToSlash(d.PosDir)
		// -append: in a watch party Syncplay passes its own mpv script and script options, which plain flags would replace
		flags := "--scripts-append=" + dir + "/resume.lua --script-opts-append=anitv-out=" + dir + "/" + posFile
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
	path := filepath.Join(d.posDir(), posFile)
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
		if !d.Has(p) && (p != MpvName || d.VLC == "") { // VLC can stand in for mpv
			missing = append(missing, p)
		}
	}
	return missing
}

// Has reports whether a program is on the PATH ani-cli runs with.
func (d *Driver) Has(name string) bool {
	if d.Shell == "" {
		return false
	}
	c := exec.Command(d.Shell, "-c", `command -v "$1" >/dev/null`, "sh", name)
	c.Env = d.env()
	return c.Run() == nil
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

// DownloadCmd saves one episode into dir (created if missing). ani-cli needs
// yt-dlp or ffmpeg for this, and writes temp files to ANI_CLI_TMP_DIR.
func (d *Driver) DownloadCmd(o PlayOpts, dir string) *exec.Cmd {
	os.MkdirAll(dir, 0o755)
	args := []string{"-d", "-S", strconv.Itoa(o.Index), "-e", strconv.Itoa(o.Ep), "-q", o.Quality}
	if o.Dub {
		args = append(args, "--dub")
	}
	args = append(args, o.Query)
	return d.cmd(context.Background(), []string{"ANI_CLI_DOWNLOAD_DIR=" + dir, "ANI_CLI_TMP_DIR=" + dir}, args...)
}

// PlayFileCmd plays a downloaded file in mpv directly (no ani-cli, works
// offline). Run() returns when mpv closes; Position() then reports the spot.
func (d *Driver) PlayFileCmd(path string, start float64, title string) *exec.Cmd {
	dir := d.posDir()
	os.Remove(filepath.Join(dir, posFile))
	if d.vlc() {
		return exec.Command(d.VLC, vlcArgs(title, start, path)...)
	}
	// argv, not a flag string, so paths with spaces are fine here
	args := []string{"--script=" + filepath.Join(dir, "resume.lua"),
		"--script-opts=anitv-out=" + filepath.Join(dir, posFile), "--force-media-title=" + title}
	if start > 0 {
		args = append(args, "--start="+strconv.Itoa(max(0, int(start)-5)))
	}
	return d.run(MpvName, append(args, path)...)
}

// run starts prog with args, found on ani-cli's PATH, without a shell script in between.
func (d *Driver) run(prog string, args ...string) *exec.Cmd {
	c := exec.Command(d.Shell, append([]string{"-c", `exec "$0" "$@"`, prog}, args...)...)
	c.Env = d.env()
	c.Stdin = nil
	return c
}

// nativePlay is PlayCmd without ani-cli; nil when the stream can't be found this way.
func (d *Driver) nativePlay(o PlayOpts) *exec.Cmd {
	if d.Shell == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	l, s, err := resolve(ctx, o)
	if err != nil {
		return nil
	}
	dir := d.posDir()
	os.Remove(filepath.Join(dir, posFile))
	title := cmp.Or(o.Title, s.title)
	mediaTitle := fmt.Sprintf("%s Episode %d", title, o.Ep)
	if d.vlc() && o.Room == "" { // watch parties stay on mpv: Syncplay drives it
		p, err := startProxy()
		if err != nil {
			return nil
		}
		return exec.Command(d.VLC, l.vlcArgs(p, mediaTitle, o.Start)...)
	}
	args := l.mpvArgs()
	if o.Skip && s.mal != "" {
		if out, err := d.run("ani-skip", "-i", s.mal, "-e", strconv.Itoa(o.Ep)).Output(); err == nil {
			args = append(args, strings.Fields(string(out))...) // before ours: it sets plain --script-opts
		}
	}
	args = append(args, "--scripts-append="+filepath.Join(dir, "resume.lua"),
		"--script-opts-append=anitv-out="+filepath.Join(dir, posFile))
	if o.Start > 0 && o.Room == "" {
		args = append(args, "--start="+strconv.Itoa(max(0, int(o.Start)-5)))
	}
	args = append(args, "--force-media-title="+mediaTitle)
	if o.Room != "" {
		mpv, err := exec.LookPath(MpvName)
		if err != nil {
			mpv = MpvName
		}
		return d.run(d.Syncplay(), append([]string{"--no-gui", "--no-store", "-a", SyncplayServer, "-r", o.Room,
			"-n", o.Name, "--player-path", mpv, l.url, "--"}, args...)...)
	}
	return d.run(MpvName, append(args, l.url)...)
}

// FindVideo returns the video file ani-cli saved in dir.
func FindVideo(dir string) (string, bool) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, e := range entries {
		if ext := strings.ToLower(filepath.Ext(e.Name())); !e.IsDir() && (ext == ".mp4" || ext == ".mkv") {
			return filepath.Join(dir, e.Name()), true
		}
	}
	return "", false
}

// posDir is where the resume script and its report live.
func (d *Driver) posDir() string {
	if d.PosDir != "" {
		return d.PosDir
	}
	return d.FakeDir
}
