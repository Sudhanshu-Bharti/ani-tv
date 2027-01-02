package route

import (
	"net/http"
	"time"

	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	all, err := server.AniList().Schedule(r.Context(), time.Now())
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	server.JSON(w, all)
}
