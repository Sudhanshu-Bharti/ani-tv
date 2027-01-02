package route

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ani-tv-web/golib/scraper"
)

type streamResponse struct {
	Token     string   `json:"token"`
	URL       string   `json:"url"`
	Subs      string   `json:"subs,omitempty"`
	File      bool     `json:"file,omitempty"`
	Host      string   `json:"host"`
	Quality   string   `json:"quality"`
	Qualities []string `json:"qualities"`
}

// Lives beside the proxy route because next dev runs each route in its own process,
// and without a build each process seals links with its own key.
func resolveStream(w http.ResponseWriter, r *http.Request) {
	names := r.URL.Query()["q"]
	idStr := r.URL.Query().Get("id")
	epStr := r.URL.Query().Get("ep")
	if len(names) == 0 || names[0] == "" || idStr == "" || epStr == "" {
		http.Error(w, "q, id, and ep required", 400)
		return
	}
	id, _ := strconv.Atoi(idStr)
	ep, _ := strconv.Atoi(epStr)
	quality := r.URL.Query().Get("quality")
	if quality == "" {
		quality = "auto"
	}
	dub := r.URL.Query().Get("dub") == "true"

	stream, err := scraper.Resolve(r.Context(), id, ep, names, quality, dub, r.URL.Query()["failed"])
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}

	token := scraper.Token(stream)

	resp := streamResponse{
		Token:     token,
		URL:       scraper.PlayURL(stream, token),
		File:      stream.File,
		Host:      stream.Host,
		Quality:   stream.Quality,
		Qualities: stream.Qualities,
	}
	if stream.Sub != "" {
		resp.Subs = "/api/proxy/" + token + "/subs"
	}

	w.Header().Set("Content-Type", "application/json")
	// Shared by everyone who plays this episode, because the video site refuses us when asked too often.
	// As long as KEEP in streams.ts: the links don't last. A server that dies is left by asking with failed=, which is another address.
	w.Header().Set("Cache-Control", "public, s-maxage=600")
	json.NewEncoder(w).Encode(resp)
}
