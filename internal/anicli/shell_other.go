//go:build !windows

package anicli

import "os/exec"

const (
	MpvName   = "mpv"
	shellName = "sh"
)

func findShell() (string, error) { return exec.LookPath("sh") }
