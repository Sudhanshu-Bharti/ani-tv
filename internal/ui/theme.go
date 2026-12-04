package ui

import (
	"image/color"
	"strconv"

	"charm.land/lipgloss/v2"
)

var (
	accent  = lipgloss.Color("#F25D94")
	muted   = lipgloss.Color("#7D7D8A")
	success = lipgloss.Color("#73D17E")
	surface = lipgloss.Color("#2A2A35")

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

// accentFor turns AniList's cover colour into a readable accent on a dark
// background; invalid or missing colours fall back to the theme accent.
func accentFor(hex string) color.Color {
	if len(hex) != 7 || hex[0] != '#' {
		return accent
	}
	v, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return accent
	}
	r, g, b := float64(v>>16&0xff), float64(v>>8&0xff), float64(v&0xff)
	for i := 0; i < 20 && (0.2126*r+0.7152*g+0.0722*b)/255 < 0.35; i++ {
		r, g, b = r+(255-r)*0.15, g+(255-g)*0.15, b+(255-b)*0.15 // blend toward white
	}
	return color.RGBA{uint8(r), uint8(g), uint8(b), 255}
}
