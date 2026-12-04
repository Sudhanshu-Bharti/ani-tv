package ui

import "charm.land/lipgloss/v2"

var (
	accent  = lipgloss.Color("#F25D94")
	muted   = lipgloss.Color("#7D7D8A")
	success = lipgloss.Color("#73D17E")

	logoStyle    = lipgloss.NewStyle().Bold(true).Foreground(accent)
	navActive    = lipgloss.NewStyle().Bold(true).Foreground(accent)
	navIdle      = lipgloss.NewStyle().Foreground(muted)
	sectionStyle = lipgloss.NewStyle().Bold(true).MarginTop(1)
	selStyle     = lipgloss.NewStyle().Bold(true).Foreground(accent)
	dimStyle     = lipgloss.NewStyle().Foreground(muted)
	doneStyle    = lipgloss.NewStyle().Foreground(success)
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(accent)
	errStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B"))
)

// row renders one selectable line with a ▸ marker when focused.
func row(focused bool, s string) string {
	if focused {
		return selStyle.Render("▸ " + s)
	}
	return "  " + s
}
