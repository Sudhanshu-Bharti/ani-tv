package scraper

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestSearch(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the internet")
	}
	shows, err := Search(context.Background(), "frieren")
	if err != nil {
		t.Fatal(err)
	}
	if len(shows) == 0 {
		t.Fatal("expected results")
	}
	found := false
	for _, s := range shows {
		if s.AniListID == 154587 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected Frieren (154587) in results")
	}
}

func TestEpisodes(t *testing.T) {
	if testing.Short() {
		t.Skip("needs the internet")
	}
	eps, err := Episodes(context.Background(), []string{"frieren"}, 154587)
	if err != nil {
		t.Fatal(err)
	}
	if len(eps) == 0 {
		t.Fatal("expected episodes")
	}
	if eps[0].Number == 0 {
		t.Fatal("expected non-zero episode number")
	}
}

func TestToken(t *testing.T) {
	want := Stream{URL: "https://a.top/v.m3u8", Referer: "https://p.top/", Origin: "https://p.top", Audio: "https://a.top/a.m3u8", Sub: "https://s.top/en.vtt", Rungs: []Rung{{"https://a.top/v.m3u8", "BANDWIDTH=1"}}, File: true}
	token := Token(want)
	g, ok := open(token)
	if !ok || !reflect.DeepEqual(g, grant{want.URL, want.Referer, want.Origin, want.Audio, want.Sub, want.Rungs, want.File, g.Expires}) {
		t.Fatalf("token lost something: %v %+v", ok, g)
	}

	changed := []byte(token)
	changed[len(changed)/2] ^= 1
	forged := base64.RawURLEncoding.EncodeToString([]byte(`{"u":"http://169.254.169.254/","e":99999999999}`))
	old := grant{URL: want.URL, Expires: time.Now().Add(-time.Second).Unix()}.seal()
	for name, bad := range map[string]string{"empty": "", "changed": string(changed), "forged": forged, "expired": old} {
		w := httptest.NewRecorder()
		ProxyHandler(w, httptest.NewRequest(http.MethodGet, "/", nil), bad, "seg")
		if w.Code != http.StatusGone {
			t.Errorf("%s token: got %d, want 410", name, w.Code)
		}
	}
}

func TestProxyHandler_separateAudio(t *testing.T) {
	mux := http.NewServeMux()
	upstream := httptest.NewServer(mux)
	defer upstream.Close()
	cdn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("segment")) }))
	defer cdn.Close()
	mux.HandleFunc("/audio.m3u8", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("#EXTM3U\n#EXTINF:4,\n" + cdn.URL + "/a1.ts\n"))
	})

	token := Token(Stream{URL: upstream.URL + "/video.m3u8", Audio: upstream.URL + "/audio.m3u8"})
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		ProxyHandler(w, httptest.NewRequest(http.MethodGet, "/", nil), token, path)
		return w
	}

	master := get("master.m3u8").Body.String()
	if !strings.Contains(master, `AUDIO="audio"`) || !strings.Contains(master, "/api/proxy/"+token+"/audio") {
		t.Fatalf("master playlist does not carry the audio track:\n%s", master)
	}
	lines := strings.Split(strings.TrimSpace(get("audio").Body.String()), "\n")
	token = strings.Split(lines[len(lines)-1], "/")[3]
	if w := get("seg"); w.Code != 200 || w.Body.String() != "segment" {
		t.Fatalf("segment on a host the playlist named: got %d %q", w.Code, w.Body.String())
	}
}

func TestProxyHandler_slowServer(t *testing.T) {
	stop := make(chan struct{})
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush() // headers arrive, the video doesn't
		<-stop
	}))
	defer upstream.Close()
	defer close(stop)
	defer func(d time.Duration) { httpClient.Timeout = d }(httpClient.Timeout)
	httpClient.Timeout = 50 * time.Millisecond

	w := httptest.NewRecorder()
	ProxyHandler(w, httptest.NewRequest(http.MethodGet, "/", nil), Token(Stream{URL: upstream.URL + "/1.ts"}), "seg")
	if w.Code != http.StatusGatewayTimeout {
		t.Fatalf("got %d, want 504", w.Code)
	}
}

func TestPick(t *testing.T) {
	ls := []link{{quality: "default"}, {quality: "1080"}, {quality: "720", url: "bare"}, {quality: "720", url: "subbed", sub: "s"}, {quality: "480"}}
	for asked, want := range map[string]string{"auto": "default", "1080": "1080", "360": "480", "540": "480", "800p": "720"} {
		if got := pick(ls, asked); got.quality != want {
			t.Errorf("asked for %s: got %s, want %s", asked, got.quality, want)
		}
	}
	if got := pick(ls, "720"); got.url != "subbed" {
		t.Errorf("got the 720p stream without subtitles")
	}
	if got := pick(ls[:1], "360"); got.quality != "default" {
		t.Errorf("got %q when only an unnamed size exists", got.quality)
	}
}

func TestAvoid(t *testing.T) {
	ls := func() []link {
		return []link{
			{provider: "sun", quality: "1080", url: "https://a.top/x"}, {provider: "sun", quality: "1080", url: "https://b.top/x"},
			{provider: "bee", quality: "1080", url: "https://c.top/x"}, {provider: "hop", quality: "720", url: "https://d.com/x"},
		}
	}
	for _, c := range []struct {
		failed []string
		want   string
	}{
		{nil, "a.top"},
		{[]string{"a.top"}, "c.top"}, // another network, rather than the same one's next server
		{[]string{"a.top", "c.top"}, "b.top"},
		{[]string{"a.top", "b.top", "c.top"}, "d.com"},
	} {
		if got := pick(avoid(ls(), c.failed), "1080").host(); got != c.want {
			t.Errorf("after %v failed: got %s, want %s", c.failed, got, c.want)
		}
	}
	if left := avoid(ls(), []string{"a.top", "b.top", "c.top", "d.com"}); len(left) != 0 {
		t.Errorf("got %v with nothing left", left)
	}
}

func TestToVTT(t *testing.T) {
	got := toVTT("\ufeff1\n00:00:05,172 --> 00:00:07,374\nWell, 1,000 years ago\n")
	want := "WEBVTT\n\n1\n00:00:05.172 --> 00:00:07.374\nWell, 1,000 years ago\n"
	if got != want {
		t.Fatalf("got %q", got)
	}
	if vtt := "WEBVTT\n\n00:05.000 --> 00:06.000\nHi\n"; toVTT(vtt) != vtt {
		t.Fatal("WebVTT must pass through unchanged")
	}
}

func TestToVTT_repeats(t *testing.T) {
	got := toVTT("WEBVTT\n\nSTYLE\n::cue { color: red }\n\n" +
		"1\n00:00:23.290 --> 00:00:23.330 line:10%\nBenri\n\n" +
		"2\n00:00:23.330 --> 00:00:24.080\nHurray!\n\n" +
		"3\n00:00:23.330 --> 00:00:23.370 line:10%\nBenri\n\n" +
		"4\n00:00:30.000 --> 00:00:31.000\nBenri\n")
	want := "WEBVTT\n\nSTYLE\n::cue { color: red }\n\n" +
		"1\n00:00:23.290 --> 00:00:23.370 line:10%\nBenri\n\n" +
		"2\n00:00:23.330 --> 00:00:24.080\nHurray!\n\n" +
		"4\n00:00:30.000 --> 00:00:31.000\nBenri\n"
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestToVTT_ass(t *testing.T) {
	got := toVTT(`[Script Info]
[V4+ Styles]
Format: Name, Fontname, Italic, Alignment
Style: Default,Arial,0,2
Style: Thought,Arial,-1,2
Style: Sign,Arial,0,8
[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:09.00,0:00:10.00,Thought,,0,0,0,,Later
Dialogue: 0,0:00:01.50,0:00:03.00,Default,,0,0,0,,{\blur2}Well, yes{\i1}\N\N<now> & then
Dialogue: 0,0:00:04.00,0:00:04.04,Sign,,0,0,0,,{\pos(1,2)}Inn
Dialogue: 1,0:00:04.04,0:00:04.08,Sign,,0,0,0,,{\pos(1,3)}Inn
Dialogue: 0,0:00:05.00,0:00:06.00,Default,,0,0,0,,{\an8}Up here
Dialogue: 0,0:00:07.00,0:00:08.00,Sign,,0,0,0,,{\p1}m 0 0 l 9 9
`)
	want := `WEBVTT

00:00:01.500 --> 00:00:03.000
Well, yes
&lt;now&gt; &amp; then

00:00:04.000 --> 00:00:04.080 line:5%
Inn

00:00:05.000 --> 00:00:06.000 line:5%
Up here

00:00:09.000 --> 00:00:10.000
<i>Later</i>
`
	if got != want {
		t.Fatalf("got %s", got)
	}
}

func TestEnglishFile(t *testing.T) {
	got := englishFile([]string{
		`{language:"en",label:"English (Episode Name & Signs)",file:"signs",default:true}`,
		`{language:"es",label:"Spanish",file:"es",default:false}`,
		`{language:"en",label:"English (Full Subtitles)",file:"full",default:false}`,
	})
	if got != "full" {
		t.Fatalf("got %q", got)
	}
}

// site stands in for the video site. It knows its one show by English title only.
func site(t *testing.T) (searches *int) {
	searches = new(int)
	mux := http.NewServeMux()
	srv := httptest.NewServer(mux)
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		*searches++
		items := ""
		if r.URL.Query().Get("q") == "English" {
			items = `{id:"abc",external_ids:{mal:["1"],anilist:["42"]},title:{english:"English"},format:"TV"}`
		}
		w.Write([]byte("items:[" + items + "],entityItems:"))
	})
	mux.HandleFunc("/watch/abc/x", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`tracks:[{track:"ssub",providers:[{provider:"file",servers:[{server:"a",streams:[{url:"` + srv.URL + `/whole.mp4",format:"mp4",quality:"2160"}]}]},` +
			`{provider:"sun",servers:[{server:"b",streams:[{url:"` + srv.URL + `/master.m3u8",format:"hls",quality:"1080"}]}]}]}],config:`))
	})
	mux.HandleFunc("/whole.mp4", func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "", time.Time{}, strings.NewReader("0123456789"))
	})
	mux.HandleFunc("/master.m3u8", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("#EXTM3U\n" +
			"#EXT-X-STREAM-INF:AVERAGE-BANDWIDTH=7,BANDWIDTH=800000,RESOLUTION=640x360,CODECS=\"avc1.4d401e,mp4a.40.2\"\nlow.m3u8\n" +
			"#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080\nhigh.m3u8\n"))
	})
	old := miruroBase
	miruroBase = srv.URL
	matched.Clear()
	t.Cleanup(func() { miruroBase = old; matched.Clear(); srv.Close() })
	return searches
}

func TestResolve_otherName(t *testing.T) {
	searches := site(t)
	for range 2 {
		if _, err := Resolve(context.Background(), 42, 1, []string{"Romaji", "English"}, "auto", false, nil); err != nil {
			t.Fatal(err)
		}
	}
	if *searches != 2 {
		t.Errorf("searched %d times, want 2: once for each name, and none for the second play", *searches)
	}
	if _, err := Resolve(context.Background(), 43, 1, []string{"Romaji", "English"}, "auto", false, nil); err == nil {
		t.Error("played a show with another AniList number")
	}
}

func TestResolve_sizes(t *testing.T) {
	site(t)
	s, err := Resolve(context.Background(), 42, 1, []string{"English"}, "auto", false, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasSuffix(s.URL, ".mp4") || !reflect.DeepEqual(s.Qualities, []string{"1080", "360"}) {
		t.Fatalf("a file came before a playlist: %+v", s)
	}
	w := httptest.NewRecorder()
	ProxyHandler(w, httptest.NewRequest(http.MethodGet, "/", nil), Token(s), "master.m3u8")
	lines := strings.Split(strings.TrimSpace(w.Body.String()), "\n")
	if len(lines) != 5 || lines[1] != "#EXT-X-STREAM-INF:BANDWIDTH=5000000,RESOLUTION=1920x1080" ||
		lines[3] != `#EXT-X-STREAM-INF:BANDWIDTH=800000,RESOLUTION=640x360,CODECS="avc1.4d401e,mp4a.40.2"` {
		t.Fatalf("got\n%s", w.Body)
	}
	if g, ok := open(strings.Split(lines[4], "/")[3]); !ok || !strings.HasSuffix(g.URL, "/low.m3u8") {
		t.Errorf("second size plays %q", g.URL)
	}

	s, err = Resolve(context.Background(), 42, 1, []string{"English"}, "360", false, nil)
	if err != nil || s.Quality != "360" || s.Rungs != nil {
		t.Errorf("asked for 360p only: got %+v, %v", s, err)
	}
}

func TestResolve_file(t *testing.T) {
	site(t)
	master := httpClient.Transport
	httpClient.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		if strings.HasSuffix(r.URL.Path, "/master.m3u8") {
			return nil, errors.New("down")
		}
		return http.DefaultTransport.RoundTrip(r)
	})
	defer func() { httpClient.Transport = master }()

	s, err := Resolve(context.Background(), 42, 1, []string{"English"}, "auto", false, nil)
	if err != nil || !s.File || s.Quality != "2160" {
		t.Fatalf("with no playlist left: got %+v, %v", s, err)
	}
	token := Token(s)
	if u := PlayURL(s, token); u != "/api/proxy/"+token+"/file" {
		t.Errorf("plays from %s", u)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("Range", "bytes=4-6")
	w := httptest.NewRecorder()
	ProxyHandler(w, r, token, "file")
	if w.Code != http.StatusPartialContent || w.Body.String() != "456" || w.Header().Get("Content-Range") != "bytes 4-6/10" {
		t.Errorf("seeking: got %d %q %v", w.Code, w.Body, w.Header())
	}
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGet_busy(t *testing.T) {
	old := busyWaits
	busyWaits = []time.Duration{time.Millisecond, time.Millisecond}
	t.Cleanup(func() { busyWaits = old })
	asked, refuse := 0, 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if asked++; asked <= refuse {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte("page"))
	}))
	defer srv.Close()
	for _, c := range []struct {
		refuse, asked int
		page          string
	}{{0, 1, "page"}, {2, 3, "page"}, {9, 3, ""}} {
		asked, refuse = 0, c.refuse
		page, err := get(context.Background(), srv.URL, nil)
		if page != c.page || (err == nil) != (c.page != "") || asked != c.asked {
			t.Errorf("refused %d times: got %q, %v after asking %d times", c.refuse, page, err, asked)
		}
	}
	busyWaits = []time.Duration{time.Hour}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	asked, refuse = 0, 9
	if _, err := get(ctx, srv.URL, nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("kept waiting for a visitor who left: %v", err)
	}
}
