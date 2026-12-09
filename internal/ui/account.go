package ui

import (
	"context"
	"errors"
	"os/exec"
	"runtime"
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

type syncDoneMsg struct{ err error }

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
		return syncDoneMsg{al.SyncProgress(ctx, token, id, ep, done)}
	}
}

func (m *Model) onSynced(msg syncDoneMsg) tea.Cmd {
	switch {
	case errors.Is(msg.err, anilist.ErrSignedOut):
		m.setAccount(anilist.Account{})
		return m.notify("AniList sign-in expired · link again in Settings")
	case msg.err != nil:
		// shortcut: a failed sync isn't queued; the next episode of the show sends the furthest one anyway
		return m.notify("AniList didn't update · are you offline?")
	}
	return nil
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
}

func newLinkModal(m *Model) (*linkModal, tea.Cmd) {
	in := textinput.New()
	in.Placeholder = "paste the token here"
	in.EchoMode = textinput.EchoPassword // it's a password for the account
	st := in.Styles()
	st.Cursor.Blink = false
	in.SetStyles(st)
	return &linkModal{m: m, in: in}, tea.Batch(in.Focus(), openURL(anilist.AuthURL()))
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
		return nil, d.m.notify("Linked to AniList as " + msg.name)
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
	rows = append(rows, "", dimStyle.Render(text("ani-tv then updates your progress on AniList after each episode. The token stays on this computer.")))
	return strings.Join(rows, "\n")
}

func (d *linkModal) Hints() string { return "enter link · esc cancel" }
