// Package library stores the user's local watch state in one JSON file.
package library

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"
)

type Show struct {
	ID        int
	Title     string
	Total     int // 0 = unknown
	Watched   []int
	LastEp    int
	UpdatedAt time.Time
	Dub       bool
	Cover     string `json:",omitempty"`
	Color     string `json:",omitempty"`
	// Where an unfinished episode was stopped (seconds), so it can resume.
	ResumeEp  int     `json:",omitempty"`
	ResumeAt  float64 `json:",omitempty"`
	ResumeDur float64 `json:",omitempty"`
	// Downloads maps episode number to the saved video file.
	Downloads map[int]string `json:",omitempty"`
}

// SetDownload remembers where an episode was saved.
func (l *Library) SetDownload(id int, title string, ep int, path string) {
	s := l.show(id, title)
	if s.Downloads == nil {
		s.Downloads = map[int]string{}
	}
	s.Downloads[ep] = path
}

// DownloadPath is the saved file for an episode, or "".
func (l *Library) DownloadPath(id, ep int) string {
	if s := l.Shows[id]; s != nil {
		return s.Downloads[ep]
	}
	return ""
}

type Match struct {
	Query    string
	Index    int
	Title    string
	Episodes int
}

type HistoryEntry struct {
	ShowID int
	Title  string
	Ep     int
	At     time.Time
}

type Settings struct {
	Dub          bool
	Quality      string
	HighContrast bool
	SkipIntro    bool   `json:",omitempty"`
	Discord      bool   `json:",omitempty"` // show what's playing on the Discord profile
	Welcomed     bool   // first-run welcome was shown
	Player       string `json:",omitempty"` // "vlc", or "" for mpv
}

type Library struct {
	Shows      map[int]*Show
	WatchLater []int
	Completed  []int
	History    []HistoryEntry
	Matches    map[int]Match
	Settings   Settings
	Unsynced   []int `json:",omitempty"` // shows whose progress AniList hasn't got yet
	path       string
}

func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ani-tv", "library.json"), nil
}

// Load reads path. Missing file gives an empty library; a corrupt file is
// kept as path+".bad" so user data is never silently lost.
func Load(path string) (*Library, error) {
	l := &Library{path: path}
	b, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, err
	default:
		if jerr := json.Unmarshal(b, l); jerr != nil {
			if err := os.WriteFile(path+".bad", b, 0o644); err != nil {
				return nil, err
			}
			l = &Library{path: path}
		}
	}
	if l.Shows == nil {
		l.Shows = map[int]*Show{}
	}
	if l.Matches == nil {
		l.Matches = map[int]Match{}
	}
	if l.Settings.Quality == "" {
		l.Settings.Quality = "best"
	}
	return l, nil
}

// Save writes atomically: temp file in the same dir, then rename.
func (l *Library) Save() error {
	dir := filepath.Dir(l.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(l, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "library-*.json")
	if err != nil {
		return err
	}
	_, werr := f.Write(b)
	cerr := f.Close()
	if err := errors.Join(werr, cerr); err != nil {
		os.Remove(f.Name())
		return err
	}
	if err := os.Rename(f.Name(), l.path); err != nil {
		os.Remove(f.Name())
		return err
	}
	return nil
}

// SetArt remembers cover URL and accent colour so lists render offline.
func (l *Library) SetArt(id int, cover, color string) {
	s := l.Ensure(id, "")
	if cover != "" {
		s.Cover = cover
	}
	if color != "" {
		s.Color = color
	}
}

// Ensure returns the show's entry, creating it (with the default sub/dub) if needed.
func (l *Library) Ensure(id int, title string) *Show { return l.show(id, title) }

func (l *Library) show(id int, title string) *Show {
	s := l.Shows[id]
	if s == nil {
		s = &Show{ID: id, Dub: l.Settings.Dub}
		l.Shows[id] = s
	}
	if title != "" {
		s.Title = title
	}
	return s
}

func (l *Library) MarkWatched(id int, title string, total, ep int, now time.Time) {
	s := l.show(id, title)
	if total > 0 {
		s.Total = total
	}
	if !slices.Contains(s.Watched, ep) {
		s.Watched = append(s.Watched, ep)
		slices.Sort(s.Watched)
	}
	s.LastEp = ep
	s.UpdatedAt = now
	if s.ResumeEp == ep {
		s.ResumeEp, s.ResumeAt, s.ResumeDur = 0, 0, 0
	}
	l.History = append(l.History, HistoryEntry{ShowID: id, Title: s.Title, Ep: ep, At: now})
	l.WatchLater = slices.DeleteFunc(l.WatchLater, func(x int) bool { return x == id })
	if s.Total > 0 && ep >= s.Total && !slices.Contains(l.Completed, id) {
		l.Completed = append(l.Completed, id)
	}
}

// SavePosition remembers where an unfinished episode was stopped.
func (l *Library) SavePosition(id int, title string, total, ep int, pos, dur float64, now time.Time) {
	s := l.show(id, title)
	if total > 0 {
		s.Total = total
	}
	s.ResumeEp, s.ResumeAt, s.ResumeDur = ep, pos, dur
	s.UpdatedAt = now
	l.WatchLater = slices.DeleteFunc(l.WatchLater, func(x int) bool { return x == id })
}

// ResumeAt returns the saved position for episode ep, or zeros.
func (l *Library) ResumeAt(id, ep int) (pos, dur float64) {
	if s := l.Shows[id]; s != nil && s.ResumeEp == ep {
		return s.ResumeAt, s.ResumeDur
	}
	return 0, 0
}

func (l *Library) ContinueWatching() []*Show {
	var out []*Show
	for id, s := range l.Shows {
		if (s.LastEp > 0 || s.ResumeEp > 0) && !slices.Contains(l.Completed, id) {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].UpdatedAt.Equal(out[j].UpdatedAt) {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		}
		return out[i].ID < out[j].ID // map order is random; ties must not reshuffle the UI
	})
	return out
}

func (l *Library) NextEp(id int) int {
	if s := l.Shows[id]; s != nil {
		if s.ResumeEp > 0 {
			return s.ResumeEp
		}
		if len(s.Watched) > 0 { // furthest episode, so rewatching an old one keeps your place
			return s.Watched[len(s.Watched)-1] + 1
		}
		return s.LastEp + 1
	}
	return 1
}

func (l *Library) InWatchLater(id int) bool { return slices.Contains(l.WatchLater, id) }

func (l *Library) ToggleWatchLater(id int, title string) {
	if l.InWatchLater(id) {
		l.WatchLater = slices.DeleteFunc(l.WatchLater, func(x int) bool { return x == id })
		return
	}
	l.show(id, title)
	l.WatchLater = append(l.WatchLater, id)
}

// Path is where Save writes.
func (l *Library) Path() string { return l.path }
