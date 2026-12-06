// Package updates checks GitHub for a newer ani-tv release and says how to get it.
package updates

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// LatestURL is GitHub's "latest release" endpoint for ani-tv.
const LatestURL = "https://api.github.com/repos/Sudhanshu-Bharti/ani-tv/releases/latest"

// Latest returns the newest release tag (e.g. "v0.5.0"), asking GitHub at most
// once a day; the answer is cached in cacheFile.
func Latest(ctx context.Context, url, cacheFile string) (string, error) {
	if st, err := os.Stat(cacheFile); err == nil && time.Since(st.ModTime()) < 24*time.Hour {
		if b, err := os.ReadFile(cacheFile); err == nil && len(b) > 0 {
			return strings.TrimSpace(string(b)), nil
		}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("updates: HTTP %d", resp.StatusCode)
	}
	var r struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&r); err != nil || r.TagName == "" {
		return "", fmt.Errorf("updates: no tag in reply")
	}
	os.MkdirAll(filepath.Dir(cacheFile), 0o755)
	os.WriteFile(cacheFile, []byte(r.TagName), 0o644) // cache failure only costs another request
	return r.TagName, nil
}

// Newer reports whether latest is a higher version than current.
// Development builds ("dev") never report updates.
func Newer(current, latest string) bool {
	c, ok1 := parse(current)
	l, ok2 := parse(latest)
	if !ok1 || !ok2 {
		return false
	}
	for i := range 3 {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func parse(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// Command is the shell command that upgrades the copy running from exe, or ""
// for a manual download (then the Releases page is the way).
func Command(exe string) string {
	p := strings.ToLower(strings.ReplaceAll(exe, `\`, "/")) // filepath.ToSlash keeps backslashes on Linux/macOS
	switch {
	case strings.Contains(p, "/scoop/"):
		return "scoop update; scoop update ani-tv" // refresh buckets first, or Scoop says "latest"
	case strings.Contains(p, "/cellar/"), strings.Contains(p, "homebrew"), strings.Contains(p, "linuxbrew"):
		return "brew update && brew upgrade ani-tv"
	}
	return ""
}
