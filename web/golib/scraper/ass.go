package scraper

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	assTimeRe = regexp.MustCompile(`^\d:\d\d:\d\d\.\d\d$`)
	assTagRe  = regexp.MustCompile(`\{[^}]*\}`)
	assDrawRe = regexp.MustCompile(`\{[^}]*\\p[1-9][^}]*\}`)
	assTopRe  = regexp.MustCompile(`\{[^}]*\\an[789][^}]*\}`)
	assBlanks = regexp.MustCompile(`\s*\n\s*`)
	assText   = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `\N`, "\n", `\n`, "\n", `\h`, " ")
)

type cue struct{ start, end, settings, text string }

// assToVTT keeps what WebVTT can show of an ASS script: the words, when they appear, italics
// and top or bottom. Fonts, colours, drawings and exact positions are lost.
func assToVTT(sub string) string {
	var (
		format, styles []string
		cues           []cue
		italic, top    = map[string]bool{}, map[string]bool{}
	)
	for _, line := range strings.Split(strings.ReplaceAll(sub, "\r", ""), "\n") {
		kind, rest, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		rest = strings.TrimSpace(rest)
		names := &format
		if kind == "Style" {
			names = &styles
		}
		var f []string
		if len(*names) > 0 {
			f = strings.SplitN(rest, ",", len(*names))
		}
		field := func(name string) string {
			if i := slices.Index(*names, name); i >= 0 && i < len(f) {
				return strings.TrimSpace(f[i])
			}
			return ""
		}
		switch kind {
		case "Format":
			cols := strings.Split(strings.ReplaceAll(rest, " ", ""), ",")
			if slices.Contains(cols, "Text") {
				format = cols
			} else {
				styles = cols
			}
		case "Style":
			align, _ := strconv.Atoi(field("Alignment"))
			top[field("Name")] = align >= 7
			italic[field("Name")] = field("Italic") == "-1"
		case "Dialogue":
			start, end, style, text := field("Start"), field("End"), field("Style"), field("Text")
			if !assTimeRe.MatchString(start) || !assTimeRe.MatchString(end) || assDrawRe.MatchString(text) {
				continue
			}
			c := cue{start: "0" + start + "0", end: "0" + end + "0"}
			if top[style] || assTopRe.MatchString(text) {
				c.settings = " line:5%"
			}
			c.text = strings.TrimSpace(assBlanks.ReplaceAllString(assText.Replace(assTagRe.ReplaceAllString(text, "")), "\n"))
			if c.text == "" {
				continue
			}
			if italic[style] {
				c.text = "<i>" + c.text + "</i>"
			}
			cues = append(cues, c)
		}
	}
	slices.SortStableFunc(cues, func(a, b cue) int { return cmp.Compare(a.start, b.start) })
	var b strings.Builder
	b.WriteString("WEBVTT\n")
	for _, c := range cues {
		b.WriteString("\n" + c.start + " --> " + c.end + c.settings + "\n" + c.text + "\n")
	}
	return b.String()
}
