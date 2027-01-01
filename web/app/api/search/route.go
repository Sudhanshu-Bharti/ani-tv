package route

import (
	"encoding/json"
	"net/http"
	"strconv"

	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	genre := r.URL.Query().Get("genre")
	season := r.URL.Query().Get("season")
	year, _ := strconv.Atoi(r.URL.Query().Get("year"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	ms, err := server.AniList().Browse(r.Context(), q, genre, season, year, page)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(ms)
}
