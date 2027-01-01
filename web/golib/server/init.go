package server

import (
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
