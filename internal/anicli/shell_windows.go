package anicli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	MpvName   = "mpv.exe"
	shellName = "bash (Git for Windows)"
)

// findShell returns Git for Windows' bin\bash.exe, which sets up the msys PATH
// ani-cli needs. System32\bash.exe is WSL and is never used.
func findShell() (string, error) {
	if git, err := exec.LookPath("git"); err == nil {
		dir := filepath.Dir(git)
		for range 3 {
			dir = filepath.Dir(dir)
			p := filepath.Join(dir, "bin", "bash.exe")
			if _, err := os.Stat(p); err == nil {
				return p, nil
			}
		}
	}
	if p, err := exec.LookPath("bash"); err == nil && !strings.Contains(strings.ToLower(p), `\system32\`) {
		return p, nil
	}
	return "", errors.New("Git for Windows bash not found")
}
