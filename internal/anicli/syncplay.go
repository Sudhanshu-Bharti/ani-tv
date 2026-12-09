package anicli

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// SyncplayServer is Syncplay's free public server; rooms are private by name.
const SyncplayServer = "syncplay.pl:8999"

// syncplayMpv is the player ani-cli runs for a watch party. ani-cli treats any
// player named *mpv* as mpv and waits for it, so this takes mpv's arguments
// (the episode URL last) and hands them to Syncplay, which starts mpv itself.
const syncplayMpv = `#!/bin/sh
url=
for a; do
	shift
	[ -n "$url" ] && set -- "$@" "$url"
	url=$a
done
exec "$ANI_TV_SYNCPLAY" --no-gui --no-store -a "$ANI_TV_SERVER" -r "$ANI_TV_ROOM" -n "$ANI_TV_NAME" --player-path "$ANI_TV_MPV" "$url" -- "$@"
`

// Syncplay returns how to start Syncplay, or "" when it isn't installed.
// On Windows only SyncplayConsole.exe can run without its window (Syncplay.exe
// and Scoop's shim for it exit at once), and no installer puts that on PATH.
func (d *Driver) Syncplay() string {
	if runtime.GOOS != "windows" && d.Has("syncplay") {
		return "syncplay"
	}
	var dirs []string
	switch runtime.GOOS {
	case "windows":
		scoop := os.Getenv("SCOOP")
		if home, err := os.UserHomeDir(); scoop == "" && err == nil {
			scoop = filepath.Join(home, "scoop")
		}
		dirs = append(dirs, filepath.Join(scoop, "apps", "syncplay", "current"))
		for _, k := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
			if dir := os.Getenv(k); dir != "" {
				dirs = append(dirs, filepath.Join(dir, "Syncplay"), filepath.Join(dir, "Programs", "Syncplay"))
			}
		}
		for _, dir := range dirs {
			if p := filepath.Join(dir, "SyncplayConsole.exe"); exists(p) {
				return filepath.ToSlash(p)
			}
		}
	case "darwin":
		if p := "/Applications/Syncplay.app/Contents/MacOS/Syncplay"; exists(p) {
			return p
		}
	}
	return ""
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

// partyEnv makes ani-cli play through Syncplay in room.
func (d *Driver) partyEnv(room, name string) []string {
	mpv, err := exec.LookPath(MpvName)
	if err != nil {
		mpv = MpvName
	}
	return []string{"ANI_CLI_PLAYER=syncplay-mpv", "ANI_TV_SYNCPLAY=" + d.Syncplay(), "ANI_TV_SERVER=" + SyncplayServer,
		"ANI_TV_ROOM=" + room, "ANI_TV_NAME=" + name, "ANI_TV_MPV=" + mpv}
}
