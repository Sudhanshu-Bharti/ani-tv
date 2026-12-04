// Package match picks which ani-cli search result is the AniList show.
package match

import (
	"regexp"
	"strconv"
	"strings"

	"ani-tv/internal/anicli"
)

var (
	seasonRe = regexp.MustCompile(`\b(?:season (\d+)|(\d+)(?:st|nd|rd|th) season)\b`)
	partRe   = regexp.MustCompile(`\bpart (\d+)\b`)
	junkRe   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
)

type parsed struct {
	tokens       map[string]bool
	season, part int
}

// parse normalizes a title and pulls out explicit season/part markers.
// Bare trailing numbers ("Kaiju No. 8") are deliberately not seasons.
func parse(title string) parsed {
	s := strings.ToLower(strings.NewReplacer("’", "", "'", "").Replace(title))
	s = junkRe.ReplaceAllString(s, " ")
	p := parsed{season: 1, tokens: map[string]bool{}}
	if m := seasonRe.FindStringSubmatch(s); m != nil {
		p.season, _ = strconv.Atoi(m[1] + m[2])
		s = seasonRe.ReplaceAllString(s, " ")
	}
	if m := partRe.FindStringSubmatch(s); m != nil {
		p.part, _ = strconv.Atoi(m[1])
		s = partRe.ReplaceAllString(s, " ")
	}
	for _, t := range strings.Fields(s) {
		p.tokens[t] = true
	}
	return p
}

func jaccard(a, b map[string]bool) float64 {
	inter := 0
	for t := range a {
		if b[t] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// Best returns the closest result to any of titles. confident means it is
// safe to play without asking: score ≥ 0.8 and clearly ahead of the runner-up.
func Best(titles []string, results []anicli.Result) (anicli.Result, bool) {
	var want []parsed
	season, part := 1, 0
	for _, t := range titles {
		if t == "" {
			continue
		}
		p := parse(t)
		want = append(want, p)
		season, part = max(season, p.season), max(part, p.part)
	}
	var best anicli.Result
	top, second := -1.0, 0.0
	for _, r := range results {
		got := parse(r.Title)
		score := 0.0
		if got.season == season && got.part == part {
			for _, w := range want {
				score = max(score, jaccard(w.tokens, got.tokens))
			}
		}
		if score > top {
			top, second, best = score, max(top, 0), r
		} else if score > second {
			second = score
		}
	}
	if top < 0 {
		return anicli.Result{}, false
	}
	return best, top >= 0.8 && (len(results) == 1 || top-second >= 0.15)
}
