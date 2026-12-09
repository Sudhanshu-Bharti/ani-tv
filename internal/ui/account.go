package ui

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anilist"
)

// canLink reports whether AniList linking is offered: it needs ani-tv's client id and a place for the token.
func (m *Model) canLink() bool { return anilist.ClientID != "" && m.d.AccountPath != "" }

func (m *Model) setAccount(a anilist.Account) {
	m.account = a
	if err := a.Save(m.d.AccountPath); err != nil {
		m.status = "Could not save the AniList link: " + err.Error()
	}
}

type syncDoneMsg struct {
	id  int
	err error
}

// syncAniList sends a show's furthest watched episode to the linked AniList account.
func (m *Model) syncAniList(id int) tea.Cmd {
	s := m.d.Lib.Shows[id]
	if m.account.Token == "" || s == nil || len(s.Watched) == 0 {
		return nil
	}
	ep := s.Watched[len(s.Watched)-1]
	done := s.Total > 0 && ep >= s.Total
	al, token := m.d.AL, m.account.Token
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		return syncDoneMsg{id, al.SyncProgress(ctx, token, id, ep, done)}
	}
}

// onSynced keeps failed shows in Lib.Unsynced; they're sent again at start-up,
// after the next sync that works, and after linking again.
func (m *Model) onSynced(msg syncDoneMsg) tea.Cmd {
	lib := m.d.Lib
	if msg.err != nil {
		if !slices.Contains(lib.Unsynced, msg.id) {
			lib.Unsynced = append(lib.Unsynced, msg.id)
			m.save()
		}
		if errors.Is(msg.err, anilist.ErrSignedOut) {
			m.setAccount(anilist.Account{})
			return m.notify("AniList sign-in expired · link again in Settings")
		}
		return m.notify("AniList didn't update · ani-tv will try again")
	}
	if i := slices.Index(lib.Unsynced, msg.id); i >= 0 {
		lib.Unsynced = slices.Delete(lib.Unsynced, i, i+1)
		m.save()
	}
	return m.retrySync()
}

// retrySync sends every show AniList is missing, then forgets them; each
// one that fails again is put back by onSynced.
func (m *Model) retrySync() tea.Cmd {
	lib := m.d.Lib
	if m.account.Token == "" || lib == nil || len(lib.Unsynced) == 0 {
		return nil
	}
	var cmds []tea.Cmd
	for _, id := range lib.Unsynced {
		cmds = append(cmds, m.syncAniList(id))
	}
	lib.Unsynced = nil
	m.save()
	return tea.Batch(cmds...)
}

type importedMsg struct {
	entries []anilist.ListEntry
	err     error
}

// importAniList fetches the linked account's anime list for onImported to merge.
func (m *Model) importAniList() tea.Cmd {
	if m.account.Token == "" {
		return nil
	}
	al, a := m.d.AL, m.account
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		es, err := al.List(ctx, a.Token, a.Name)
		return importedMsg{es, err}
	}
}

// onImported merges an AniList list into the library. Like syncing, it never
// moves progress backwards, and it adds no History: nothing was watched here.
func (m *Model) onImported(msg importedMsg) tea.Cmd {
	if msg.err != nil {
		if errors.Is(msg.err, anilist.ErrSignedOut) {
			m.setAccount(anilist.Account{})
			return m.notify("AniList sign-in expired · link again in Settings")
		}
		return m.notify("Couldn't import from AniList: " + msg.err.Error())
	}
	lib := m.d.Lib
	n := 0
	for _, e := range msg.entries {
		md := e.Media
		if e.Status == "DROPPED" || md.ID == 0 {
			continue
		}
		n++
		lib.SetArt(md.ID, md.CoverImage.Large, md.CoverImage.Color)
		s := lib.Ensure(md.ID, md.Name())
		if md.Episodes > 0 {
			s.Total = md.Episodes
		}
		if e.Progress == 0 {
			if e.Status != "COMPLETED" && s.LastEp == 0 && s.ResumeEp == 0 && !lib.InWatchLater(md.ID) {
				lib.WatchLater = append(lib.WatchLater, md.ID) // planned, or "watching" with nothing seen yet
			}
		} else {
			for ep := 1; ep <= e.Progress; ep++ {
				if !slices.Contains(s.Watched, ep) {
					s.Watched = append(s.Watched, ep)
				}
			}
			slices.Sort(s.Watched)
			s.LastEp = max(s.LastEp, e.Progress)
			lib.WatchLater = slices.DeleteFunc(lib.WatchLater, func(x int) bool { return x == md.ID })
		}
		if at := time.Unix(e.UpdatedAt, 0); e.UpdatedAt > 0 && at.After(s.UpdatedAt) {
			s.UpdatedAt = at
		}
		if e.Status == "COMPLETED" && !slices.Contains(lib.Completed, md.ID) {
			lib.Completed = append(lib.Completed, md.ID)
		}
	}
	m.save()
	return m.notify(fmt.Sprintf("Imported %d shows from AniList", n))
}

// openURL opens u in the default browser; if that fails, the dialog still shows the address.
// A variable so tests don't open one.
var openURL = func(u string) tea.Cmd {
	return func() tea.Msg {
		var c *exec.Cmd
		switch runtime.GOOS {
		case "windows":
			c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
		case "darwin":
			c = exec.Command("open", u)
		default:
			c = exec.Command("xdg-open", u)
		}
		c.Start()
		return nil
	}
}

type linkedMsg struct {
	token, name string
	err         error
}

// linkModal takes the token AniList shows after the user approves ani-tv.
type linkModal struct {
	m       *Model
	in      textinput.Model
	busy    bool
	problem string
	btnY    int // line of the Link / Cancel buttons, for clicks
}

func newLinkModal(m *Model) (*linkModal, tea.Cmd) {
	in := textinput.New()
	in.Placeholder = "paste the token here"
	in.EchoMode = textinput.EchoPassword // it's a password for the account
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	focus := in.Focus() // before the copy below, or the dialog's input isn't focused
	return &linkModal{m: m, in: in}, tea.Batch(focus, openURL(anilist.AuthURL()))
}

func (d *linkModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	switch msg := msg.(type) {
	case linkedMsg:
		d.busy = false
		if msg.err != nil {
			d.problem = "AniList didn't accept that token. Copy the whole thing and try again."
			if !errors.Is(msg.err, anilist.ErrSignedOut) {
				d.problem = "Couldn't reach AniList: " + msg.err.Error()
			}
			return d, nil
		}
		d.m.setAccount(anilist.Account{Token: msg.token, Name: msg.name})
		return nil, tea.Batch(d.m.notify("Linked to AniList as "+msg.name), d.m.retrySync(), d.m.importAniList())
	case tea.KeyPressMsg:
		if d.busy {
			return d, nil
		}
		switch msg.String() {
		case "esc":
			return nil, nil
		case "enter":
			token := strings.TrimSpace(d.in.Value())
			if token == "" {
				return d, nil
			}
			d.busy, d.problem = true, ""
			al := d.m.d.AL
			return d, func() tea.Msg {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				name, err := al.Viewer(ctx, token)
				return linkedMsg{token, name, err}
			}
		}
	}
	var cmd tea.Cmd
	d.in, cmd = d.in.Update(msg) // typing and pasting
	return d, cmd
}

func (d *linkModal) View(w, h int) string {
	textW := min(70, w-4)
	d.in.SetWidth(textW - 4)
	text := lipgloss.NewStyle().Width(textW).Render
	rows := []string{
		titleStyle.Render("Link AniList"), "",
		text("Your browser is opening AniList. Approve ani-tv there, then copy the token it shows and paste it here."), "",
		dimStyle.Render(text("Browser didn't open? Go to " + anilist.AuthURL())), "",
		d.in.View(),
	}
	switch {
	case d.busy:
		rows = append(rows, "", spinView(d.m)+" Checking with AniList")
	case d.problem != "":
		rows = append(rows, "", errStyle.Render(text(d.problem)))
	}
	rows = append(rows, "", dimStyle.Render(text("ani-tv then updates your progress on AniList after each episode. The token stays on this computer.")), "")
	d.btnY = lipgloss.Height(strings.Join(rows, "\n"))
	rows = append(rows, okCancel("Link"))
	return strings.Join(rows, "\n")
}

func (d *linkModal) Click(x, y int) (overlay, tea.Cmd) {
	if k, ok := okCancelAt(x, "Link"); ok && y == d.btnY {
		return d.Update(k)
	}
	return d, nil
}

func (d *linkModal) Hints() string { return "enter link · esc cancel" }
