package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
	"ani-tv/internal/img"
	"ani-tv/internal/library"
	"ani-tv/internal/ui"
	"ani-tv/internal/updates"
)

// version is set at release time by GoReleaser (-X main.version=...).
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("ani-tv", version)
		return
	}
	join := ""
	if len(os.Args) > 2 && os.Args[1] == "join" {
		join = os.Args[2]
	}
	if err := run(join); err != nil {
		fmt.Fprintln(os.Stderr, "ani-tv:", err)
		os.Exit(1)
	}
}

func run(join string) error {
	libPath, err := library.DefaultPath()
	if err != nil {
		return err
	}
	lib, err := library.Load(libPath)
	if err != nil {
		return err
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	cache = filepath.Join(cache, "ani-tv")
	drv, err := anicli.NewDriver(cache)
	if err != nil {
		return err
	}
	drv.UseVLC = func() bool { return lib.Settings.Player == "vlc" }
	missing := drv.CheckDeps()
	if drv.VLC != "" && !drv.Has(anicli.MpvName) {
		lib.Settings.Player = "vlc" // only VLC is installed
	}
	d := ui.Deps{Lib: lib, AL: anilist.New(cache), Ani: drv, Missing: missing, Img: img.NewStore(filepath.Join(cache, "img")),
		CanSkip:     drv.Has("ani-skip"),
		CanVLC:      drv.VLC != "",
		CanParty:    drv.Syncplay() != "",
		CanDownload: drv.Has("yt-dlp") || drv.Has("ffmpeg"),
		DownloadDir: downloadDir(),
		Version:     version,
		Join:        join,
		AccountPath: filepath.Join(filepath.Dir(libPath), "anilist.json"),
		LatestRelease: func(ctx context.Context) (string, error) {
			return updates.Latest(ctx, updates.LatestURL, filepath.Join(cache, "latest-release.txt"))
		},
	}
	if exe, err := os.Executable(); err == nil {
		d.UpgradeCmd = updates.Command(exe)
	}
	_, err = tea.NewProgram(ui.New(d)).Run()
	return err
}

// downloadDir is ~/Videos/ani-tv (~/Movies/ani-tv on macOS), where people look for videos.
func downloadDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "ani-tv-downloads"
	}
	videos := "Videos"
	if runtime.GOOS == "darwin" {
		videos = "Movies"
	}
	return filepath.Join(home, videos, "ani-tv")
}
