package route

import (
	"net/http"
	"strings"

	"ani-tv-web/golib/scraper"
	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	// URL: /api/proxy/stream resolves an episode; /api/proxy/{token}/{rest...} plays it
	// PathValue("path") gives "token/rest..."
	full := r.PathValue("path")
	if full == "stream" {
		resolveStream(w, r)
		return
	}
	token, rest, ok := strings.Cut(full, "/")
	if !ok || token == "" {
		http.Error(w, "invalid proxy path", 400)
		return
	}
	scraper.ProxyHandler(server.ProxyStore(), w, r, token, rest)
}
