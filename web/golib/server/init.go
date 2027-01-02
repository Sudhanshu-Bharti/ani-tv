package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"ani-tv-web/golib/anilist"
)

var (
	al     *anilist.Client
	alOnce sync.Once
)

func AniList() *anilist.Client {
	alOnce.Do(func() {
		al = anilist.New(CacheDir())
	})
	return al
}

func CacheDir() string {
	return filepath.Join(os.TempDir(), "ani-tv-web", "cache")
}

// JSON answers with v, which is the same for every visitor, so Vercel's network may
// answer with it for an hour, and for three more while it gets a new one.
func JSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, s-maxage=3600, stale-while-revalidate=10800")
	json.NewEncoder(w).Encode(v)
}
