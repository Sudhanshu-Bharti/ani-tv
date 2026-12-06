package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/updates"
)

type latestMsg struct{ tag string }

// checkUpdate asks for the latest release in the background (at most daily).
func (m *Model) checkUpdate() tea.Cmd {
	latest := m.d.LatestRelease
	if latest == nil {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		tag, err := latest(ctx)
		if err != nil {
			return nil // offline or rate-limited: just don't show a notice
		}
		return latestMsg{tag}
	}
}

func (m *Model) onLatest(msg latestMsg) tea.Cmd {
	if !updates.Newer(m.d.Version, msg.tag) {
		return nil
	}
	m.newVersion = msg.tag
	return m.notify("ani-tv " + msg.tag + " is out · press U")
}

func upgradeText(cmd string) string {
	if cmd == "" {
		return "Download it from\n  https://github.com/Sudhanshu-Bharti/ani-tv/releases/latest\nand replace this copy."
	}
	return "Close ani-tv first (Windows can't replace a running program), then run:\n\n  " +
		cmd + "\n\n" + dimStyle.Render("c copies the command.")
}
