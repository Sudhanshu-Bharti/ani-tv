package scraper

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// grant is what a proxy link carries. The link holds everything itself, because on Vercel
// the next request may reach a server that has never seen this stream.
type grant struct {
	URL     string `json:"u"`
	Referer string `json:"r,omitempty"`
	Origin  string `json:"o,omitempty"`
	Audio   string `json:"a,omitempty"`
	Sub     string `json:"s,omitempty"`
	Rungs   []Rung `json:"v,omitempty"`
	File    bool   `json:"f,omitempty"`
	Expires int64  `json:"e"`
}

// Carries the video itself: see worker/. Vercel's free plan has room for about 20 episodes a month.
const videoWorker = "https://ani-tv-video.shubham01legend.workers.dev/"

// sealer encrypts links, so nobody can write one that makes the proxy fetch an address of their choice.
var sealer = sync.OnceValue(func() cipher.AEAD {
	key, err := base64.StdEncoding.DecodeString(os.Getenv("STREAM_KEY"))
	if err != nil {
		panic(fmt.Errorf("STREAM_KEY: %w", err))
	}
	if len(key) == 0 { // one process on someone's own computer needs no shared key
		key = make([]byte, 32)
		rand.Read(key)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		panic(err)
	}
	gcm, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		panic(err)
	}
	return gcm
})

func (g grant) seal() string {
	b, _ := json.Marshal(g)
	return base64.RawURLEncoding.EncodeToString(sealer().Seal(nil, nil, b, nil))
}

func open(token string) (g grant, ok bool) {
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return g, false
	}
	if b, err = sealer().Open(nil, nil, b, nil); err != nil || json.Unmarshal(b, &g) != nil {
		return g, false
	}
	return g, time.Now().Unix() < g.Expires
}

// Token makes the part of a proxy link that stands for a stream.
func Token(s Stream) string {
	return grant{s.URL, s.Referer, s.Origin, s.Audio, s.Sub, s.Rungs, s.File, time.Now().Add(6 * time.Hour).Unix()}.seal()
}

// PlayURL is where the player finds the stream that token stands for.
func PlayURL(s Stream, token string) string {
	switch {
	case !s.File:
		return "/api/proxy/" + token + "/master.m3u8"
	case os.Getenv("STREAM_KEY") != "":
		return videoWorker + token
	}
	return "/api/proxy/" + token + "/file"
}

func ProxyHandler(w http.ResponseWriter, r *http.Request, token, path string) {
	g, ok := open(token)
	if !ok {
		http.Error(w, "stream expired", http.StatusGone)
		return
	}

	switch {
	case path == "master.m3u8" && (g.Audio != "" || len(g.Rungs) > 0):
		writeMaster(w, g, token)
	case path == "master.m3u8", path == "video":
		proxyPlaylist(w, r, g, g.URL)
	case path == "seg":
		proxySegment(w, r, g)
	case path == "file" && g.File:
		proxyFile(w, r, g)
	case path == "subs":
		proxySubs(w, r, g)
	case path == "audio":
		proxyPlaylist(w, r, g, g.Audio)
	default:
		http.Error(w, "not found", 404)
	}
}

// writeMaster lists every size the player may choose from, and the audio when that comes separately.
func writeMaster(w http.ResponseWriter, g grant, token string) {
	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	fmt.Fprintln(w, "#EXTM3U")
	group := ""
	if g.Audio != "" {
		group = `,AUDIO="audio"`
		fmt.Fprintf(w, `#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="audio",NAME="audio",DEFAULT=YES,AUTOSELECT=YES,URI="/api/proxy/%s/audio"`+"\n", token)
	}
	if len(g.Rungs) == 0 {
		fmt.Fprintf(w, "#EXT-X-STREAM-INF:BANDWIDTH=5000000%s\n/api/proxy/%s/video\n", group, token)
	}
	for _, r := range g.Rungs {
		one := grant{URL: r.URL, Referer: g.Referer, Origin: g.Origin, Expires: g.Expires}
		fmt.Fprintf(w, "#EXT-X-STREAM-INF:%s%s\n/api/proxy/%s/video\n", r.Info, group, one.seal())
	}
}

func proxyPlaylist(w http.ResponseWriter, r *http.Request, g grant, target string) {
	if target == "" {
		http.Error(w, "not available", 404)
		return
	}
	body, err := fetchWithHeaders(r.Context(), target, g.Referer, g.Origin)
	if err != nil {
		upstreamError(w, err)
		return
	}
	writePlaylist(w, g, string(body), target)
}

// writePlaylist points every URL in the playlist back at the proxy.
func writePlaylist(w http.ResponseWriter, g grant, body, baseURL string) {
	proxied := func(u string) string {
		seg := grant{URL: resolveURL(u, baseURL), Referer: g.Referer, Origin: g.Origin, Expires: g.Expires}
		if os.Getenv("STREAM_KEY") != "" && !isPlaylist(seg.URL) {
			return videoWorker + seg.seal()
		}
		return "/api/proxy/" + seg.seal() + "/seg"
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

	w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
	fmt.Fprint(w, strings.Join(lines, "\n"))
}

func isPlaylist(u string) bool {
	return strings.HasSuffix(u, ".m3u8") || strings.Contains(u, ".m3u8?")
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

// upstreamError answers 504 when the server was too slow: the player gives up on those sooner.
func upstreamError(w http.ResponseWriter, err error) {
	code := http.StatusBadGateway
	if errors.Is(err, context.DeadlineExceeded) {
		code = http.StatusGatewayTimeout
	}
	http.Error(w, err.Error(), code)
}

func proxySegment(w http.ResponseWriter, r *http.Request, g grant) {
	target := g.URL
	body, err := fetchWithHeaders(r.Context(), target, g.Referer, g.Origin)
	if err != nil {
		upstreamError(w, err)
		return
	}

	ct := "application/octet-stream"
	if isPlaylist(target) {
		writePlaylist(w, g, string(body), target)
		return
	}
	if strings.HasSuffix(target, ".vtt") || strings.HasSuffix(target, ".srt") {
		ct = "text/vtt"
	}
	w.Header().Set("Content-Type", ct)
	w.Write(body)
}

// A file takes as long as the episode to send, so only the wait for its start is limited.
var fileClient = func() *http.Client {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.ResponseHeaderTimeout = 10 * time.Second
	return &http.Client{Transport: t}
}()

// proxyFile passes on the part of a file that the browser asks for. worker/ does the same for the public site.
func proxyFile(w http.ResponseWriter, r *http.Request, g grant) {
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, g.URL, nil)
	if err != nil {
		upstreamError(w, err)
		return
	}
	req.Header.Set("User-Agent", miruroAgent)
	for k, v := range map[string]string{"Referer": g.Referer, "Origin": g.Origin, "Range": r.Header.Get("Range")} {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	resp, err := fileClient.Do(req)
	if err != nil {
		upstreamError(w, err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		upstreamError(w, fmt.Errorf("video server: HTTP %d", resp.StatusCode))
		return
	}
	for _, k := range []string{"Accept-Ranges", "Content-Length", "Content-Range"} {
		if v := resp.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.Header().Set("Content-Type", "video/mp4")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

func proxySubs(w http.ResponseWriter, r *http.Request, g grant) {
	if g.Sub == "" {
		http.Error(w, "not available", 404)
		return
	}
	body, err := fetchWithHeaders(r.Context(), g.Sub, g.Referer, g.Origin)
	if err != nil {
		upstreamError(w, err)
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
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("video server: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 32<<20))
}
