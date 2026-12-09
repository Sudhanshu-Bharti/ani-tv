package ui

import (
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
)

// installCmd is the one command that installs what ani-tv needs, or "" when
// there isn't one (Linux: it depends on the distro).
func installCmd(goos string) string {
	switch goos {
	case "windows":
		return "scoop bucket add extras; scoop install git ani-cli mpv syncplay"
	case "darwin":
		return "brew install ani-cli mpv && brew install --cask syncplay"
	}
	return ""
}

func installHint(goos string) string {
	switch goos {
	case "windows":
		return "Open PowerShell and run:\n  " + installCmd(goos) + "\nNo Scoop yet? Get it at https://scoop.sh"
	case "darwin":
		return "Open Terminal and run:\n  " + installCmd(goos) + "\nNo Homebrew yet? Get it at https://brew.sh. Use mpv itself, not IINA."
	default:
		return "Install ani-cli, mpv and Syncplay with your package manager (native mpv, not Flatpak).\nSee https://github.com/pystardust/ani-cli#install"
	}
}

func setupView(missing []string, w int, copied bool) string {
	var b strings.Builder
	b.WriteString(gradient("✦ ani-tv", accent, violet) + " needs two free helper programs before it can play anything.\n\n")
	b.WriteString("Missing: " + errStyle.Render(strings.Join(missing, ", ")) + "\n\n")
	b.WriteString(installHint(runtime.GOOS) + "\n\n")
	switch {
	case copied:
		b.WriteString(doneStyle.Render("✓ Copied! Paste it into a terminal and press Enter.") + "\n\n")
	case installCmd(runtime.GOOS) != "":
		b.WriteString(keycaps("c copy the command", 40) + "\n\n")
	}
	b.WriteString(dimStyle.Render("When it's done, start ani-tv again.  q quit"))
	return lipgloss.NewStyle().Width(w).Padding(1, 2).Render(b.String())
}

// downloadHint says how to get a downloader on this OS.
func downloadHint(goos string) string {
	switch goos {
	case "windows":
		return "Downloads need yt-dlp (or ffmpeg). Open PowerShell and run:\n  scoop install yt-dlp\nThen try again."
	case "darwin":
		return "Downloads need yt-dlp (or ffmpeg). Open Terminal and run:\n  brew install yt-dlp\nThen try again."
	}
	return "Downloads need yt-dlp (or ffmpeg). Install it with your package manager, then try again."
}
