package anicli

// A native port of ani-cli's miruro scraper (search, watch page, stream pick).
// ani-cli does this with hundreds of sed/grep/curl processes, which on Windows
// is slow and memory hungry; here it is a few parallel HTTP requests. Anything
// unexpected returns an error and the caller falls back to ani-cli itself.

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

var (
	miruroBase  = "https://miruro.cx"
	miruroAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	httpClient  = &http.Client{Timeout: 10 * time.Second}
	straggle    = time.Second
)

func get(ctx context.Context, u string, hdr map[string]string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", miruroAgent)
	for k, v := range hdr {
		if v != "" {
			req.Header.Set(k, v)
		}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("miruro: HTTP %d from %s", resp.StatusCode, u)
	}
	if strings.Contains(strings.ToLower(string(b)), "<title>just a moment") {
		return "", errors.New("miruro: blocked by cloudflare")
	}
	return string(b), nil
}

type show struct {
	id, mal string
	anilist int
	title   string
}

var (
	itemRe    = regexp.MustCompile(`^\{id:"([^"]+)".*external_ids:\{(.*)\},title:\{(.*)\},format:`)
	malRe     = regexp.MustCompile(`mal:\["([^"]+)"\]`)
	anilistRe = regexp.MustCompile(`anilist:\["([^"]+)"\]`)
	englishRe = regexp.MustCompile(`english:"([^"]+)"`)
	romajiRe  = regexp.MustCompile(`romaji:"([^"]*)"`)
)

// search returns shows in ani-cli's order, so a saved match index means the same show.
func search(ctx context.Context, q string) ([]show, error) {
	page, err := get(ctx, miruroBase+"/search?q="+url.QueryEscape(q), nil)
	if err != nil {
		return nil, err
	}
	var list string
	for _, line := range strings.Split(page, "\n") {
		if i := strings.LastIndex(line, "items:["); i >= 0 {
			list = line[i+len("items:["):]
			if j := strings.Index(list, "],entityItems:"); j >= 0 {
				list = list[:j]
			}
		}
	}
	var out []show
	for _, it := range strings.Split(strings.ReplaceAll(list, `},{id:"`, "}\n{id:\""), "\n") {
		m := itemRe.FindStringSubmatch(it)
		if m == nil {
			continue
		}
		al := anilistRe.FindStringSubmatch(m[2])
		if al == nil {
			continue // ani-cli drops these too
		}
		s := show{id: m[1]}
		s.anilist, _ = strconv.Atoi(al[1])
		if mal := malRe.FindStringSubmatch(m[2]); mal != nil {
			s.mal = mal[1]
		}
		if t := englishRe.FindStringSubmatch(m[3]); t != nil {
			s.title = t[1]
		} else if t := romajiRe.FindStringSubmatch(m[3]); t != nil {
			s.title = t[1]
		}
		out = append(out, s)
	}
	return out, nil
}

// link is one playable stream, as ani-cli's "quality name url|referer|origin|hls|audio|sub".
type link struct {
	quality              string // a height like "1080", or "default"
	url, referer, origin string
	hls                  bool
	audio, sub           string
}

func (l link) height() int { n, _ := strconv.Atoi(l.quality); return n }

var (
	splitObjRe = regexp.MustCompile(`\}\s*,\s*\{`)
	englishSub = regexp.MustCompile(`language:"en(-[^"]+|g)?"|language:"[Ee]nglish"|label:"[Ee]nglish`)
	defaultRe  = regexp.MustCompile(`[,{]default:true[,}]`)
	fileRe     = regexp.MustCompile(`.*file:"([^"]*)"`)
	subVarRe   = regexp.MustCompile(`subtitles:([a-z])[,}]`)
	refererRe  = regexp.MustCompile(`.*Referer:"([^"]*)"`)
	originRe   = regexp.MustCompile(`.*Origin:"([^"]*)"`)
	hostRe     = regexp.MustCompile(`^(https?://[^/]+)`)
	streamsRe  = regexp.MustCompile(`streams:\[[^\]]*\]`)
	urlRe      = regexp.MustCompile(`.*url:"([^"]+)"`)
	formatRe   = regexp.MustCompile(`.*format:"([^"]+)"`)
	qualityRe  = regexp.MustCompile(`.*quality:"([^"]+)"`)
)

// englishFile picks the default English subtitle among entries, else the first.
func englishFile(entries []string) string {
	pick := ""
	for _, e := range entries {
		if !englishSub.MatchString(e) {
			continue
		}
		if pick == "" || defaultRe.MatchString(e) {
			pick = e
		}
	}
	if m := fileRe.FindStringSubmatch(pick); m != nil {
		return m[1]
	}
	return ""
}

// links lists an episode's streams, best quality first.
func links(ctx context.Context, s show, ep int, dub bool) ([]link, error) {
	page, err := get(ctx, fmt.Sprintf("%s/watch/%s/x?ep=%d", miruroBase, s.id, ep), nil)
	if err != nil {
		return nil, err
	}
	var hoisted, tracks string
	for _, line := range strings.Split(page, "\n") {
		if i := strings.Index(line, "tracks:["); i >= 0 {
			hoisted = line[:i]
			tracks = line[strings.LastIndex(line, "tracks:[")+len("tracks:["):]
			if j := strings.Index(tracks, "],config:"); j >= 0 {
				tracks = tracks[:j]
			}
			break
		}
	}
	kinds := []string{"ssub", "sub"}
	if dub {
		kinds = []string{"dub"}
	}
	for _, kind := range kinds {
		var chunk string
		for _, c := range strings.Split(tracks, `{track:"`) {
			if strings.HasPrefix(c, kind+`"`) {
				chunk = c
				break
			}
		}
		if out := trackLinks(ctx, chunk, hoisted); len(out) > 0 {
			slices.SortStableFunc(out, func(a, b link) int { return cmp.Compare(b.height(), a.height()) })
			return out, nil
		}
	}
	return nil, errors.New("miruro: no sources for this episode")
}

func trackLinks(ctx context.Context, chunk, hoisted string) []link {
	type job struct {
		base link
		url  string
		hls  bool
	}
	var jobs []job
	for i, prov := range strings.Split(chunk, `{provider:"`) {
		if i == 0 {
			continue
		}
		sub := englishFile(splitObjRe.Split(prov, -1))
		if sub == "" {
			if v := subVarRe.FindStringSubmatch(prov); v != nil {
				sub = englishFile(regexp.MustCompile(regexp.QuoteMeta(v[1])+`\[[0-9]*\]=\{language:"en[^;]*`).FindAllString(hoisted, -1))
			}
		}
		for j, srv := range strings.Split(prov, `{server:"`) {
			if j == 0 || strings.HasPrefix(srv, `"`) {
				continue
			}
			base := link{sub: sub}
			if m := refererRe.FindStringSubmatch(srv); m != nil {
				base.referer = m[1]
			}
			if m := originRe.FindStringSubmatch(srv); m != nil {
				base.origin = m[1]
			} else if m := hostRe.FindStringSubmatch(base.referer); m != nil {
				base.origin = m[1]
			}
			st := strings.TrimSuffix(strings.TrimPrefix(streamsRe.FindString(srv), "streams:["), "]")
			for _, s := range strings.Split(strings.ReplaceAll(st, `},{url:"`, "}\n{url:\""), "\n") {
				u := urlRe.FindStringSubmatch(s)
				if !strings.HasPrefix(s, `{url:"`) || u == nil {
					continue
				}
				f := formatRe.FindStringSubmatch(s)
				b := base
				if q := qualityRe.FindStringSubmatch(s); q != nil {
					b.quality = q[1]
				}
				jobs = append(jobs, job{b, u[1], f != nil && strings.Contains(f[1], "hls")})
			}
		}
	}
	// ani-cli fetches each playlist one after another; in parallel, keeping its order.
	// A dead server would hold everything up to the 10s timeout, so once one has
	// answered the rest get `straggle` to catch up.
	res := make([][]link, len(jobs))
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		once  sync.Once
		first = make(chan struct{})
	)
	for i, j := range jobs {
		if !j.hls {
			j.base.url = j.url
			if j.base.quality == "" {
				j.base.quality = "default"
			}
			res[i] = []link{j.base}
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			pl, err := get(ctx, j.url, map[string]string{"Origin": j.base.origin, "Referer": j.base.referer})
			if err != nil {
				return
			}
			v := variants(pl, j.url, j.base)
			mu.Lock()
			res[i] = v
			mu.Unlock()
			if len(v) > 0 {
				once.Do(func() { close(first) })
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-first:
		select {
		case <-done:
		case <-time.After(straggle):
		}
	}
	mu.Lock()
	defer mu.Unlock()
	return slices.Concat(res...)
}

var (
	heightRe = regexp.MustCompile(`RESOLUTION=[0-9]+x([0-9]+)`)
	uriRe    = regexp.MustCompile(`URI="([^"]*)"`)
)

// variants turns an HLS master playlist into one link per quality.
func variants(pl, plURL string, base link) []link {
	if !strings.Contains(pl, "#EXTM3U") {
		return nil
	}
	base.hls = true
	lines := strings.Split(strings.ReplaceAll(pl, "\r", ""), "\n")
	abs := func(u string) string {
		switch {
		case strings.HasPrefix(u, "//"):
			return "https:" + u
		case strings.HasPrefix(u, "/"):
			return hostRe.FindString(plURL) + u
		case strings.HasPrefix(u, "http://"), strings.HasPrefix(u, "https://"):
			return u
		}
		dir, _, _ := strings.Cut(plURL, "?")
		return dir[:strings.LastIndex(dir, "/")+1] + u
	}
	audio := ""
	for _, l := range lines {
		if strings.HasPrefix(l, "#EXT-X-MEDIA:") && strings.Contains(l, "TYPE=AUDIO") {
			if m := uriRe.FindStringSubmatch(l); m != nil && (audio == "" || strings.Contains(l, "DEFAULT=YES")) {
				audio = abs(m[1])
				if strings.Contains(l, "DEFAULT=YES") {
					break
				}
			}
		}
	}
	base.audio = audio
	var out []link
	for i, l := range lines {
		if !strings.HasPrefix(l, "#EXT-X-STREAM-INF:") || i+1 >= len(lines) {
			continue
		}
		next := lines[i+1]
		if next == "" || next[0] == '#' || next[0] == ' ' || next[0] == '\t' {
			continue
		}
		v := base
		v.quality, v.url = "default", abs(next)
		if m := heightRe.FindStringSubmatch(l); m != nil {
			v.quality = m[1]
		}
		out = append(out, v)
	}
	slices.SortStableFunc(out, func(a, b link) int { return cmp.Compare(b.height(), a.height()) })
	if len(out) == 0 {
		base.quality, base.url = "default", plURL
		out = []link{base}
	}
	return out
}

// pick chooses like ani-cli: "best" is the first; otherwise the first of that
// height, else the best. A pick without subtitles takes a same-height one with.
func pick(ls []link, quality string) link {
	l := ls[0]
	if q := strings.TrimSuffix(quality, "p"); quality != "best" {
		if i := slices.IndexFunc(ls, func(l link) bool { return l.quality == q }); i >= 0 {
			l = ls[i]
		}
	}
	if l.sub == "" {
		if i := slices.IndexFunc(ls, func(o link) bool { return o.quality == l.quality && o.sub != "" }); i >= 0 {
			l = ls[i]
		}
	}
	return l
}

// mpvArgs are the flags ani-cli gives mpv for l, before its own extra flags.
func (l link) mpvArgs() []string {
	a := []string{"--force-window=immediate", "--referrer=" + l.referer} // the window shows while the stream connects
	if l.origin != "" {
		a = append(a, "--http-header-fields=Origin: "+l.origin)
	}
	if l.hls && l.sub == "" {
		a = append(a, "--demuxer-lavf-format=hls")
	}
	if l.audio != "" {
		a = append(a, "--audio-file="+l.audio)
	}
	if l.sub != "" {
		a = append(a, "--sub-file="+l.sub)
	}
	return a
}

// vlcArgs are VLC's flags for l, then the stream, all fetched through p.
func (l link) vlcArgs(p *proxy, title string, start float64) []string {
	tok := p.add(l)
	a := vlcArgs(title, start, p.url(tok, "video", l.url))
	var slaves []string
	if l.sub != "" {
		// VLC tells a slave's type by the extension, and subtitles here pose
		// as .jpeg; it still reads the content to find the actual format
		slaves = append(slaves, p.url(tok, "subs.srt", l.sub))
	}
	if l.audio != "" {
		slaves = append(slaves, p.url(tok, "audio.m4a", l.audio))
	}
	if len(slaves) > 0 {
		a = append(a, ":input-slave="+strings.Join(slaves, "#")) // an option for this item, so after its URL
	}
	return a
}

// vlcArgs plays target in VLC and exits when it ends. VLC can't report where
// it stopped, so closing it counts as watched.
func vlcArgs(title string, start float64, target string) []string {
	a := []string{"--play-and-exit", "--meta-title=" + title}
	if start > 0 {
		a = append(a, "--start-time="+strconv.Itoa(max(0, int(start)-5)))
	}
	return append(a, target)
}

// resolve finds the stream for o: the show is the search result with o's
// AniList id, else the saved match index.
func resolve(ctx context.Context, o PlayOpts) (link, show, error) {
	shows, err := search(ctx, o.Query)
	if err != nil {
		return link{}, show{}, err
	}
	i := slices.IndexFunc(shows, func(s show) bool { return o.AniList != 0 && s.anilist == o.AniList })
	if i < 0 {
		i = o.Index - 1
	}
	if i < 0 || i >= len(shows) {
		return link{}, show{}, errors.New("miruro: the saved show isn't in the results")
	}
	ls, err := links(ctx, shows[i], o.Ep, o.Dub)
	if err != nil {
		return link{}, show{}, err
	}
	return pick(ls, o.Quality), shows[i], nil
}

// Episode is one episode as the streaming site lists it.
type Episode struct {
	Number       int
	Title, Image string
}

// the site writes episodes as {number:5,title:"…",image:"…"} or a.number=5;a.title="…";a.image="…"
var episodeRe = regexp.MustCompile(`[,{;.]number[:=](\d+)[,;](?:\w+\.)?title[:=]"((?:[^"\\]|\\.)*)"(?:[,;](?:\w+\.)?image[:=]"([^"]*)")?`)

func parseEpisodes(page string) []Episode {
	var out []Episode
	seen := map[int]bool{}
	for _, m := range episodeRe.FindAllStringSubmatch(page, -1) {
		n, _ := strconv.Atoi(m[1])
		if seen[n] || m[2] == "" {
			continue
		}
		seen[n] = true
		t, err := strconv.Unquote(`"` + m[2] + `"`)
		if err != nil {
			t = m[2]
		}
		// TMDB's originals are megabytes; the preview is 32 cells wide
		img := strings.Replace(m[3], "image.tmdb.org/t/p/original/", "image.tmdb.org/t/p/w300/", 1)
		out = append(out, Episode{Number: n, Title: t, Image: img})
	}
	return out
}

// Episodes lists the episode titles of the show with this AniList id, found by searching query.
func (d *Driver) Episodes(ctx context.Context, query string, anilistID int) ([]Episode, error) {
	shows, err := search(ctx, query)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(shows, func(s show) bool { return s.anilist == anilistID })
	if i < 0 {
		return nil, errors.New("miruro: show not found")
	}
	page, err := get(ctx, fmt.Sprintf("%s/watch/%s/x?ep=1", miruroBase, shows[i].id), nil)
	if err != nil {
		return nil, err
	}
	return parseEpisodes(page), nil
}
