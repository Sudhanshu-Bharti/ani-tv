package anicli

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
)

// proxy lets VLC play streams whose servers want a Referer and Origin on every
// request: VLC can't send Origin at all, and its HLS reader drops the Referer
// on segments. VLC fetches from 127.0.0.1; the proxy adds the headers and
// points the links in each playlist back at itself.
type proxy struct {
	base string // http://127.0.0.1:port
	mu   sync.Mutex
	hdr  map[string]link // a random token per play -> the link whose headers to send
}

var (
	proxyOnce sync.Once
	theProxy  *proxy
	proxyErr  error
)

// startProxy starts the proxy on first use; it lives as long as ani-tv.
func startProxy() (*proxy, error) {
	proxyOnce.Do(func() {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			proxyErr = err
			return
		}
		theProxy = &proxy{base: "http://" + ln.Addr().String(), hdr: map[string]link{}}
		go http.Serve(ln, theProxy)
	})
	return theProxy, proxyErr
}

// add registers l's headers under a new unguessable token, so other programs
// on this computer can't use the proxy to fetch whatever they like.
func (p *proxy) add(l link) string {
	b := make([]byte, 16)
	rand.Read(b)
	tok := hex.EncodeToString(b)
	p.mu.Lock()
	p.hdr[tok] = l
	p.mu.Unlock()
	return tok
}

// url is u fetched through the proxy. name ends the path: VLC goes by its extension.
func (p *proxy) url(tok, name, u string) string {
	return p.base + "/" + tok + "/" + name + "?u=" + url.QueryEscape(u)
}

var uriAttrRe = regexp.MustCompile(`URI="([^"]*)"`)

func (p *proxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	tok, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	p.mu.Lock()
	l, ok := p.hdr[tok]
	p.mu.Unlock()
	target, err := url.Parse(r.URL.Query().Get("u"))
	if !ok || err != nil || (target.Scheme != "http" && target.Scheme != "https") {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, target.String(), nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	req.Header.Set("User-Agent", miruroAgent)
	req.Header.Set("Referer", l.referer)
	if l.origin != "" {
		req.Header.Set("Origin", l.origin)
	}
	if rg := r.Header.Get("Range"); rg != "" {
		req.Header.Set("Range", rg) // seeking in a plain video file
	}
	resp, err := http.DefaultClient.Do(req) // no overall timeout: a whole episode can stream through here
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	body := bufio.NewReader(resp.Body)
	// segments often pretend to be .jpg or .txt, so playlists are told apart by their first line
	if head, _ := body.Peek(7); string(head) == "#EXTM3U" {
		b, err := io.ReadAll(io.LimitReader(body, 8<<20))
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
		w.WriteHeader(resp.StatusCode)
		io.WriteString(w, p.rewrite(tok, resp.Request.URL, string(b)))
		return
	}
	for _, k := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(k); v != "" {
			w.Header().Set(k, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, body)
}

// rewrite points every link in an HLS playlist (fetched from base) back at the proxy.
func (p *proxy) rewrite(tok string, base *url.URL, pl string) string {
	abs := func(u string) string {
		ref, err := url.Parse(strings.TrimSpace(u))
		if err != nil {
			return u
		}
		return p.url(tok, "s", base.ResolveReference(ref).String())
	}
	lines := strings.Split(pl, "\n")
	for i, line := range lines {
		switch t := strings.TrimSpace(line); {
		case t == "":
		case strings.HasPrefix(t, "#"):
			lines[i] = uriAttrRe.ReplaceAllStringFunc(line, func(m string) string {
				return `URI="` + abs(uriAttrRe.FindStringSubmatch(m)[1]) + `"`
			})
		default:
			lines[i] = abs(t)
		}
	}
	return strings.Join(lines, "\n")
}
