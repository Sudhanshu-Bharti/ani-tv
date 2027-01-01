package scraper

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSearch(t *testing.T) {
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
	eps, err := Episodes(context.Background(), "frieren", 154587)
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

func TestProxyStore(t *testing.T) {
	store := NewStore()
	stream := Stream{
		URL:     "https://example.com/video/master.m3u8",
		Referer: "https://player.example.com/",
		Origin:  "https://player.example.com",
		HLS:     true,
	}
	token := Register(store, stream)
	if token == "" {
		t.Fatal("expected token")
	}

	got, ok := store.Get(token)
	if !ok {
		t.Fatal("expected to find stream")
	}
	if got.URL != stream.URL {
		t.Fatalf("URL mismatch: %q vs %q", got.URL, stream.URL)
	}

	_, ok = store.Get("invalid")
	if ok {
		t.Fatal("expected invalid token to fail")
	}
}

func TestProxyHandler_expired(t *testing.T) {
	store := NewStore()
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/api/proxy/invalid/master.m3u8", nil)
	ProxyHandler(store, w, r, "invalid", "master.m3u8")
	if w.Code != http.StatusGone {
		t.Fatalf("expected 410, got %d", w.Code)
	}
}

func TestProxyHandler_domain_check(t *testing.T) {
	store := NewStore()
	stream := Stream{
		URL:     "https://allowed.example.com/video.m3u8",
		Referer: "https://player.example.com/",
		Origin:  "https://player.example.com",
		HLS:     true,
	}
	token := Register(store, stream)

	// Try to proxy a segment from a disallowed domain
	encoded := "aHR0cHM6Ly9ldmlsLmNvbS9zdGVhbC50cw==" // base64 of "https://evil.com/steal.ts"
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	ProxyHandler(store, w, r, token, "seg/"+encoded)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "domain not allowed") {
		t.Fatal("expected domain not allowed error")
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

	store := NewStore()
	token := Register(store, Stream{URL: upstream.URL + "/video.m3u8", Audio: upstream.URL + "/audio.m3u8", HLS: true})
	get := func(path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		ProxyHandler(store, w, httptest.NewRequest(http.MethodGet, "/", nil), token, path)
		return w
	}

	master := get("master.m3u8").Body.String()
	if !strings.Contains(master, `AUDIO="audio"`) || !strings.Contains(master, "/api/proxy/"+token+"/audio") {
		t.Fatalf("master playlist does not carry the audio track:\n%s", master)
	}
	lines := strings.Split(strings.TrimSpace(get("audio").Body.String()), "\n")
	seg := strings.TrimPrefix(lines[len(lines)-1], "/api/proxy/"+token+"/")
	if w := get(seg); w.Code != 200 || w.Body.String() != "segment" {
		t.Fatalf("segment on a host the playlist named: got %d %q", w.Code, w.Body.String())
	}
}

func TestPick(t *testing.T) {
	ls := []link{{quality: "default"}, {quality: "1080"}, {quality: "720", url: "bare"}, {quality: "720", url: "subbed", sub: "s"}, {quality: "480"}}
	for asked, want := range map[string]string{"best": "default", "1080": "1080", "360": "480", "540": "480", "800p": "720"} {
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
