package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
	"ani-tv/internal/img"
	"ani-tv/internal/library"
	"ani-tv/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "ani-tv:", err)
		os.Exit(1)
	}
}

func run() error {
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
	d := ui.Deps{Lib: lib, AL: anilist.New(cache), Ani: drv, Missing: drv.CheckDeps(), Img: img.NewStore(filepath.Join(cache, "img"))}
	_, err = tea.NewProgram(ui.New(d)).Run()
	return err
}
