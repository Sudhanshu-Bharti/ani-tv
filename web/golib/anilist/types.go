package anilist

import (
	"fmt"
	"strings"
	"time"
)

type Media struct {
	ID    int `json:"id"`
	Title struct {
		Romaji  string `json:"romaji"`
		English string `json:"english"`
	} `json:"title"`
	Description  string   `json:"description"`
	Episodes     int      `json:"episodes"`
	AverageScore int      `json:"averageScore"`
	Genres       []string `json:"genres"`
	Status       string   `json:"status"`
	Season       string   `json:"season"`
	SeasonYear   int      `json:"seasonYear"`
	CoverImage   struct {
		Large      string `json:"large"`
		ExtraLarge string `json:"extraLarge"`
		Color      string `json:"color"`
	} `json:"coverImage"`
	BannerImage       string `json:"bannerImage"`
	NextAiringEpisode *struct {
		Episode  int   `json:"episode"`
		AiringAt int64 `json:"airingAt"`
	} `json:"nextAiringEpisode"`
	StreamingEpisodes []StreamingEpisode `json:"streamingEpisodes"`
	Relations         struct {
		Edges []struct {
			RelationType string  `json:"relationType"`
			Node         Related `json:"node"`
		} `json:"edges"`
	} `json:"relations"`
}

type Related struct {
	ID     int    `json:"id"`
	Type   string `json:"type"`
	Format string `json:"format"`
	Title  struct {
		Romaji  string `json:"romaji"`
		English string `json:"english"`
	} `json:"title"`
}

func (r Related) Name() string {
	if r.Title.English != "" {
		return r.Title.English
	}
	return r.Title.Romaji
}

type StreamingEpisode struct {
	Title     string `json:"title"`
	Thumbnail string `json:"thumbnail"`
}

func (m Media) Name() string {
	if m.Title.English != "" {
		return m.Title.English
	}
	return m.Title.Romaji
}

func (m Media) EpisodeTitle(n int) string {
	prefix := fmt.Sprintf("Episode %d - ", n)
	for _, e := range m.StreamingEpisodes {
		if t, ok := strings.CutPrefix(e.Title, prefix); ok {
			return t
		}
	}
	return ""
}

func (m Media) Seasons() (prev, next *Related) {
	pick := func(rel string) *Related {
		var best *Related
		for i, e := range m.Relations.Edges {
			if e.RelationType != rel || e.Node.Type != "ANIME" {
				continue
			}
			if best == nil || (!series(best.Format) && series(e.Node.Format)) {
				best = &m.Relations.Edges[i].Node
			}
		}
		return best
	}
	return pick("PREQUEL"), pick("SEQUEL")
}

func series(format string) bool { return format == "TV" || format == "TV_SHORT" || format == "ONA" }

func CurrentSeason(t time.Time) (string, int) {
	switch m := t.Month(); {
	case m == time.December:
		return "WINTER", t.Year() + 1
	case m <= time.February:
		return "WINTER", t.Year()
	case m <= time.May:
		return "SPRING", t.Year()
	case m <= time.August:
		return "SUMMER", t.Year()
	}
	return "FALL", t.Year()
}
