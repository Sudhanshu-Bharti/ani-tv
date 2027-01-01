package route

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ani-tv-web/golib/scraper"
	"ani-tv-web/golib/server"
)

type streamResponse struct {
	Token     string   `json:"token"`
	URL       string   `json:"url"`
	Subs      string   `json:"subs,omitempty"`
	Host      string   `json:"host"`
	Quality   string   `json:"quality"`
	Qualities []string `json:"qualities"`
}

// Lives beside the proxy route because next dev runs each route in its own process,
// and the proxy needs the tokens registered here.
func resolveStream(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	idStr := r.URL.Query().Get("id")
	epStr := r.URL.Query().Get("ep")
	if q == "" || idStr == "" || epStr == "" {
		http.Error(w, "q, id, and ep required", 400)
		return
	}
	id, _ := strconv.Atoi(idStr)
	ep, _ := strconv.Atoi(epStr)
	quality := r.URL.Query().Get("quality")
	if quality == "" {
		quality = "best"
	}
	dub := r.URL.Query().Get("dub") == "true"

	stream, err := scraper.Resolve(r.Context(), id, ep, q, quality, dub, r.URL.Query()["failed"])
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}

	store := server.ProxyStore()
	token := scraper.Register(store, stream)

	resp := streamResponse{
		Token:     token,
		URL:       "/api/proxy/" + token + "/master.m3u8",
		Host:      stream.Host,
		Quality:   stream.Quality,
		Qualities: stream.Qualities,
	}
	if stream.Sub != "" {
		resp.Subs = "/api/proxy/" + token + "/subs"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
