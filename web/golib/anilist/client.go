package anilist

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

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

var ErrNotFound = errors.New("anilist: not found")

const fields = `id title{romaji english native} description episodes averageScore genres status season seasonYear coverImage{large extraLarge color} bannerImage nextAiringEpisode{episode airingAt}`

const related = `id type format status episodes seasonYear title{romaji english} coverImage{large extraLarge color} nextAiringEpisode{episode airingAt} isAdult`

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
	return c.Browse(ctx, s, "", "", 0, 1)
}

func (c *Client) Browse(ctx context.Context, title, genre, season string, year, page int) ([]Media, error) {
	q := `query($q:String,$g:String,$s:MediaSeason,$y:Int,$p:Int){Page(page:$p,perPage:24){media(search:$q,genre:$g,season:$s,seasonYear:$y,sort:POPULARITY_DESC,type:ANIME,isAdult:false){` + fields + `}}}`
	vars := map[string]any{"p": max(page, 1)}
	if title != "" {
		vars["q"] = title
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
	q := `query($id:Int){Media(id:$id,type:ANIME){` + fields + ` idMal streamingEpisodes{title thumbnail} relations{edges{relationType node{` + related + `}}} recommendations(sort:RATING_DESC,perPage:12){nodes{rating mediaRecommendation{` + related + `}}}}}`
	var out struct {
		Data struct{ Media Media } `json:"data"`
	}
	vars := map[string]any{"id": id}
	if err := c.query(ctx, q, vars, ttlShow, &out); err != nil {
		return Media{}, err
	}
	if s := out.Data.Media.Status; s == "RELEASING" || s == "NOT_YET_RELEASED" {
		if err := c.query(ctx, q, vars, ttlAiring, &out); err != nil {
			return Media{}, err
		}
	}
	m := out.Data.Media
	m.Description = stripHTML(m.Description)
	return m, nil
}

// Schedule lists what airs from the day before now to a week after it, so the seven days ahead are whole in every time zone.
func (c *Client) Schedule(ctx context.Context, now time.Time) ([]Scheduled, error) {
	q := `query($p:Int,$from:Int,$to:Int){Page(page:$p,perPage:50){pageInfo{hasNextPage} airingSchedules(airingAt_greater:$from,airingAt_lesser:$to,sort:TIME){episode airingAt media{` + related + `}}}}`
	day := now.UTC().Truncate(24 * time.Hour) // the same all day, or the cache would never hit
	vars := map[string]any{"from": day.AddDate(0, 0, -1).Unix() - 1, "to": day.AddDate(0, 0, 8).Unix()}
	all := []Scheduled{}
	for p := 1; ; p++ {
		vars["p"] = p
		var out struct {
			Data struct {
				Page struct {
					PageInfo        struct{ HasNextPage bool }
					AiringSchedules []Scheduled
				}
			} `json:"data"`
		}
		if err := c.query(ctx, q, vars, ttlAiring, &out); err != nil {
			return nil, err
		}
		for _, s := range out.Data.Page.AiringSchedules {
			if !s.Media.IsAdult {
				all = append(all, s)
			}
		}
		if !out.Data.Page.PageInfo.HasNextPage {
			return all, nil
		}
	}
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

func (c *Client) query(ctx context.Context, q string, vars map[string]any, ttl time.Duration, out any) error {
	body, _ := json.Marshal(map[string]any{"query": q, "variables": vars})
	sum := sha256.Sum256(body)
	path := filepath.Join(c.CacheDir, "anilist", hex.EncodeToString(sum[:])+".json")

	if st, err := os.Stat(path); err == nil && time.Since(st.ModTime()) < ttl {
		if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, out) == nil {
			return nil
		}
	}
	b, netErr := c.fetch(ctx, body)
	if netErr == nil {
		if err := json.Unmarshal(b, out); err != nil {
			return err
		}
		os.MkdirAll(filepath.Dir(path), 0o755)
		os.WriteFile(path, b, 0o644)
		return nil
	}
	if b, err := os.ReadFile(path); err == nil && json.Unmarshal(b, out) == nil {
		return nil
	}
	return netErr
}

func (c *Client) fetch(ctx context.Context, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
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
