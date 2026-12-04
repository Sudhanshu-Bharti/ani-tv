package ui

import (
	"runtime"
	"strings"

	"charm.land/lipgloss/v2"
)

func installHint(goos string) string {
	switch goos {
	case "windows":
		return "Install Git for Windows (https://git-scm.com), then run:\n  scoop install ani-cli mpv"
	case "darwin":
		return "Run:\n  brew install ani-cli mpv\nUse mpv itself, not IINA."
	default:
		return "Install ani-cli and mpv with your package manager (native mpv, not Flatpak).\nSee https://github.com/pystardust/ani-cli#install"
	}
}

func setupView(missing []string, w int) string {
	var b strings.Builder
	b.WriteString(logoStyle.Render("ani-tv") + " needs a couple of things first.\n\n")
	b.WriteString("Missing: " + errStyle.Render(strings.Join(missing, ", ")) + "\n\n")
	b.WriteString(installHint(runtime.GOOS) + "\n\n")
	b.WriteString(dimStyle.Render("Then start ani-tv again.  q quit"))
	return lipgloss.NewStyle().Width(w).Padding(1, 2).Render(b.String())
}
