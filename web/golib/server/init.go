package server

import (
	"os"
	"path/filepath"
	"sync"

	"ani-tv-web/golib/anilist"
	"ani-tv-web/golib/scraper"
)

var (
	al     *anilist.Client
	alOnce sync.Once
	ps     *scraper.Store
	psOnce sync.Once
)

func AniList() *anilist.Client {
	alOnce.Do(func() {
		al = anilist.New(CacheDir())
	})
	return al
}

func ProxyStore() *scraper.Store {
	psOnce.Do(func() {
		ps = scraper.NewStore()
	})
	return ps
}

func CacheDir() string {
	return filepath.Join(os.TempDir(), "ani-tv-web", "cache")
}
