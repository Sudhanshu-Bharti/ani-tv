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
	case path == "master.m3u8":
		proxyPlaylist(w, r, s, stream, token)
	case strings.HasPrefix(path, "seg/"):
		proxySegment(w, r, s, stream, token, path[4:])
	case path == "subs":
		proxyDirect(w, r, stream, stream.Sub)
	case path == "audio":
		proxyDirect(w, r, stream, stream.Audio)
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

func proxyPlaylist(w http.ResponseWriter, r *http.Request, s *Store, stream Stream, token string) {
	body, err := fetchWithHeaders(r.Context(), stream.URL, stream.Referer, stream.Origin)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}

	lines := strings.Split(string(body), "\n")
	var out []string
	var newDomains []string
	for i, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "#EXT-X-STREAM-INF:") || strings.HasPrefix(line, "#EXT-X-I-FRAME-STREAM-INF:") {
			line = rewriteURIs(line, token, stream.URL)
			out = append(out, line)
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-MEDIA:") {
			line = rewriteURIs(line, token, stream.URL)
			out = append(out, line)
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-MAP:") {
			line = rewriteURIs(line, token, stream.URL)
			out = append(out, line)
			continue
		}
		if strings.HasPrefix(line, "#EXT-X-KEY:") {
			line = rewriteURIs(line, token, stream.URL)
			out = append(out, line)
			continue
		}
		if line != "" && !strings.HasPrefix(line, "#") && i > 0 {
			absURL := resolveURL(line, stream.URL)
			if parsed, e := url.Parse(absURL); e == nil && parsed.Host != "" {
				newDomains = append(newDomains, parsed.Host)
			}
			encoded := base64.URLEncoding.EncodeToString([]byte(absURL))
			line = fmt.Sprintf("/api/proxy/%s/seg/%s", token, encoded)
		}
		out = append(out, line)
	}

	s.addDomains(token, newDomains)

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	fmt.Fprint(w, strings.Join(out, "\n"))
}

func rewriteURIs(line, token, baseURL string) string {
	re := uriRe
	return re.ReplaceAllStringFunc(line, func(match string) string {
		inner := match[5 : len(match)-1] // strip URI="..."
		absURL := resolveURL(inner, baseURL)
		encoded := base64.URLEncoding.EncodeToString([]byte(absURL))
		return fmt.Sprintf(`URI="/api/proxy/%s/seg/%s"`, token, encoded)
	})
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
		rewritten := rewriteSubPlaylist(string(body), target, token)
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		fmt.Fprint(w, rewritten)
		return
	}
	if strings.HasSuffix(target, ".vtt") || strings.HasSuffix(target, ".srt") {
		ct = "text/vtt"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(body)
}

func rewriteSubPlaylist(body, baseURL, token string) string {
	lines := strings.Split(body, "\n")
	var out []string
	for _, line := range lines {
		line = strings.TrimRight(line, "\r")
		if strings.HasPrefix(line, "#EXT-X-KEY:") || strings.HasPrefix(line, "#EXT-X-MAP:") {
			line = rewriteURIs(line, token, baseURL)
			out = append(out, line)
			continue
		}
		if line != "" && !strings.HasPrefix(line, "#") {
			absURL := resolveURL(line, baseURL)
			encoded := base64.URLEncoding.EncodeToString([]byte(absURL))
			line = fmt.Sprintf("/api/proxy/%s/seg/%s", token, encoded)
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func proxyDirect(w http.ResponseWriter, r *http.Request, stream Stream, target string) {
	if target == "" {
		http.Error(w, "not available", 404)
		return
	}
	body, err := fetchWithHeaders(r.Context(), target, stream.Referer, stream.Origin)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Write(body)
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
