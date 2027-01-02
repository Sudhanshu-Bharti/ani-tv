package route

import (
	"net/http"
	"strconv"

	"ani-tv-web/golib/scraper"
	"ani-tv-web/golib/server"
)

func GET(w http.ResponseWriter, r *http.Request) {
	names := r.URL.Query()["q"]
	idStr := r.URL.Query().Get("id")
	if len(names) == 0 || names[0] == "" || idStr == "" {
		http.Error(w, "q and id required", 400)
		return
	}
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id must be integer", 400)
		return
	}
	eps, err := scraper.Episodes(r.Context(), names, id)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	server.JSON(w, eps)
}
