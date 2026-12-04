package ui

import (
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

var (
	accent  = lipgloss.Color("#F25D94")
	muted   = lipgloss.Color("#7D7D8A")
	success = lipgloss.Color("#73D17E")
	surface = lipgloss.Color("#2A2A35")
	violet  = lipgloss.Color("#8B5CF6")
	gold    = lipgloss.Color("#F5C451")

	logoStyle    = lipgloss.NewStyle().Bold(true).Foreground(accent)
	navActive    = lipgloss.NewStyle().Bold(true).Foreground(accent)
	navIdle      = lipgloss.NewStyle().Foreground(muted)
	sectionStyle = lipgloss.NewStyle().Bold(true).MarginTop(1)
	selStyle     = lipgloss.NewStyle().Bold(true).Foreground(accent)
	dimStyle     = lipgloss.NewStyle().Foreground(muted)
	doneStyle    = lipgloss.NewStyle().Foreground(success)
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(accent)
	errStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B"))
	keyStyle     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#E8E8F0")).Background(surface).Padding(0, 1)
	pillActive   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111111")).Background(accent)
)

// gradient colours each cell of s along the given stops.
func gradient(s string, stops ...color.Color) string {
	rs := []rune(s)
	if len(rs) < 2 {
		return lipgloss.NewStyle().Foreground(stops[0]).Render(s)
	}
	var b strings.Builder
	for i, c := range lipgloss.Blend1D(len(rs), stops...) {
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(c).Render(string(rs[i])))
	}
	return b.String()
}

// rule is a w-wide divider fading from the accent into the background.
func rule(w int) string {
	if w <= 0 {
		return ""
	}
	return gradient(strings.Repeat("─", w), accent, violet, surface)
}

// keycaps styles hints like "enter play · q quit": keys as caps, labels dim.
func keycaps(hints string) string {
	var out []string
	for _, seg := range strings.Split(hints, " · ") {
		k, label, _ := strings.Cut(seg, " ")
		s := keyStyle.Render(k)
		if label != "" {
			s += dimStyle.Render(label) // the cap's padding is the space
		}
		out = append(out, s)
	}
	return strings.Join(out, "  ")
}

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
