package hanime

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	apiBase    = "https://hanime.tv/api/v8"
	searchAPI  = "https://search.htv-services.com"
	manifestFn = "https://cached.freeanimehentai.net/api/v8/guest/videos"
	client     = &http.Client{Timeout: 12 * time.Second}
)

func sig() http.Header {
	b := make([]byte, 32)
	rand.Read(b)
	return http.Header{
		"X-Signature-Version": {"web2"},
		"X-Signature":         {hex.EncodeToString(b)},
		"X-Time":              {strconv.FormatInt(time.Now().Unix(), 10)},
	}
}

type Item struct {
	ID       int    `json:"id"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Cover    string `json:"cover_url"`
	Views    int    `json:"views"`
	Brand    string `json:"brand"`
	Likes    int    `json:"likes"`
	Released string `json:"released_at,omitempty"`
}

type Stream struct {
	Height         string `json:"height"`
	URL            string `json:"url"`
	IsGuestAllowed bool   `json:"is_guest_allowed"`
}

type VideoInfo struct {
	Slug        string   `json:"slug"`
	Title       string   `json:"title"`
	Poster      string   `json:"poster_url"`
	Description string   `json:"description,omitempty"`
	Brand       string   `json:"brand,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Views       int      `json:"views"`
	Streams     []Stream `json:"streams"`
}

type Tag struct {
	ID          int    `json:"id"`
	Text        string `json:"text"`
	Description string `json:"description"`
	Count       int    `json:"count"`
	Wide        string `json:"wide_image_url"`
}

// cfClearance holds the Cloudflare clearance cookie. Set via SetCookie.
var cfClearance string

func SetCookie(c string) { cfClearance = c }

func get(ctx context.Context, url string, headers http.Header) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")
	req.Header.Set("Referer", "https://hanime.tv/")
	req.Header.Set("Origin", "https://hanime.tv")
	if cfClearance != "" {
		req.AddCookie(&http.Cookie{Name: "cf_clearance", Value: cfClearance})
	}
	for k, vs := range sig() {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	for k, vs := range headers {
		for _, v := range vs {
			req.Header.Set(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("hanime %s: %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func Landing(ctx context.Context, section string) ([]Item, error) {
	data, err := get(ctx, apiBase+"/landing", nil)
	if err != nil {
		return nil, err
	}
	var landing struct {
		Videos   []json.RawMessage `json:"hentai_videos"`
		Sections []struct {
			Title string `json:"title"`
			IDs   []int  `json:"hentai_video_ids"`
		} `json:"sections"`
	}
	if err := json.Unmarshal(data, &landing); err != nil {
		return nil, err
	}
	videoMap := map[int]json.RawMessage{}
	for _, raw := range landing.Videos {
		var v struct{ ID int `json:"id"` }
		json.Unmarshal(raw, &v)
		videoMap[v.ID] = raw
	}
	for _, s := range landing.Sections {
		if !strings.EqualFold(s.Title, section) {
			continue
		}
		var items []Item
		for _, id := range s.IDs {
			if raw, ok := videoMap[id]; ok {
				var it Item
				json.Unmarshal(raw, &it)
				items = append(items, it)
			}
		}
		return items, nil
	}
	return nil, nil
}

func Search(ctx context.Context, query string, tags []string, page int) ([]Item, error) {
	payload := map[string]any{
		"search_text": query,
		"tags":        tags,
		"brands":      []string{},
		"blacklist":   []string{},
		"order_by":    "created_at_unix",
		"ordering":    "desc",
		"page":        strconv.Itoa(page),
	}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, "POST", searchAPI, strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var result struct {
		Hits  string `json:"hits"`
		Page  int    `json:"page"`
		Pages int    `json:"nbPages"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	var items []Item
	json.Unmarshal([]byte(result.Hits), &items)
	return items, nil
}

func BrowseTags(ctx context.Context) ([]Tag, error) {
	data, err := get(ctx, apiBase+"/browse", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Tags []Tag `json:"hentai_tags"`
	}
	json.Unmarshal(data, &result)
	return result.Tags, nil
}

func GetVideo(ctx context.Context, slug string) (*VideoInfo, error) {
	videoAPIURL := apiBase + "/video"
	data, err := get(ctx, videoAPIURL+"/?id="+url.QueryEscape(slug), nil)
	if err != nil {
		return nil, err
	}
	var info struct {
		HV struct {
			ID          int    `json:"id"`
			Name        string `json:"name"`
			Slug        string `json:"slug"`
			Poster      string `json:"poster_url"`
			Cover       string `json:"cover_url"`
			Description string `json:"description"`
			Brand       string `json:"brand"`
			Views       int    `json:"views"`
			Tags        []struct {
				Text string `json:"text"`
			} `json:"hentai_tags"`
		} `json:"hentai_video"`
		Manifest struct {
			Servers []struct {
				Streams []Stream `json:"streams"`
			} `json:"servers"`
		} `json:"videos_manifest"`
	}
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, err
	}

	var streams []Stream
	// Try guest manifest API first
	numID := info.HV.ID
	if mData, err := get(ctx, fmt.Sprintf("%s/%d/manifest", manifestFn, numID), nil); err == nil {
		var m struct {
			Manifest struct {
				Servers []struct {
					Streams []Stream `json:"streams"`
				} `json:"servers"`
			} `json:"videos_manifest"`
		}
		if json.Unmarshal(mData, &m) == nil && len(m.Manifest.Servers) > 0 {
			streams = m.Manifest.Servers[0].Streams
		}
	}
	// Fallback to embedded manifest
	if len(streams) == 0 && len(info.Manifest.Servers) > 0 {
		streams = info.Manifest.Servers[0].Streams
	}

	tags := make([]string, len(info.HV.Tags))
	for i, t := range info.HV.Tags {
		tags[i] = t.Text
	}

	return &VideoInfo{
		Slug:        info.HV.Slug,
		Title:       info.HV.Name,
		Poster:      info.HV.Cover,
		Description: info.HV.Description,
		Brand:       info.HV.Brand,
		Tags:        tags,
		Views:       info.HV.Views,
		Streams:     streams,
	}, nil
}

// ProxyStore holds tokens for HLS proxying (video segments need Referer: hanime.tv).
type ProxyEntry struct {
	URL     string
	Referer string
}

type ProxyStore struct {
	mu      sync.RWMutex
	entries map[string]ProxyEntry
}

var store = &ProxyStore{entries: map[string]ProxyEntry{}}

func Store() *ProxyStore { return store }

func (s *ProxyStore) Register(streamURL string) string {
	b := make([]byte, 16)
	rand.Read(b)
	token := hex.EncodeToString(b)
	s.mu.Lock()
	s.entries[token] = ProxyEntry{URL: streamURL, Referer: "https://hanime.tv/"}
	s.mu.Unlock()
	return token
}

func (s *ProxyStore) Get(token string) (ProxyEntry, bool) {
	s.mu.RLock()
	e, ok := s.entries[token]
	s.mu.RUnlock()
	return e, ok
}
