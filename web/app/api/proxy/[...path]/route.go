package route

import (
	"net/http"
	"strings"

	"ani-tv-web/golib/scraper"
	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	// URL: /api/proxy/{token}/{rest...}
	// PathValue("path") gives "token/rest..."
	full := r.PathValue("path")
	token, rest, ok := strings.Cut(full, "/")
	if !ok || token == "" {
		http.Error(w, "invalid proxy path", 400)
		return
	}
	scraper.ProxyHandler(server.ProxyStore(), w, r, token, rest)
}
