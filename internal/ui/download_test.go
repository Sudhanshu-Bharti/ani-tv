package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"ani-tv/internal/library"
)

func downloadDeps(t *testing.T) (Deps, *fakePlayer) {
	t.Helper()
	d, fp := testDeps(t)
	d.CanDownload, d.DownloadDir = true, t.TempDir()
	d.Lib.Matches[frierenID] = library.Match{Query: "frieren", Index: 1}
	return d, fp
}

func TestDownloadEpisode(t *testing.T) {
	d, fp := downloadDeps(t)
	m := send(openShow(t, d), key("D"))
	if len(fp.downloads) != 1 || !strings.HasSuffix(filepath.ToSlash(fp.downloads[0]), "/Episode 1") {
		t.Fatalf("downloads = %v", fp.downloads)
	}
	if len(fp.played) != 0 {
		t.Fatal("download started playback")
	}
	path := d.Lib.DownloadPath(frierenID, 1)
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("download not recorded: %q", path)
	}
	mustContain(t, m, "Downloaded ep 1", "⤓")
}

func TestDownloadedEpisodePlaysOffline(t *testing.T) {
	d, fp := downloadDeps(t)
	file := filepath.Join(t.TempDir(), "Frieren Episode 1.mp4")
	os.WriteFile(file, []byte("video"), 0o644)
	d.Lib.SetDownload(frierenID, "Frieren", 1, file)
	delete(d.Lib.Matches, frierenID) // no match needed, no ani-cli, no network
	send(start(t, d), frierenPlay)
	if len(fp.filePlays) != 1 || fp.filePlays[0] != file || len(fp.played) != 0 || len(fp.searches) != 0 {
		t.Fatalf("filePlays=%v played=%v searches=%v", fp.filePlays, fp.played, fp.searches)
	}
	if d.Lib.NextEp(frierenID) != 2 {
		t.Fatal("offline play not recorded as watched")
	}
}

func TestDownloadNeedsTools(t *testing.T) {
	d, fp := downloadDeps(t)
	d.CanDownload = false
	m := send(openShow(t, d), key("D"))
	mustContain(t, m, "yt-dlp")
	if len(fp.downloads) != 0 {
		t.Fatal("tried to download without yt-dlp/ffmpeg")
	}
}

func TestDownloadFails(t *testing.T) {
	d, fp := downloadDeps(t)
	fp.downloadFail = true
	m := send(openShow(t, d), key("D"))
	mustContain(t, m, "Download failed")
	if d.Lib.DownloadPath(frierenID, 1) != "" {
		t.Fatal("failed download recorded")
	}
}
