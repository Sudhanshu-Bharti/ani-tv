package anicli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const (
	MpvName   = "mpv.exe"
	shellName = "bash (Git for Windows)"
)

// vlcPaths are where VLC's installer puts it; it doesn't add itself to PATH.
var vlcPaths = []string{
	filepath.Join(os.Getenv("ProgramFiles"), "VideoLAN", "VLC", "vlc.exe"),
	filepath.Join(os.Getenv("ProgramFiles(x86)"), "VideoLAN", "VLC", "vlc.exe"),
}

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

// freshPath reads the user and system PATH from the registry. A terminal
// opened before `scoop install mpv` still has the old PATH in its environment.
var freshPath = func() string {
	var parts []string
	for _, loc := range []struct {
		root registry.Key
		path string
	}{
		{registry.CURRENT_USER, `Environment`},
		{registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`},
	} {
		k, err := registry.OpenKey(loc.root, loc.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		v, _, err := k.GetStringValue("Path")
		k.Close()
		if err != nil {
			continue
		}
		if exp, err := registry.ExpandString(v); err == nil {
			v = exp
		}
		parts = append(parts, v)
	}
	return strings.Join(parts, ";")
}

// noSpacePath returns p, or its 8.3 short form when p has spaces (common:
// "C:\Users\John Smith\..."), or "" if neither is free of spaces.
func noSpacePath(p string) string {
	if !strings.ContainsAny(p, " \t") {
		return p
	}
	src, err := windows.UTF16PtrFromString(p)
	if err != nil {
		return ""
	}
	buf := make([]uint16, 1024)
	n, err := windows.GetShortPathName(src, &buf[0], uint32(len(buf)))
	if err != nil || n == 0 || int(n) > len(buf) {
		return ""
	}
	if short := windows.UTF16ToString(buf[:n]); !strings.ContainsAny(short, " \t") {
		return short
	}
	return ""
}
