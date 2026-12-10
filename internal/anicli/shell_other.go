//go:build !windows

package anicli

import (
	"os/exec"
	"strings"
)

const (
	MpvName   = "mpv"
	shellName = "sh"
)

// vlcPaths are where VLC installs when it isn't on PATH.
var vlcPaths = []string{"/Applications/VLC.app/Contents/MacOS/VLC"}

func findShell() (string, error) { return exec.LookPath("sh") }

// freshPath: only Windows terminals keep a stale PATH that we can refresh.
var freshPath = func() string { return "" }

// noSpacePath returns p, or "" if it has spaces (ani-cli would split it).
func noSpacePath(p string) string {
	if strings.ContainsAny(p, " \t") {
		return "" // shortcut: no resume for space-containing cache dirs on macOS/Linux; rare
	}
	return p
}
