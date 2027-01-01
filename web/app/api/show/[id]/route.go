package route

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ani-tv-web/golib/anilist"
	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", 400)
		return
	}
	m, err := server.AniList().Get(r.Context(), id)
	if errors.Is(err, anilist.ErrNotFound) {
		http.Error(w, "no such show", 404)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m)
}
