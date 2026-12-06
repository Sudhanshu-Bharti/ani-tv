package ui

import (
	"context"
	"strings"
	"testing"
)

func latestIs(tag string) func(context.Context) (string, error) {
	return func(context.Context) (string, error) { return tag, nil }
}

func TestUpdateNotice(t *testing.T) {
	d, _ := testDeps(t)
	d.Version, d.LatestRelease, d.UpgradeCmd = "0.4.0", latestIs("v0.5.0"), "scoop update; scoop update ani-tv"
	m := start(t, d)
	mustContain(t, m, "v0.5.0")
	m = send(m, key("U"))
	mustContain(t, m, "Close ani-tv", "scoop update; scoop update ani-tv")
	m = send(m, key("c"))
	if !strings.Contains(m.(*Model).toast, "Copied") {
		t.Fatalf("toast = %q", m.(*Model).toast)
	}
}

func TestUpdateNoticeManualDownload(t *testing.T) {
	d, _ := testDeps(t)
	d.Version, d.LatestRelease = "0.4.0", latestIs("v0.5.0") // no UpgradeCmd: manual install
	m := send(start(t, d), key("U"))
	mustContain(t, m, "github.com/Sudhanshu-Bharti/ani-tv/releases")
}

func TestNoUpdateNoticeWhenCurrent(t *testing.T) {
	d, _ := testDeps(t)
	d.Version, d.LatestRelease = "0.5.0", latestIs("v0.5.0")
	m := start(t, d)
	if strings.Contains(view(m), "⬆") {
		t.Fatal("notice shown while up to date")
	}
	if send(m, key("U")).(*Model).modal != nil {
		t.Fatal("U opened a dialog with nothing to update")
	}
}
