package ui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
	"ani-tv/internal/discord"
	"ani-tv/internal/library"
)

// msgModal shows a message. locked (now playing) ignores every key so mpv
// can't be orphaned; otherwise esc closes it.
type msgModal struct {
	title, text string
	cover       string
	locked      bool
	spin        bool // waiting: show the spinner by the title
	m           *Model
	retry       *playMsg // set: offer "u" to update ani-cli and play again
	copyText    string   // set: "c" copies it to the clipboard
}

func (d *msgModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || d.locked {
		return d, nil
	}
	switch k.String() {
	case "esc", "enter":
		return nil, nil
	case "c":
		if d.copyText != "" && d.m != nil {
			return d, tea.Batch(tea.SetClipboard(d.copyText), d.m.notify("Copied · paste it into a terminal"))
		}
	case "u":
		if d.retry != nil && d.m != nil {
			wait := &msgModal{m: d.m, spin: true, locked: true, title: "Updating ani-cli",
				text: dimStyle.Render("Fetching the latest version. This takes a few seconds.")}
			return wait, d.m.updateAniCli(*d.retry)
		}
	}
	return d, nil
}

func (d *msgModal) View(w, h int) string {
	textW := min(70, w-4)
	title := titleStyle.Render(d.title)
	if d.spin && d.m != nil {
		title = spinView(d.m) + " " + title
	}
	body := title + "\n\n" + lipgloss.NewStyle().Width(textW).Render(d.text)
	if d.cover != "" && d.m != nil {
		return lipgloss.JoinHorizontal(lipgloss.Top, d.m.art(d.cover, artW, artH, true), "   ", body)
	}
	return body
}

func (d *msgModal) Hints() string {
	if d.copyText != "" {
		return "c copy the command · esc close"
	}
	if d.retry != nil {
		return "u update ani-cli & try again · esc close"
	}
	if d.locked {
		return "close " + d.m.playerName() + " to come back · ctrl+c force quit"
	}
	return "esc close"
}

func errModal(title, text string) *msgModal {
	return &msgModal{title: title, text: errStyle.Render(text)}
}

// pickerModal asks which ani-cli result is the show when matching isn't sure.
type pickerModal struct {
	p       playMsg
	query   string
	results []anicli.Result
	cur     int
}

func (s *pickerModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	switch k.String() {
	case "esc":
		return nil, nil
	case "enter":
		r := s.results[s.cur]
		mt := library.Match{Query: s.query, Index: r.Index, Title: r.Title, Episodes: r.Episodes}
		p := s.p
		return s, func() tea.Msg { return pickedMsg{p, mt} }
	}
	s.cur = listMove(k.String(), s.cur, len(s.results))
	return s, nil
}

func (s *pickerModal) View(w, h int) string {
	lines := []string{titleStyle.Render("Which one is it?"),
		dimStyle.Render("ani-cli found several matches for " + s.p.Title + ". Your pick is remembered."), ""}
	from, to := window(s.cur, len(s.results), max(3, h-6))
	for i := from; i < to; i++ {
		lines = append(lines, row(i == s.cur, fit(s.results[i].Title, min(70, w-6))))
	}
	return strings.Join(lines, "\n")
}

func (s *pickerModal) Hints() string { return "↑↓ move · enter pick · esc cancel" }

// helpModal lists every key, grouped, in plain words.
type helpModal struct{}

var helpKeys = []struct{ group, keys, what string }{
	{"Getting around", "mouse", "click anything · scroll to move"},
	{"", "←→↑↓  hjkl", "move around"},
	{"", "tab  1 2 3", "Home · Search · My List"},
	{"", "/", "search for a show"},
	{"", "esc", "go back · close a window"},
	{"Watching", "enter", "watch (Continue watching) or see details"},
	{"", "o", "see a show's details"},
	{"", "p", "watch the next episode (details page)"},
	{"", "P / J", "start a watch party (details) / join one (Home)"},
	{"", "g", "go to an episode number (details page)"},
	{"", "d", "switch Japanese audio + subtitles / English dub"},
	{"", "r", "wrong show played? re-match it next time"},
	{"", "J  K", "scroll the story summary"},
	{"Your list", "w", "save to or remove from My List"},
	{"", "[  ]", "switch My List tabs · previous / next season (details)"},
	{"", "f", "filter My List by name"},
	{"Other", "ctrl+k  :", "commands: run anything, or jump to one of your shows"},
	{"", "s / q", "settings (audio, quality, contrast) / quit"},
}

func (helpModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && slices.Contains([]string{"esc", "?", "q", "enter"}, k.String()) {
		return nil, nil
	}
	return helpModal{}, nil
}

func (helpModal) View(w, h int) string {
	lines := []string{titleStyle.Render("How to use ani-tv")}
	compact := h < 27 // group headings don't fit on short windows
	if compact {
		lines = append(lines, "")
	}
	for _, k := range helpKeys {
		if k.group != "" && !compact {
			lines = append(lines, "", lipgloss.NewStyle().Bold(true).Render(k.group))
		}
		lines = append(lines, selStyle.Render(fmt.Sprintf("  %-12s", k.keys))+"  "+k.what)
	}
	return strings.Join(lines, "\n")
}

func (helpModal) Hints() string { return "esc close" }

// welcomeModal greets first-time users once.
type welcomeModal struct{ m *Model }

func (d *welcomeModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && slices.Contains([]string{"esc", "enter", "space", "q"}, k.String()) {
		d.m.d.Lib.Settings.Welcomed = true
		d.m.save()
		return nil, nil
	}
	return d, nil
}

func (d *welcomeModal) View(w, h int) string {
	tip := func(n, s string) string { return selStyle.Render(n) + "  " + s }
	return strings.Join([]string{
		gradient("Welcome to ani-tv ✦", accent, violet), "",
		"Watch anime right here. No account, nothing to sign up for.", "",
		tip("1", "Move with the arrow keys, or just click and scroll."),
		tip("2", "Press enter (or click) on a show to watch or see details."),
		tip("3", "Your progress saves by itself. Pick up where you left off."),
		tip("?", "Forgot a key? Press ? any time."), "",
		dimStyle.Render("Press enter to start."),
	}, "\n")
}

func (d *welcomeModal) Hints() string { return "enter start" }

// settingsModal edits defaults; every change is saved immediately.
type settingsModal struct {
	m   *Model
	row int
}

var qualities = []string{"best", "1080p", "720p", "480p"}

func (s *settingsModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return s, nil
	}
	set := &s.m.d.Lib.Settings
	switch ks := k.String(); ks {
	case "esc", "s", "enter":
		return nil, nil
	case "up", "k":
		s.row = (s.row + s.rows() - 1) % s.rows()
	case "down", "j":
		s.row = (s.row + 1) % s.rows()
	case "left", "h", "right", "l":
		step := 1
		if ks == "left" || ks == "h" {
			step = len(qualities) - 1
		}
		switch s.keys()[s.row] {
		case "audio":
			set.Dub = !set.Dub
		case "quality":
			i := max(0, slices.Index(qualities, set.Quality))
			set.Quality = qualities[(i+step)%len(qualities)]
		case "contrast":
			set.HighContrast = !set.HighContrast
			setTheme(set.HighContrast)
		case "player":
			set.Player = map[string]string{"": "vlc", "vlc": ""}[set.Player]
		case "skip":
			set.SkipIntro = !set.SkipIntro
		case "discord":
			set.Discord = !set.Discord
		case "anilist":
			if s.m.account.Token != "" {
				s.m.setAccount(anilist.Account{})
				return s, s.m.notify("Unlinked AniList")
			}
			return newLinkModal(s.m)
		case "import":
			return s, tea.Batch(s.m.notify("Importing your AniList list…"), s.m.importAniList())
		}
		s.m.save()
	}
	return s, nil
}

func (s *settingsModal) View(w, h int) string {
	set := s.m.d.Lib.Settings
	opt := func(names []string, cur string) string {
		var parts []string
		for _, n := range names {
			if n == cur {
				parts = append(parts, button(n, true, accent))
			} else {
				parts = append(parts, dimStyle.Render(" "+n+" "))
			}
		}
		return strings.Join(parts, " ")
	}
	audio, contrast := audioName(false), "Off"
	if set.Dub {
		audio = audioName(true)
	}
	if set.HighContrast {
		contrast = "On"
	}
	label := func(key, s2 string) string {
		if s.keys()[s.row] == key {
			return selStyle.Render("▸ " + s2)
		}
		return "  " + s2
	}
	rows := []string{
		titleStyle.Render("Settings"), "",
		label("audio", fmt.Sprintf("%-15s", "Audio")) + opt([]string{audioName(false), audioName(true)}, audio),
		"",
		label("quality", fmt.Sprintf("%-15s", "Video quality")) + opt(qualities, set.Quality),
		"",
		label("contrast", fmt.Sprintf("%-15s", "High contrast")) + opt([]string{"Off", "On"}, contrast),
	}
	if s.m.d.CanVLC {
		rows = append(rows, "", label("player", fmt.Sprintf("%-15s", "Video player"))+opt([]string{"mpv", "VLC"}, s.m.playerName()))
	}
	if s.m.d.CanSkip {
		skip := "Off"
		if set.SkipIntro {
			skip = "On"
		}
		rows = append(rows, "", label("skip", fmt.Sprintf("%-15s", "Skip intros"))+opt([]string{"Off", "On"}, skip))
	}
	if discord.AppID != "" {
		on := "Off"
		if set.Discord {
			on = "On"
		}
		rows = append(rows, "", label("discord", fmt.Sprintf("%-15s", "Discord status"))+opt([]string{"Off", "On"}, on))
	}
	if s.m.canLink() {
		state, act := "Not linked", "→ link"
		if a := s.m.account; a.Token != "" {
			state, act = "Linked as "+a.Name, "→ unlink"
		}
		rows = append(rows, "", label("anilist", fmt.Sprintf("%-15s", "AniList"))+" "+state+"  "+dimStyle.Render(act))
		if s.m.account.Token != "" {
			rows = append(rows, "", label("import", fmt.Sprintf("%-15s", "Import list"))+" "+dimStyle.Render("→ add your AniList shows to My List"))
		}
	}
	rows = append(rows, "", dimStyle.Render("Change audio for one show: press d on its page."))
	return strings.Join(rows, "\n")
}

// keys names the settings shown, in order; some need a tool or an app id.
func (s *settingsModal) keys() []string {
	k := []string{"audio", "quality", "contrast"}
	if s.m.d.CanVLC {
		k = append(k, "player")
	}
	if s.m.d.CanSkip {
		k = append(k, "skip")
	}
	if discord.AppID != "" {
		k = append(k, "discord")
	}
	if s.m.canLink() {
		k = append(k, "anilist")
		if s.m.account.Token != "" {
			k = append(k, "import")
		}
	}
	return k
}

func (s *settingsModal) rows() int { return len(s.keys()) }

// Click on a setting selects it and changes it, like → does. Rows are 2 lines apart, under the title.
func (s *settingsModal) Click(x, y int) (overlay, tea.Cmd) {
	if i := (y - 2) / 2; y >= 2 && y%2 == 0 && i < s.rows() {
		s.row = i
		return s.Update(keyRight)
	}
	return s, nil
}

func (s *settingsModal) Hints() string { return "↑↓ choose · ←→ change · esc close" }

// audioName says sub/dub in plain words.
func audioName(dub bool) string {
	if dub {
		return "English dub"
	}
	return "Japanese + subtitles"
}

const upNextSecs = 10

type upNextTickMsg struct{}

func upNextTick() tea.Cmd {
	return tick(time.Second, func(time.Time) tea.Msg { return upNextTickMsg{} })
}

// upNextModal offers the next episode with a countdown, like streaming sites.
type upNextModal struct {
	p    playMsg
	secs int
}

func (u *upNextModal) Update(msg tea.Msg) (overlay, tea.Cmd) {
	play := func() (overlay, tea.Cmd) {
		p := u.p
		return nil, func() tea.Msg { return p }
	}
	switch msg := msg.(type) {
	case upNextTickMsg:
		if u.secs--; u.secs <= 0 {
			return play()
		}
		return u, upNextTick()
	case tea.KeyPressMsg:
		switch msg.String() {
		case "enter", "p":
			return play()
		case "esc", "q":
			return nil, nil
		}
	}
	return u, nil
}

func (u *upNextModal) View(w, h int) string {
	return titleStyle.Render("Up next") + "\n\n" +
		fmt.Sprintf("%s · Episode %d", u.p.Title, u.p.Ep) + "\n\n" +
		dimStyle.Render(fmt.Sprintf("Starting in %d…", u.secs))
}

func (u *upNextModal) Hints() string { return "enter play now · esc not now" }
