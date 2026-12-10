package ui

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/discord"
	"ani-tv/internal/library"
	"ani-tv/internal/match"
)

// findMsg carries ani-cli's search results for a show about to play.
type findMsg struct {
	p       playMsg
	query   string
	results []anicli.Result
	err     error
}

type pickedMsg struct {
	p  playMsg
	mt library.Match
}

func (m *Model) coverOf(id int) string {
	if s := m.d.Lib.Shows[id]; s != nil {
		return s.Cover
	}
	return ""
}

// showOnDiscord puts the episode on the user's Discord profile until stop is called.
func (m *Model) showOnDiscord(p playMsg) (stop func()) {
	if discord.AppID == "" || !m.d.Lib.Settings.Discord {
		return func() {}
	}
	state := fmt.Sprintf("Episode %d", p.Ep)
	if p.Total > 0 {
		state += fmt.Sprintf(" of %d", p.Total)
	}
	return discordShow(discord.Activity{Title: p.Title, State: state, Image: m.coverOf(p.ID), Start: time.Now()})
}

var discordShow = discord.Show // a variable so tests don't need Discord

func (m *Model) startPlay(p playMsg) tea.Cmd {
	switch {
	case !p.Download:
		if path := m.downloadedFile(p); path != "" && p.Room == "" { // a party streams, so everyone's video matches
			return m.playFile(p, path)
		}
	case !m.d.CanDownload:
		m.modal = errModal("Downloads need yt-dlp or ffmpeg", downloadHint(runtime.GOOS))
		return nil
	case m.downloading[dlKey(p.ID, p.Ep)]:
		return m.notify(fmt.Sprintf("Already downloading ep %d", p.Ep))
	case m.downloadedFile(p) != "":
		return m.notify(fmt.Sprintf("Ep %d is already downloaded", p.Ep))
	}
	m.pending = &msgModal{m: m, spin: true, title: "Finding " + p.Title,
		text: fmt.Sprintf("Episode %d\n\n", p.Ep) + dimStyle.Render("Looking for a stream. This can take a few seconds.\nesc to cancel")}
	m.modal = m.pending
	if mt, ok := m.d.Lib.Matches[p.ID]; ok {
		return m.playWith(p, mt)
	}
	ani, dub := m.d.Ani, m.dubFor(p.ID)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
		defer cancel()
		var lastErr error
		for _, q := range p.Titles {
			if q == "" {
				continue
			}
			rs, err := ani.Search(ctx, q, dub)
			if len(rs) > 0 {
				return findMsg{p: p, query: q, results: rs}
			}
			lastErr = err
		}
		return findMsg{p: p, err: lastErr}
	}
}

func (m *Model) handlePlay(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case findMsg:
		if m.modal == nil || m.modal != m.pending {
			return nil // user cancelled or something else took over
		}
		if len(msg.results) == 0 {
			text := "No match found for " + msg.p.Title + ". The streaming source may have changed.\n\n" +
				"Updating ani-cli usually fixes this: open a terminal, run  ani-cli -U , then try again."
			if msg.err != nil {
				text += "\n\n" + msg.err.Error()
			}
			e := errModal("Can't play this yet", text)
			e.m, e.retry = m, &msg.p
			m.modal = e
			return nil
		}
		best, sure := match.Best(msg.p.Titles, msg.results)
		if i := slices.IndexFunc(msg.results, func(r anicli.Result) bool { return r.AniList == msg.p.ID }); i >= 0 {
			best, sure = msg.results[i], true // the source knows the AniList id: no guessing
		}
		mt := library.Match{Query: msg.query, Index: best.Index, Title: best.Title, Episodes: best.Episodes}
		if sure {
			return m.playWith(msg.p, mt)
		}
		m.modal = &pickerModal{p: msg.p, query: msg.query, results: msg.results}
	case downloadDoneMsg:
		delete(m.downloading, dlKey(msg.p.ID, msg.p.Ep))
		path, ok := anicli.FindVideo(msg.dir)
		if msg.err != nil || !ok {
			detail := "ani-cli finished without saving a video."
			if msg.err != nil {
				detail = msg.err.Error()
			}
			m.modal = errModal("Download failed", fmt.Sprintf("Episode %d of %s didn't download.\n\nDetails: %s", msg.p.Ep, msg.p.Title, detail))
			return nil
		}
		m.d.Lib.SetDownload(msg.p.ID, msg.p.Title, msg.p.Ep, path)
		m.save()
		return m.notify(fmt.Sprintf("Downloaded ep %d ⤓", msg.p.Ep))
	case updateDoneMsg:
		if msg.err != nil {
			m.modal = errModal("Couldn't update ani-cli", strings.TrimSpace(msg.out+"\n\n"+msg.err.Error()))
			return nil
		}
		p := msg.p
		return tea.Batch(m.notify("ani-cli updated ✓"), func() tea.Msg { return p })
	case pickedMsg:
		return tea.Batch(m.playWith(msg.p, msg.mt), m.notify("Matched: "+msg.mt.Title))
	case playDoneMsg:
		if msg.Err != nil {
			e := errModal("Playback failed", "The episode didn't play. Updating ani-cli often fixes this; if it's the wrong show, press r on the show's page.\n\nDetails: "+msg.Err.Error())
			e.m, e.retry = m, &msg.p
			m.modal = e
			return nil
		}
		total := msg.p.Total
		if total == 0 {
			total = m.d.Lib.Matches[msg.p.ID].Episodes
		}
		m.modal = nil
		if pos, dur, ok := m.d.Ani.Position(); ok && unfinished(pos, dur) {
			m.d.Lib.SavePosition(msg.p.ID, msg.p.Title, total, msg.p.Ep, pos, dur, time.Now())
			m.save()
			return m.notify(fmt.Sprintf("Saved ep %d at %s · resume anytime", msg.p.Ep, clock(pos)))
		}
		// no report (mpv without Lua) keeps the old rule: closing counts as watched
		m.d.Lib.MarkWatched(msg.p.ID, msg.p.Title, total, msg.p.Ep, time.Now())
		m.save()
		watched := tea.Batch(m.notify(fmt.Sprintf("Watched ep %d ✓", msg.p.Ep)), m.syncAniList(msg.p.ID))
		if total > 0 && msg.p.Ep < total {
			next := msg.p
			next.Ep++
			m.modal = &upNextModal{p: next, secs: upNextSecs}
			return tea.Batch(watched, upNextTick())
		}
		return watched
	}
	return nil
}

// playWith saves the match and runs ani-cli until mpv closes.
func (m *Model) playWith(p playMsg, mt library.Match) tea.Cmd {
	m.d.Lib.Matches[p.ID] = mt
	m.save()
	if p.Download {
		return m.startDownload(p, mt)
	}
	modal := &msgModal{m: m, locked: true, cover: m.coverOf(p.ID),
		title: "▶ Playing " + p.Title,
		text: fmt.Sprintf("Episode %d\n\n", p.Ep) +
			dimStyle.Render("The video opens in its own window ("+m.playerName()+").\nClose "+m.playerName()+" to come back — the episode is then marked as watched.")}
	m.modal = modal
	var copyInvite tea.Cmd
	if p.Room != "" {
		modal.text = partyText(p)
		copyInvite = tea.SetClipboard("ani-tv join " + p.Room)
	}
	start, _ := m.d.Lib.ResumeAt(p.ID, p.Ep)
	set := m.d.Lib.Settings
	opts := anicli.PlayOpts{Query: mt.Query, Index: mt.Index, Ep: p.Ep, Dub: m.dubFor(p.ID), Quality: set.Quality, Start: start,
		Skip: set.SkipIntro && m.d.CanSkip, Room: p.Room, Name: m.partyName(), Title: p.Title, AniList: p.ID}
	ani := m.d.Ani
	stop := m.showOnDiscord(p)
	return tea.Batch(copyInvite, func() tea.Msg {
		cmd := ani.PlayCmd(opts) // looks the stream up over the network
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		stop()
		if err != nil {
			if l := lastLine(stderr.String()); l != "" {
				err = fmt.Errorf("%s (%w)", l, err)
			}
		}
		return playDoneMsg{ID: p.ID, Ep: p.Ep, Err: err, p: p}
	})
}

var ansiRe = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// lastLine returns ani-cli's last non-empty stderr line without colour codes.
func lastLine(s string) string {
	s = ansiRe.ReplaceAllString(s, "")
	lines := strings.FieldsFunc(s, func(r rune) bool { return r == '\n' || r == '\r' })
	for i := len(lines) - 1; i >= 0; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			return l
		}
	}
	return ""
}

// unfinished: stopped before 90% and with more than 90 s (credits) to go.
func unfinished(pos, dur float64) bool {
	return dur > 0 && pos < dur*0.9 && dur-pos > 90
}

// clock formats seconds as m:ss or h:mm:ss.
func clock(sec float64) string {
	s := int(sec)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// leftLabel is "13:20 left" for a saved position, or "" when there is none.
func leftLabel(pos, dur float64) string {
	if dur <= 0 {
		return ""
	}
	return clock(dur-pos) + " left"
}

type updateDoneMsg struct {
	p   playMsg
	out string
	err error
}

// updateAniCli runs ani-cli -U (its video source changes often), then replays p.
func (m *Model) updateAniCli(p playMsg) tea.Cmd {
	ani := m.d.Ani
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		out, err := ani.Update(ctx)
		return updateDoneMsg{p, out, err}
	}
}

type downloadDoneMsg struct {
	p   playMsg
	dir string
	err error
}

func dlKey(id, ep int) string { return fmt.Sprintf("%d#%d", id, ep) }

// downloadedFile is the saved video for p, if it's still on disk.
func (m *Model) downloadedFile(p playMsg) string {
	path := m.d.Lib.DownloadPath(p.ID, p.Ep)
	if path == "" {
		return ""
	}
	if _, err := os.Stat(path); err != nil {
		return "" // moved or deleted: stream instead
	}
	return path
}

// episodeDir is Videos/ani-tv/<Show>/Episode N.
func (m *Model) episodeDir(p playMsg) string {
	name := strings.Map(func(r rune) rune {
		if strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, p.Title)
	return filepath.Join(m.d.DownloadDir, strings.TrimSpace(name), fmt.Sprintf("Episode %d", p.Ep))
}

// startDownload saves an episode in the background; the UI stays usable.
func (m *Model) startDownload(p playMsg, mt library.Match) tea.Cmd {
	m.modal = nil
	m.downloading[dlKey(p.ID, p.Ep)] = true
	dir := m.episodeDir(p)
	cmd := m.d.Ani.DownloadCmd(anicli.PlayOpts{Query: mt.Query, Index: mt.Index, Ep: p.Ep, Dub: m.dubFor(p.ID),
		Quality: m.d.Lib.Settings.Quality}, dir)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	run := func() tea.Msg {
		err := cmd.Run()
		if err != nil {
			if l := lastLine(out.String()); l != "" {
				err = fmt.Errorf("%s (%w)", l, err)
			}
		}
		return downloadDoneMsg{p, dir, err}
	}
	return tea.Batch(m.notify(fmt.Sprintf("Downloading ep %d in the background…", p.Ep)), run)
}

// playerName is the video player plays open in (watch parties always use mpv).
func (m *Model) playerName() string {
	if m.d.CanVLC && m.d.Lib.Settings.Player == "vlc" {
		return "VLC"
	}
	return "mpv"
}

// playFile plays a downloaded episode directly in mpv (offline).
func (m *Model) playFile(p playMsg, path string) tea.Cmd {
	m.modal = &msgModal{m: m, locked: true, cover: m.coverOf(p.ID), title: "▶ Playing " + p.Title,
		text: fmt.Sprintf("Episode %d · downloaded\n\n", p.Ep) + dimStyle.Render("Close "+m.playerName()+" to come back.")}
	start, _ := m.d.Lib.ResumeAt(p.ID, p.Ep)
	cmd := m.d.Ani.PlayFileCmd(path, start, fmt.Sprintf("%s Episode %d", p.Title, p.Ep))
	stop := m.showOnDiscord(p)
	return func() tea.Msg {
		err := cmd.Run()
		stop()
		return playDoneMsg{ID: p.ID, Ep: p.Ep, Err: err, p: p}
	}
}
