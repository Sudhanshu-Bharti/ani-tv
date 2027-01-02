package route

import (
	"net/http"

	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	ms, err := server.AniList().Trending(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	server.JSON(w, ms)
}
