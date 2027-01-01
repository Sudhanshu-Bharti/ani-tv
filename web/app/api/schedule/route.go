package route

import (
	"encoding/json"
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
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(all)
}
