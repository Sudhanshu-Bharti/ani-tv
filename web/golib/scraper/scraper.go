package scraper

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
	busyWaits   = []time.Duration{2 * time.Second, 5 * time.Second, 10 * time.Second}
)

type Show struct {
	ID        string `json:"id"`
	MAL       string `json:"mal"`
	AniListID int    `json:"anilistId"`
	Title     string `json:"title"`
}

type Stream struct {
	// The server it plays from.
	Host    string `json:"host"`
	Quality string `json:"quality"`
	// Every height on offer, tallest first.
	Qualities []string `json:"qualities"`
	URL       string   `json:"url"`
	Referer   string   `json:"referer"`
	Origin    string   `json:"origin"`
	Audio     string   `json:"audio"`
	Sub       string   `json:"sub"`
	// The sizes the player may move between by itself, tallest first; empty for a single size.
	Rungs []Rung `json:"rungs"`
	// One whole MP4 file rather than a playlist.
	File bool `json:"file"`
}

// Rung is one size of a stream.
type Rung struct {
	URL string `json:"u"`
	// What a master playlist says about it: BANDWIDTH, RESOLUTION and so on.
	Info string `json:"i"`
}

type Episode struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Image  string `json:"image"`
}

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
	// Every visitor's requests come from the same few addresses, so a busy moment gets refused, but not for long.
	for _, wait := range busyWaits {
		if err != nil || resp.StatusCode != http.StatusTooManyRequests {
			break
		}
		resp.Body.Close()
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(wait):
		}
		resp, err = httpClient.Do(req)
	}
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

var (
	itemRe    = regexp.MustCompile(`^\{id:"([^"]+)".*external_ids:\{(.*)\},title:\{(.*)\},format:`)
	malRe     = regexp.MustCompile(`mal:\["([^"]+)"\]`)
	anilistRe = regexp.MustCompile(`anilist:\["([^"]+)"\]`)
	englishRe = regexp.MustCompile(`english:"([^"]+)"`)
	romajiRe  = regexp.MustCompile(`romaji:"([^"]*)"`)
)

func Search(ctx context.Context, q string) ([]Show, error) {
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
	var out []Show
	for _, it := range strings.Split(strings.ReplaceAll(list, `},{id:"`, "}\n{id:\""), "\n") {
		m := itemRe.FindStringSubmatch(it)
		if m == nil {
			continue
		}
		al := anilistRe.FindStringSubmatch(m[2])
		if al == nil {
			continue
		}
		s := Show{ID: m[1]}
		s.AniListID, _ = strconv.Atoi(al[1])
		if mal := malRe.FindStringSubmatch(m[2]); mal != nil {
			s.MAL = mal[1]
		}
		if t := englishRe.FindStringSubmatch(m[3]); t != nil {
			s.Title = t[1]
		} else if t := romajiRe.FindStringSubmatch(m[3]); t != nil {
			s.Title = t[1]
		}
		out = append(out, s)
	}
	return out, nil
}

type link struct {
	provider             string // the network it comes from; one network has several servers
	quality              string
	url, referer, origin string
	audio, sub           string
	from, info           string // the master playlist that lists it, and what that says about it
	file                 bool   // a whole MP4 file, which comes without a playlist
}

func (l link) height() int { n, _ := strconv.Atoi(l.quality); return n }
func (l link) host() string {
	return strings.TrimPrefix(strings.TrimPrefix(hostRe.FindString(l.url), "https://"), "http://")
}

var (
	splitObjRe = regexp.MustCompile(`\}\s*,\s*\{`)
	englishSub = regexp.MustCompile(`language:"en(-[^"]+|g)?"|language:"[Ee]nglish"|label:"[Ee]nglish`)
	signsRe    = regexp.MustCompile(`label:"[^"]*(?i:signs|songs)`)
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

// englishFile picks a track with the dialogue over one that only translates signs, then the default one.
func englishFile(entries []string) string {
	pick, best := "", -1
	for _, e := range entries {
		if !englishSub.MatchString(e) {
			continue
		}
		score := 0
		if !signsRe.MatchString(e) {
			score += 2
		}
		if defaultRe.MatchString(e) {
			score++
		}
		if score > best {
			pick, best = e, score
		}
	}
	if m := fileRe.FindStringSubmatch(pick); m != nil {
		return m[1]
	}
	return ""
}

func getLinks(ctx context.Context, s Show, ep int, dub bool) ([]link, error) {
	page, err := get(ctx, fmt.Sprintf("%s/watch/%s/x?ep=%d", miruroBase, s.ID, ep), nil)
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
	var files []link // the first track's, for when no track has a playlist
	for _, kind := range kinds {
		var chunk string
		for _, c := range strings.Split(tracks, `{track:"`) {
			if strings.HasPrefix(c, kind+`"`) {
				chunk = c
				break
			}
		}
		out := trackLinks(ctx, chunk, hoisted)
		slices.SortStableFunc(out, func(a, b link) int { return cmp.Compare(b.height(), a.height()) })
		if slices.ContainsFunc(out, func(l link) bool { return !l.file }) {
			return out, nil
		}
		if len(files) == 0 {
			files = out
		}
	}
	if len(files) > 0 {
		return files, nil
	}
	return nil, errors.New("miruro: no sources for this episode")
}

func trackLinks(ctx context.Context, chunk, hoisted string) []link {
	type job struct {
		base link
		url  string
	}
	var jobs []job
	var files []link
	for i, prov := range strings.Split(chunk, `{provider:"`) {
		if i == 0 {
			continue
		}
		provider, _, _ := strings.Cut(prov, `"`)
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
			base := link{provider: provider, sub: sub}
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
				if f == nil {
					continue // a web page with a player in it, not a video
				}
				b := base
				if q := qualityRe.FindStringSubmatch(s); q != nil {
					b.quality = q[1]
				}
				if strings.Contains(f[1], "hls") {
					jobs = append(jobs, job{b, u[1]})
				} else if strings.Contains(f[1], "mp4") {
					b.url, b.file, b.quality = u[1], true, cmp.Or(b.quality, "default")
					files = append(files, b)
				}
			}
		}
	}
	res := make([][]link, len(jobs))
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		once  sync.Once
		first = make(chan struct{})
	)
	for i, j := range jobs {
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
	return append(slices.Concat(res...), files...)
}

var (
	heightRe = regexp.MustCompile(`RESOLUTION=[0-9]+x([0-9]+)`)
	uriRe    = regexp.MustCompile(`URI="([^"]*)"`)
	infoRe   = regexp.MustCompile(`[:,]((?:BANDWIDTH|RESOLUTION|CODECS|FRAME-RATE)=(?:"[^"]*"|[^",]+))`)
)

func variants(pl, plURL string, base link) []link {
	if !strings.Contains(pl, "#EXTM3U") {
		return nil
	}
	base.from = plURL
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
		var info []string
		for _, m := range infoRe.FindAllStringSubmatch(l, -1) {
			info = append(info, m[1])
		}
		v.info = strings.Join(info, ",")
		out = append(out, v)
	}
	slices.SortStableFunc(out, func(a, b link) int { return cmp.Compare(b.height(), a.height()) })
	if len(out) == 0 {
		base.quality, base.url = "default", plURL
		out = []link{base}
	}
	return out
}

func pick(ls []link, quality string) link {
	l := ls[0]
	// The closest size, not the best: someone who asked for 360p may not have the bandwidth for 1080p.
	if want, err := strconv.Atoi(strings.TrimSuffix(quality, "p")); err == nil {
		off := func(l link) int { return max(l.height()-want, want-l.height()) }
		for _, o := range ls {
			if o.height() > 0 && (l.height() == 0 || off(o) < off(l)) {
				l = o
			}
		}
	}
	if l.sub == "" {
		if i := slices.IndexFunc(ls, func(o link) bool { return o.quality == l.quality && o.sub != "" }); i >= 0 {
			l = ls[i]
		}
	}
	return l
}

// avoid drops servers that have failed and puts the networks they aren't on first.
func avoid(ls []link, failed []string) []link {
	var bad []string
	ls = slices.DeleteFunc(ls, func(l link) bool {
		if !slices.Contains(failed, l.host()) {
			return false
		}
		bad = append(bad, l.provider)
		return true
	})
	slices.SortStableFunc(ls, func(a, b link) int {
		return cmp.Compare(slices.Index(bad, a.provider), -1) - cmp.Compare(slices.Index(bad, b.provider), -1)
	})
	return ls
}

// rungs lists the sizes l's own playlist offers, one of each. Only those share its audio, subtitles and timing.
func rungs(ls []link, l link) []Rung {
	var out []Rung
	var heights []int
	for _, o := range ls {
		if o.from != l.from || o.height() == 0 || slices.Contains(heights, o.height()) {
			continue
		}
		if !strings.Contains(o.info, "BANDWIDTH=") {
			return nil // nothing to choose by
		}
		heights = append(heights, o.height())
		out = append(out, Rung{o.url, o.info})
	}
	if len(out) < 2 {
		return nil
	}
	return out
}

// Shows already matched, by AniList number: a lookup for each play would slow its start.
var matched sync.Map

// findShow searches by each name in turn: the site doesn't know every show by its first one.
func findShow(ctx context.Context, names []string, anilistID int) (Show, error) {
	if s, ok := matched.Load(anilistID); ok {
		return s.(Show), nil
	}
	var failed error
	for _, name := range names[:min(len(names), 3)] {
		shows, err := Search(ctx, name)
		if err != nil {
			failed = cmp.Or(failed, err)
			continue
		}
		if i := slices.IndexFunc(shows, func(s Show) bool { return anilistID != 0 && s.AniListID == anilistID }); i >= 0 {
			matched.Store(anilistID, shows[i])
			return shows[i], nil
		}
	}
	return Show{}, cmp.Or(failed, errors.New("miruro: show not found in search results"))
}

// Resolve finds a stream for an episode, on a server that isn't one of failed.
// names are the show's titles, likeliest first. quality is a height, or "auto" to let the player choose.
func Resolve(ctx context.Context, anilistID, ep int, names []string, quality string, dub bool, failed []string) (Stream, error) {
	show, err := findShow(ctx, names, anilistID)
	if err != nil {
		return Stream{}, err
	}
	ls, err := getLinks(ctx, show, ep, dub)
	if err != nil {
		matched.Delete(anilistID) // in case the site has moved the show
		return Stream{}, err
	}
	if ls = avoid(ls, failed); len(ls) == 0 {
		return Stream{}, errors.New("miruro: every server for this episode failed")
	}
	// A file can't change size on the way and starts slower, so it's for when there is nothing else.
	if slices.ContainsFunc(ls, func(l link) bool { return !l.file }) {
		ls = slices.DeleteFunc(ls, func(l link) bool { return l.file })
	}
	l := pick(ls, quality)
	var heights []string
	for _, o := range ls {
		if o.height() > 0 && !slices.Contains(heights, o.quality) {
			heights = append(heights, o.quality)
		}
	}
	var sizes []Rung
	if quality == "auto" {
		sizes = rungs(ls, l)
	}
	return Stream{
		Host:    l.host(),
		Quality: l.quality, Qualities: heights,
		URL:     l.url,
		Referer: l.referer,
		Origin:  l.origin,
		Audio:   l.audio,
		Sub:     l.sub,
		Rungs:   sizes,
		File:    l.file,
	}, nil
}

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
		img := strings.Replace(m[3], "image.tmdb.org/t/p/original/", "image.tmdb.org/t/p/w300/", 1)
		out = append(out, Episode{Number: n, Title: t, Image: img})
	}
	return out
}

func Episodes(ctx context.Context, names []string, anilistID int) ([]Episode, error) {
	show, err := findShow(ctx, names, anilistID)
	if err != nil {
		return nil, err
	}
	page, err := get(ctx, fmt.Sprintf("%s/watch/%s/x?ep=1", miruroBase, show.ID), nil)
	if err != nil {
		matched.Delete(anilistID)
		return nil, err
	}
	return parseEpisodes(page), nil
}
