package anicli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"
)

// Tests never reach the real site; ones that need it start fakeMiruro.
func init() { miruroBase = "http://127.0.0.1:1" }

const searchPage = `<html>
<script>x={items:[{id:"nope",external_ids:{mal:["1"]},title:{romaji:"No AniList"},format:"TV"},{id:"wHWR",external_ids:{mal:["52991"],anilist:["154587"],tmdb_tv:["209867"]},title:{romaji:"Sousou no Frieren",english:"Frieren: Beyond Journey’s End",native:"葬送"},format:"TV",status:"x"},{id:"s2",external_ids:{anilist:["182255"]},title:{romaji:"Sousou no Frieren 2nd Season"},format:"TV"}],entityItems:[]}</script>`

// watchPage: sub track with two servers (an HLS master playlist and a direct mp4),
// a provider whose English subtitle is hoisted into a variable, and a dub track.
func watchPage(base string) string {
	return `<script>var a=[];a[0]={language:"en",file:"` + base + `/hoisted.vtt"};x={tracks:[{track:"sub",providers:[{provider:"sun",subtitles:a,servers:[{server:"icarus",headers:{Origin:"https://ultracloud.cc",Referer:"https://ultracloud.cc/"},embed:null,streams:[{url:"` + base + `/hls/master.m3u8",format:"hls",quality:null}]},{server:"vault",headers:{Referer:"https://vault.example/play"},streams:[{url:"` + base + `/ep1.mp4",format:"mp4",quality:"720"}]},{server:"dead",headers:{},streams:[{url:"` + base + `/hang.m3u8",format:"hls"}]}]}]},{track:"dub",providers:[{provider:"moon",servers:[{server:"d1",headers:{Referer:"https://d.example/"},streams:[{url:"` + base + `/dub.mp4",format:"mp4",quality:"480"}]}]}]}],config:{}}</script>`
}

const master = "#EXTM3U\r\n#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID=\"a\",URI=\"audio/en.m3u8\",DEFAULT=YES\r\n" +
	"#EXT-X-STREAM-INF:BANDWIDTH=1,RESOLUTION=1280x720\r\n720/index.m3u8\r\n" +
	"#EXT-X-STREAM-INF:BANDWIDTH=2,RESOLUTION=1920x1080\r\n/abs/1080.m3u8\r\n"

func fakeMiruro(t *testing.T) (base string, hdrs *[]http.Header) {
	t.Helper()
	var got []http.Header
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/search":
			w.Write([]byte(searchPage))
		case strings.HasPrefix(r.URL.Path, "/watch/wHWR/"):
			w.Write([]byte(watchPage(s.URL)))
		case r.URL.Path == "/hang.m3u8": // a server that never answers in time
			select {
			case <-r.Context().Done():
			case <-time.After(3 * time.Second):
			}
		case r.URL.Path == "/hls/master.m3u8":
			got = append(got, r.Header.Clone())
			w.Write([]byte(master))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(s.Close)
	old := miruroBase
	miruroBase = s.URL
	t.Cleanup(func() { miruroBase = old })
	return s.URL, &got
}

func TestMiruroSearch(t *testing.T) {
	fakeMiruro(t)
	shows, err := search(context.Background(), "frieren")
	if err != nil {
		t.Fatal(err)
	}
	if len(shows) != 2 || shows[0].id != "wHWR" || shows[0].anilist != 154587 || shows[0].mal != "52991" ||
		shows[0].title != "Frieren: Beyond Journey’s End" || shows[1].title != "Sousou no Frieren 2nd Season" {
		t.Fatalf("got %+v", shows)
	}
}

func TestMiruroResolve(t *testing.T) {
	base, hdrs := fakeMiruro(t)
	l, s, err := resolve(context.Background(), PlayOpts{Query: "frieren", Index: 2, AniList: 154587, Ep: 1, Quality: "best"})
	if err != nil {
		t.Fatal(err)
	}
	if s.id != "wHWR" { // the AniList id wins over the saved index
		t.Fatalf("show %+v", s)
	}
	want := link{quality: "1080", url: base + "/abs/1080.m3u8", referer: "https://ultracloud.cc/", origin: "https://ultracloud.cc",
		hls: true, audio: base + "/hls/audio/en.m3u8", sub: base + "/hoisted.vtt"}
	if l != want {
		t.Fatalf("got  %+v\nwant %+v", l, want)
	}
	if h := (*hdrs)[0]; h.Get("Referer") != "https://ultracloud.cc/" || h.Get("Origin") != "https://ultracloud.cc" {
		t.Fatalf("playlist fetched without the server's headers: %v", h)
	}
	args := l.mpvArgs()
	if !slices.Contains(args, "--http-header-fields=Origin: https://ultracloud.cc") || !slices.Contains(args, "--sub-file="+base+"/hoisted.vtt") ||
		slices.Contains(args, "--demuxer-lavf-format=hls") { // ani-cli only forces hls without subtitles
		t.Fatalf("mpv args %v", args)
	}

	l, _, _ = resolve(context.Background(), PlayOpts{Query: "frieren", Index: 1, Ep: 1, Quality: "720p"})
	if l.url != base+"/hls/720/index.m3u8" {
		t.Fatalf("720p picked %+v", l)
	}
	l, _, _ = resolve(context.Background(), PlayOpts{Query: "frieren", Index: 1, Ep: 1, Quality: "best", Dub: true})
	if l.url != base+"/dub.mp4" || l.origin != "https://d.example" {
		t.Fatalf("dub picked %+v", l)
	}
}

func TestMiruroFailureFallsBack(t *testing.T) {
	if _, _, err := resolve(context.Background(), PlayOpts{Query: "x", Index: 1, Ep: 1}); err == nil {
		t.Fatal("unreachable site resolved")
	}
	fakeMiruro(t)
	if _, _, err := resolve(context.Background(), PlayOpts{Query: "frieren", Index: 9, Ep: 1}); err == nil {
		t.Fatal("index past the results resolved")
	}
}

func TestMiruroDoesNotWaitForDeadServers(t *testing.T) {
	base, _ := fakeMiruro(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // lets the hanging handler go
	old := straggle
	straggle = 100 * time.Millisecond
	defer func() { straggle = old }()
	start := time.Now()
	l, _, err := resolve(ctx, PlayOpts{Query: "frieren", Index: 1, Ep: 1, Quality: "best"})
	if err != nil || l.url != base+"/abs/1080.m3u8" {
		t.Fatalf("got %+v %v", l, err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("waited %v for a dead server", d)
	}
}

func TestParseEpisodes(t *testing.T) {
	page := `(function(a,b){a.id="1";a.number=1;a.title="It\u2019s Obvious! I \"Run\"";a.image="https://i/1.jpg";a.airDate="x";b.id="2";b.number=2;b.title="Two";` +
		`x={episodes:[{id:"3",number:3,title:"Phantoms of the Dead",image:"https://i/3.jpg",airDate:"2023"},{id:"1",number:1,title:"dupe"}],next_airing:{episode_number:11}}`
	got := parseEpisodes(page)
	want := []Episode{{1, `It’s Obvious! I "Run"`, "https://i/1.jpg"}, {2, "Two", ""}, {3, "Phantoms of the Dead", "https://i/3.jpg"}}
	if !slices.Equal(got, want) {
		t.Fatalf("got  %+v\nwant %+v", got, want)
	}
}
