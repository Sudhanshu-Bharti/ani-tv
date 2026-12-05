package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/help"
	bkey "charm.land/bubbles/v2/key"
	"charm.land/lipgloss/v2"
)

var (
	accent  = lipgloss.Color("#F25D94")
	muted   = lipgloss.Color("#7D7D8A")
	success = lipgloss.Color("#73D17E")
	surface = lipgloss.Color("#2A2A35")
	violet  = lipgloss.Color("#8B5CF6")
	gold    = lipgloss.Color("#F5C451")
	ink     = lipgloss.Color("#E8E8F0") // default text
	page    = lipgloss.Color("#14141C") // background ani-tv paints, so light-themed terminals look right

	logoStyle, selStyle, dimStyle, doneStyle, titleStyle, errStyle, keyStyle, pillActive, navIdle lipgloss.Style
)

func init() { setTheme(false) }

// setTheme picks the palette; high contrast brightens secondary text and
// surfaces for people who find dim grey hard to read.
func setTheme(high bool) {
	muted, surface = lipgloss.Color("#7D7D8A"), lipgloss.Color("#2A2A35")
	if high {
		muted, surface = lipgloss.Color("#C8C8D4"), lipgloss.Color("#3A3A4A")
	}
	logoStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	navIdle = lipgloss.NewStyle().Foreground(muted)
	selStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	dimStyle = lipgloss.NewStyle().Foreground(muted)
	doneStyle = lipgloss.NewStyle().Foreground(success)
	titleStyle = lipgloss.NewStyle().Bold(true).Foreground(accent)
	errStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF6B6B"))
	keyStyle = lipgloss.NewStyle().Bold(true).Foreground(ink).Background(surface)
	// underline keeps the active tab visible when colours are off (NO_COLOR)
	pillActive = lipgloss.NewStyle().Bold(true).Underline(true).Foreground(lipgloss.Color("#111111")).Background(accent)
}

// gradients memoises gradient: blending per cell is costly and the header
// rule is drawn every frame. Keys include the colours, so theme changes miss.
var gradients = map[string]string{}

// gradient colours each cell of s along the given stops.
func gradient(s string, stops ...color.Color) string {
	k := fmt.Sprint(s, stops)
	if g, ok := gradients[k]; ok {
		return g
	}
	rs := []rune(s)
	if len(rs) < 2 {
		return lipgloss.NewStyle().Foreground(stops[0]).Render(s)
	}
	var b strings.Builder
	for i, c := range lipgloss.Blend1D(len(rs), stops...) {
		b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(c).Render(string(rs[i])))
	}
	gradients[k] = b.String()
	return gradients[k]
}

// rule is a w-wide divider fading from the accent into the background.
func rule(w int) string {
	if w <= 0 {
		return ""
	}
	return gradient(strings.Repeat("─", w), accent, violet, surface)
}

// keycaps renders hints like "enter play · q quit" with the Bubbles help
// component: keys as caps, labels dim, and when w is too narrow it drops
// whole hints from the end (least important last) instead of cutting words.
func keycaps(hints string, w int) string {
	var bs []bkey.Binding
	for _, seg := range strings.Split(hints, " · ") {
		k, label, _ := strings.Cut(seg, " ")
		bs = append(bs, bkey.NewBinding(bkey.WithKeys(k), bkey.WithHelp(k, label)))
	}
	h := help.New()
	h.ShortSeparator = "   "
	h.Styles.ShortKey, h.Styles.ShortDesc = keyStyle, dimStyle
	h.Styles.ShortSeparator, h.Styles.Ellipsis = dimStyle, dimStyle
	h.SetWidth(w)
	return h.ShortHelpView(bs)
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
