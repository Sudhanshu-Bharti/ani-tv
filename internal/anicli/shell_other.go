//go:build !windows

package anicli

import "os/exec"

const (
	MpvName   = "mpv"
	shellName = "sh"
)

func findShell() (string, error) { return exec.LookPath("sh") }

// freshPath: only Windows terminals keep a stale PATH that we can refresh.
var freshPath = func() string { return "" }
