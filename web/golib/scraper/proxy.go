package scraper

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

type entry struct {
	stream  Stream
	domains []string
	expires time.Time
}

type Store struct {
	mu      sync.RWMutex
	entries map[string]entry
}

func NewStore() *Store {
	return &Store{entries: make(map[string]entry)}
}

func Register(s *Store, stream Stream) string {
	b := make([]byte, 16)
	rand.Read(b)
	token := hex.EncodeToString(b)

	domains := extractDomains(stream)

	s.mu.Lock()
	s.entries[token] = entry{
		stream:  stream,
		domains: domains,
		expires: time.Now().Add(6 * time.Hour),
	}
	s.mu.Unlock()
	return token
}

func (s *Store) Get(token string) (Stream, bool) {
	s.mu.RLock()
	e, ok := s.entries[token]
	s.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		return Stream{}, false
	}
	return e.stream, true
}

func extractDomains(s Stream) []string {
	seen := map[string]bool{}
	for _, u := range []string{s.URL, s.Referer, s.Origin, s.Audio, s.Sub} {
		if u == "" {
			continue
		}
		if parsed, err := url.Parse(u); err == nil && parsed.Host != "" {
			seen[parsed.Host] = true
		}
	}
	out := make([]string, 0, len(seen))
	for d := range seen {
		out = append(out, d)
	}
	return out
}

func ProxyHandler(s *Store, w http.ResponseWriter, r *http.Request, token, path string) {
	s.mu.RLock()
	e, ok := s.entries[token]
	s.mu.RUnlock()
	if !ok || time.Now().After(e.expires) {
		http.Error(w, "stream expired", http.StatusGone)
		return
	}

	stream := e.stream

	switch {
	case path == "master.m3u8" && stream.Audio != "":
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		fmt.Fprintf(w, `#EXTM3U
#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio",NAME="audio",DEFAULT=YES,AUTOSELECT=YES,URI="/api/proxy/%[1]s/audio"
#EXT-X-STREAM-INF:BANDWIDTH=5000000,AUDIO="audio"
/api/proxy/%[1]s/video
`, token)
	case path == "master.m3u8", path == "video":
		proxyPlaylist(w, r, s, stream, token, stream.URL)
	case strings.HasPrefix(path, "seg/"):
		proxySegment(w, r, s, stream, token, path[4:])
	case path == "subs":
		proxySubs(w, r, stream)
	case path == "audio":
		proxyPlaylist(w, r, s, stream, token, stream.Audio)
	default:
		http.Error(w, "not found", 404)
	}
}

func (s *Store) addDomains(token string, hosts []string) {
	if len(hosts) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[token]
	if !ok {
		return
	}
	seen := make(map[string]bool, len(e.domains))
	for _, d := range e.domains {
		seen[d] = true
	}
	for _, h := range hosts {
		if !seen[h] {
			e.domains = append(e.domains, h)
			seen[h] = true
		}
	}
	s.entries[token] = e
}

func proxyPlaylist(w http.ResponseWriter, r *http.Request, s *Store, stream Stream, token, target string) {
	if target == "" {
		http.Error(w, "not available", 404)
		return
	}
	body, err := fetchWithHeaders(r.Context(), target, stream.Referer, stream.Origin)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	writePlaylist(w, s, token, string(body), target)
}

// writePlaylist points every URL in the playlist back at the proxy and allows the hosts it names.
func writePlaylist(w http.ResponseWriter, s *Store, token, body, baseURL string) {
	var hosts []string
	proxied := func(u string) string {
		absURL := resolveURL(u, baseURL)
		if parsed, err := url.Parse(absURL); err == nil && parsed.Host != "" {
			hosts = append(hosts, parsed.Host)
		}
		return fmt.Sprintf("/api/proxy/%s/seg/%s", token, base64.URLEncoding.EncodeToString([]byte(absURL)))
	}

	lines := strings.Split(body, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "#") {
			line = uriRe.ReplaceAllStringFunc(line, func(m string) string {
				return `URI="` + proxied(m[5:len(m)-1]) + `"`
			})
		} else if line != "" {
			line = proxied(line)
		}
		lines[i] = line
	}
	s.addDomains(token, hosts)

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	fmt.Fprint(w, strings.Join(lines, "\n"))
}

func resolveURL(u, baseURL string) string {
	switch {
	case strings.HasPrefix(u, "//"):
		return "https:" + u
	case strings.HasPrefix(u, "/"):
		if m := hostRe.FindString(baseURL); m != "" {
			return m + u
		}
		return u
	case strings.HasPrefix(u, "http://"), strings.HasPrefix(u, "https://"):
		return u
	}
	dir, _, _ := strings.Cut(baseURL, "?")
	return dir[:strings.LastIndex(dir, "/")+1] + u
}

func proxySegment(w http.ResponseWriter, r *http.Request, s *Store, stream Stream, token, encoded string) {
	raw, err := base64.URLEncoding.DecodeString(encoded)
	if err != nil {
		http.Error(w, "bad segment encoding", 400)
		return
	}
	target := string(raw)

	parsed, err := url.Parse(target)
	if err != nil {
		http.Error(w, "bad segment URL", 400)
		return
	}
	s.mu.RLock()
	e := s.entries[token]
	domains := e.domains
	s.mu.RUnlock()
	allowed := false
	for _, d := range domains {
		if parsed.Host == d {
			allowed = true
			break
		}
	}
	if !allowed {
		http.Error(w, "domain not allowed", 403)
		return
	}

	body, err := fetchWithHeaders(r.Context(), target, stream.Referer, stream.Origin)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}

	ct := "application/octet-stream"
	if strings.HasSuffix(target, ".m3u8") || strings.Contains(target, ".m3u8?") {
		writePlaylist(w, s, token, string(body), target)
		return
	}
	if strings.HasSuffix(target, ".vtt") || strings.HasSuffix(target, ".srt") {
		ct = "text/vtt"
	}
	w.Header().Set("Content-Type", ct)
	w.Write(body)
}

func proxySubs(w http.ResponseWriter, r *http.Request, stream Stream) {
	if stream.Sub == "" {
		http.Error(w, "not available", 404)
		return
	}
	body, err := fetchWithHeaders(r.Context(), stream.Sub, stream.Referer, stream.Origin)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "text/vtt; charset=utf-8")
	fmt.Fprint(w, toVTT(string(body)))
}

var srtTimeRe = regexp.MustCompile(`(\d\d:\d\d:\d\d),(\d{3})`)

// toVTT converts SRT and ASS, which browsers cannot show, to WebVTT.
func toVTT(sub string) string {
	sub = strings.ReplaceAll(strings.TrimPrefix(sub, "\ufeff"), "\r", "")
	if strings.HasPrefix(sub, "WEBVTT") {
		return mergeRepeats(sub)
	}
	if strings.Contains(sub, "[Script Info]") || strings.Contains(sub, "\nDialogue:") {
		return mergeRepeats(assToVTT(sub))
	}
	return mergeRepeats("WEBVTT\n\n" + srtTimeRe.ReplaceAllString(sub, "$1.$2"))
}

var cueRe = regexp.MustCompile(`(?s)^\n*(?:[^\n]*\n)?([\d:.]+) --> ([\d:.]+)[^\n]*\n(.*)$`)

// mergeRepeats turns the same words shown again without a break into one cue. Animated signs and
// karaoke have a cue for every frame and layer, which flickers in a browser.
func mergeRepeats(vtt string) string {
	type shown struct {
		at         int
		start, end string
	}
	var out []string
	last := map[string]*shown{}
	for _, block := range strings.Split(vtt, "\n\n") {
		if m := cueRe.FindStringSubmatch(block); m != nil {
			start, end, text := m[1], m[2], strings.TrimSpace(m[3])
			// Times compare as text only when both have hours or neither does.
			if s := last[text]; s != nil && len(s.end) == len(start) && len(s.end) == len(end) && start >= s.start && start <= s.end {
				if end > s.end {
					out[s.at] = strings.Replace(out[s.at], " --> "+s.end, " --> "+end, 1)
					s.end = end
				}
				continue
			}
			last[text] = &shown{len(out), start, end}
		}
		out = append(out, block)
	}
	return strings.TrimRight(strings.Join(out, "\n\n"), "\n") + "\n"
}

func fetchWithHeaders(ctx context.Context, target, referer, origin string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", miruroAgent)
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}
