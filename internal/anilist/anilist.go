// Package anilist reads public anime metadata from AniList with a file cache, and, for a
// linked account, syncs watch progress.
package anilist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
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
	StreamingEpisodes []StreamingEpisode `json:"streamingEpisodes"` // only filled by Get
	Relations         struct {
		Edges []struct {
			RelationType string  `json:"relationType"`
			Node         Related `json:"node"`
		} `json:"edges"`
	} `json:"relations"` // only filled by Get
}

// Related is a show linked to another, such as its sequel.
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

// Seasons returns the season before and after this one, preferring a series
// over a movie or special when AniList links both; nil when there is none.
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

// StreamingEpisode is titled "Episode n - Title".
type StreamingEpisode struct {
	Title     string `json:"title"`
	Thumbnail string `json:"thumbnail"`
}

// EpisodeTitle returns the title of episode n from "Episode n - Title", or "".
func (m Media) EpisodeTitle(n int) string {
	t, _ := m.episode(n)
	return t
}

// EpisodeThumb returns episode n's thumbnail URL, or "".
func (m Media) EpisodeThumb(n int) string {
	_, u := m.episode(n)
	return u
}

func (m Media) episode(n int) (title, thumb string) {
	prefix := fmt.Sprintf("Episode %d - ", n)
	for _, e := range m.StreamingEpisodes {
		if t, ok := strings.CutPrefix(e.Title, prefix); ok {
			return t, e.Thumbnail
		}
	}
	return "", ""
}

// CurrentSeason is AniList's season for t; December belongs to next year's WINTER.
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

// Name is the display title: English when AniList has one, else romaji.
func (m Media) Name() string {
	if m.Title.English != "" {
		return m.Title.English
	}
	return m.Title.Romaji
}

type Client struct {
	Endpoint string
	CacheDir string
	HTTP     *http.Client
}

func New(cacheDir string) *Client {
	return &Client{
		Endpoint: "https://graphql.anilist.co",
		CacheDir: cacheDir,
		HTTP:     &http.Client{Timeout: 15 * time.Second},
	}
}

const fields = `id title{romaji english} description episodes averageScore genres status season seasonYear coverImage{large extraLarge color} bannerImage nextAiringEpisode{episode airingAt}`

const (
	ttlList   = 6 * time.Hour
	ttlShow   = 7 * 24 * time.Hour
	ttlAiring = 3 * time.Hour
)

func (c *Client) Trending(ctx context.Context) ([]Media, error) {
	q := `{Page(perPage:20){media(type:ANIME,sort:TRENDING_DESC,isAdult:false){` + fields + `}}}`
	return c.page(ctx, q, nil)
}

func (c *Client) Search(ctx context.Context, s string) ([]Media, error) {
	return c.Browse(ctx, s, "", "", 0)
}

// Browse searches by title and/or filters; empty values mean "any".
// With no title, results are sorted by popularity.
func (c *Client) Browse(ctx context.Context, title, genre, season string, year int) ([]Media, error) {
	q := `query($q:String,$g:String,$s:MediaSeason,$y:Int,$sort:[MediaSort]){Page(perPage:20){media(search:$q,genre:$g,season:$s,seasonYear:$y,sort:$sort,type:ANIME,isAdult:false){` + fields + `}}}`
	// Unset filters must be left out: AniList treats an explicit null as a filter and returns nothing.
	vars := map[string]any{"sort": []string{"POPULARITY_DESC"}}
	if title != "" {
		vars["q"], vars["sort"] = title, []string{"SEARCH_MATCH"}
	}
	if genre != "" {
		vars["g"] = genre
	}
	if season != "" {
		vars["s"] = season
	}
	if year > 0 {
		vars["y"] = year
	}
	return c.page(ctx, q, vars)
}

func (c *Client) Popular(ctx context.Context, season string, year int) ([]Media, error) {
	q := `query($s:MediaSeason,$y:Int){Page(perPage:20){media(type:ANIME,season:$s,seasonYear:$y,sort:POPULARITY_DESC,isAdult:false){` + fields + `}}}`
	return c.page(ctx, q, map[string]any{"s": season, "y": year})
}

func (c *Client) Get(ctx context.Context, id int) (Media, error) {
	q := `query($id:Int){Media(id:$id,type:ANIME){` + fields + ` streamingEpisodes{title thumbnail} relations{edges{relationType node{id type format title{romaji english}}}}}}`
	var out struct {
		Data struct{ Media Media } `json:"data"`
	}
	vars := map[string]any{"id": id}
	if err := c.query(ctx, q, vars, ttlShow, &out); err != nil {
		return Media{}, err
	}
	// Airing shows gain episodes weekly: re-check their cache after a few hours
	// (a fresh cache file is served without a network call).
	if s := out.Data.Media.Status; s == "RELEASING" || s == "NOT_YET_RELEASED" {
		if err := c.query(ctx, q, vars, ttlAiring, &out); err != nil {
			return Media{}, err
		}
	}
	m := out.Data.Media
	m.Description = stripHTML(m.Description)
	return m, nil
}

func (c *Client) page(ctx context.Context, q string, vars map[string]any) ([]Media, error) {
	var out struct {
		Data struct{ Page struct{ Media []Media } } `json:"data"`
	}
	if err := c.query(ctx, q, vars, ttlList, &out); err != nil {
		return nil, err
	}
	ms := out.Data.Page.Media
	for i := range ms {
		ms[i].Description = stripHTML(ms[i].Description)
	}
	return ms, nil
}

// query serves fresh cache, else the network, else stale cache of any age.
func (c *Client) query(ctx context.Context, q string, vars map[string]any, ttl time.Duration, out any) error {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	sum := sha256.Sum256(body)
	path := filepath.Join(c.CacheDir, "anilist", hex.EncodeToString(sum[:])+".json")

	if st, err := os.Stat(path); err == nil && time.Since(st.ModTime()) < ttl {
		if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, out) == nil {
			return nil
		}
	}
	b, netErr := c.fetch(ctx, body, "")
	if netErr == nil {
		if err := json.Unmarshal(b, out); err != nil {
			return err
		}
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, b, 0o644) // cache write failure only costs a refetch
		return nil
	}
	if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, out) == nil {
		return nil
	}
	return netErr
}

func (c *Client) fetch(ctx context.Context, body []byte, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	switch {
	case resp.StatusCode == http.StatusUnauthorized && token != "":
		return nil, ErrSignedOut
	case resp.StatusCode == http.StatusBadRequest && token != "":
		return b, nil // GraphQL errors come back as 400 with a body that says why
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("anilist: HTTP %d", resp.StatusCode)
	}
	return b, nil
}

var (
	brRe  = regexp.MustCompile(`(?i)<br\s*/?>\s*`)
	tagRe = regexp.MustCompile(`<[^>]*>`)
)

func stripHTML(s string) string {
	s = brRe.ReplaceAllString(s, "\n")
	s = tagRe.ReplaceAllString(s, "")
	return strings.TrimSpace(strings.NewReplacer("&quot;", `"`, "&amp;", "&", "&#039;", "'", "&lt;", "<", "&gt;", ">").Replace(s))
}
