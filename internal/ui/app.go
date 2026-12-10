// Package ui is the Bubble Tea front end: a website-like nav bar over a stack of screens.
package ui

import (
	"context"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	uv "github.com/charmbracelet/ultraviolet"

	"ani-tv/internal/anicli"
	"ani-tv/internal/anilist"
	"ani-tv/internal/img"
	"ani-tv/internal/library"
)

// player is the part of anicli.Driver the UI uses; tests substitute a fake.
type player interface {
	Search(ctx context.Context, q string, dub bool) ([]anicli.Result, error)
	PlayCmd(o anicli.PlayOpts) *exec.Cmd
	// Position is where the last play stopped; ok=false if mpv couldn't say.
	Position() (pos, dur float64, ok bool)
	// Update runs ani-cli -U, returning its last line of output.
	Update(ctx context.Context) (string, error)
	DownloadCmd(o anicli.PlayOpts, dir string) *exec.Cmd
	PlayFileCmd(path string, start float64, title string) *exec.Cmd
	// Episodes lists episode titles from the streaming site, for shows AniList has none for.
	Episodes(ctx context.Context, query string, anilistID int) ([]anicli.Episode, error)
}

type Deps struct {
	Lib     *library.Library
	AL      *anilist.Client
	Ani     player
	Missing []string
	Img     *img.Store
	CanSkip bool // ani-skip is installed, so intros can be skipped
	CanVLC  bool // VLC is installed, so Settings offers it instead of mpv
	// CanParty: Syncplay is installed. Join: a watch party room to join at start.
	CanParty bool
	Join     string
	// CanDownload: yt-dlp or ffmpeg is installed. DownloadDir: where episodes go.
	CanDownload bool
	DownloadDir string
	// Update notice: running version, how to ask for the latest, how to upgrade
	// ("" = manual download). A nil LatestRelease skips the check.
	Version       string
	LatestRelease func(context.Context) (string, error)
	UpgradeCmd    string
	// AccountPath is where a linked AniList account is kept ("" = linking off).
	AccountPath string
}

// screen is one page. Pages receive every non-key message so async results
// reach whoever asked; each page ignores messages that are not its own.
type screen interface {
	Update(tea.Msg) (screen, tea.Cmd)
	View(w, h int) string
	Hints() string
}

// capturer is implemented by screens that are taking text input, so global
// single-letter shortcuts must not fire.
type capturer interface{ Capturing() bool }

type openShowMsg struct{ ID int }

type playMsg struct {
	ID     int
	Title  string   // display title
	Titles []string // ani-cli search order: romaji, then English
	Total  int      // 0 = unknown
	Ep     int
	// Download saves the episode instead of playing it (same matching flow).
	Download bool
	// Room is set for a watch party: played through Syncplay in this room.
	Room string
}

type playDoneMsg struct {
	ID  int
	Ep  int
	Err error
	p   playMsg
}

// popMsg closes the top pushed screen.
type popMsg struct{}

var navNames = []string{"Home", "Search", "My List"}

type Model struct {
	d           Deps
	w, h        int
	nav         int
	roots       []screen
	stack       []screen        // pages opened on top of the current nav root
	status      string          // last error worth showing (e.g. save failed)
	pending     overlay         // "Finding…" dialog awaiting ani-cli results
	frame       string          // what Update last rendered; View shows it instead of rendering again
	downloading map[string]bool // "id#ep" being saved in the background
	newVersion  string          // a newer release tag, once known

	modal     overlay
	modalBox  [4]int // x, y, w, h of the open dialog, for clicks
	hits      []hit  // clickable areas of the last rendered frame
	spin      spinner.Model
	spinning  bool
	copied    bool // setup screen: install command copied
	toast     string
	toastSeq  int
	want      map[string]bool // cover urls seen in the last render, not yet requested
	requested map[string]bool
	gfx       *graphics
	account   anilist.Account // linked AniList user, if any
}

func New(d Deps) *Model {
	m := &Model{d: d, want: map[string]bool{}, requested: map[string]bool{}, gfx: newGraphics(os.Getenv),
		spin: spinner.New(spinner.WithSpinner(spinner.MiniDot)), downloading: map[string]bool{}}
	setTheme(d.Lib != nil && d.Lib.Settings.HighContrast)
	if d.AccountPath != "" {
		m.account = anilist.LoadAccount(d.AccountPath)
	}
	if d.Lib != nil && !d.Lib.Settings.Welcomed && len(d.Missing) == 0 {
		m.modal = &welcomeModal{m: m}
	}
	m.gfx.ready = func(url string) bool {
		if d.Img == nil {
			return false
		}
		_, ok := d.Img.Image(url)
		return ok
	}
	m.roots = []screen{newHome(m), newSearch(m), newMyList(m)}
	return m
}

func (m *Model) Init() tea.Cmd {
	if len(m.d.Missing) > 0 {
		return nil
	}
	var join tea.Cmd
	if room := m.d.Join; room != "" {
		join = func() tea.Msg { return joinMsg{room} }
	}
	return tea.Batch(loadTrending(m.d.AL), loadPopular(m.d.AL), m.gfx.cellSizeQuery(), m.checkUpdate(), join, m.retrySync())
}

func (m *Model) save() {
	if err := m.d.Lib.Save(); err != nil {
		m.status = "Could not save library: " + err.Error()
	}
}

func (m *Model) dubFor(id int) bool {
	if s := m.d.Lib.Shows[id]; s != nil {
		return s.Dub
	}
	return m.d.Lib.Settings.Dub
}

func (m *Model) top() screen {
	if n := len(m.stack); n > 0 {
		return m.stack[n-1]
	}
	return m.roots[m.nav]
}

func (m *Model) setTop(s screen) {
	if n := len(m.stack); n > 0 {
		m.stack[n-1] = s
	} else {
		m.roots[m.nav] = s
	}
}

func (m *Model) push(s screen) { m.stack = append(m.stack, s) }

func (m *Model) switchNav(i int) tea.Cmd {
	m.stack = nil
	m.nav = i
	if r, ok := m.roots[i].(interface{ focus() tea.Cmd }); ok {
		return r.focus()
	}
	return nil
}

// Update handles msg, then renders once to discover covers the new frame
// needs and starts loading them (View can't return commands).
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	cmd := m.update(msg)
	m.frame = ""
	if len(m.d.Missing) > 0 || m.d.Img == nil {
		return m, cmd
	}
	frame := m.render()
	m.frame = frame
	cmds := []tea.Cmd{cmd, m.gfxAfterRender(frame)}
	for url := range m.want {
		m.requested[url] = true
		cmds = append(cmds, m.loadImg(url))
	}
	clear(m.want)
	if !m.spinning && m.busy() {
		m.spinning = true
		cmds = append(cmds, spinTick())
	}
	return m, tea.Batch(cmds...)
}

// hit is a clickable area: x, y, w, h in screen cells.
type hit struct {
	x, y, w, h int
	do         func() tea.Cmd
}

// zone registers a clickable area for the frame being rendered.
func (m *Model) zone(x, y, w, h int, do func() tea.Cmd) {
	m.hits = append(m.hits, hit{x, y, w, h, do})
}

type spinMsg struct{}

func spinTick() tea.Cmd {
	return tick(100*time.Millisecond, func(time.Time) tea.Msg { return spinMsg{} })
}

// busier is a screen that is waiting on the network.
type busier interface{ Busy() bool }

// busy reports whether anything on screen is loading, which drives the spinner.
func (m *Model) busy() bool {
	if m.modal != nil && m.modal == m.pending {
		return true // finding the show on ani-cli
	}
	b, ok := m.top().(busier)
	return ok && b.Busy()
}

func spinView(m *Model) string { return selStyle.Render(m.spin.View()) }

var (
	keyUp, keyDown    = tea.KeyPressMsg{Code: tea.KeyUp}, tea.KeyPressMsg{Code: tea.KeyDown}
	keyLeft, keyRight = tea.KeyPressMsg{Code: tea.KeyLeft}, tea.KeyPressMsg{Code: tea.KeyRight}
	keyEnter, keyEsc  = tea.KeyPressMsg{Code: tea.KeyEnter}, tea.KeyPressMsg{Code: tea.KeyEscape}
)

// press runs a key as if typed; mouse actions reuse the keyboard paths.
func (m *Model) press(k tea.KeyPressMsg) tea.Cmd { return m.handleKey(k) }

func (m *Model) click(mo tea.Mouse) tea.Cmd {
	if mo.Button != tea.MouseLeft {
		return nil
	}
	if m.modal != nil {
		b := m.modalBox
		if mo.X < b[0] || mo.X >= b[0]+b[2] || mo.Y < b[1] || mo.Y >= b[1]+b[3] {
			return m.press(keyEsc) // click outside a dialog closes it (unless it's locked)
		}
		if c, ok := m.modal.(clicker); ok {
			var cmd tea.Cmd
			m.modal, cmd = c.Click(mo.X-b[0]-3, mo.Y-b[1]-2) // inside the border and padding
			return cmd
		}
		return nil
	}
	for i := len(m.hits) - 1; i >= 0; i-- {
		h := m.hits[i]
		if mo.X >= h.x && mo.X < h.x+h.w && mo.Y >= h.y && mo.Y < h.y+h.h {
			return h.do()
		}
	}
	return nil
}

func (m *Model) wheel(mo tea.Mouse) tea.Cmd {
	switch {
	case mo.Button == tea.MouseWheelLeft || (mo.Button == tea.MouseWheelUp && mo.Mod.Contains(tea.ModShift)):
		return m.press(keyLeft)
	case mo.Button == tea.MouseWheelRight || (mo.Button == tea.MouseWheelDown && mo.Mod.Contains(tea.ModShift)):
		return m.press(keyRight)
	case mo.Button == tea.MouseWheelUp:
		return m.press(keyUp)
	case mo.Button == tea.MouseWheelDown:
		return m.press(keyDown)
	}
	return nil
}

func (m *Model) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case tea.MouseClickMsg:
		return m.click(tea.Mouse(msg))
	case tea.MouseWheelMsg:
		return m.wheel(tea.Mouse(msg))
	case spinMsg:
		if !m.busy() {
			m.spinning = false
			return nil
		}
		m.spin, _ = m.spin.Update(m.spin.Tick())
		return spinTick()
	case toastExpireMsg:
		if msg.seq == m.toastSeq {
			m.toast = ""
		}
		return nil
	case gfxPaintMsg:
		return m.gfxPaint(msg)
	case gfxRawMsg:
		return m.gfxRaw(msg)
	case uv.CellSizeEvent:
		m.gfx.setCellSize(msg.Width, msg.Height)
		return nil
	case importedMsg:
		return m.onImported(msg)
	case syncDoneMsg:
		return m.onSynced(msg)
	case latestMsg:
		return m.onLatest(msg)
	case imgLoadedMsg:
		return nil // re-render picks the image up
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		return m.gfx.cellSizeQuery() // font size may have changed too
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	case popMsg:
		if len(m.stack) > 0 {
			m.stack = m.stack[:len(m.stack)-1]
		}
		return nil
	case paletteRunMsg:
		if msg.c.do != nil {
			return msg.c.do(m)
		}
		return m.press(tea.KeyPressMsg{Code: rune(msg.c.key[0]), Text: msg.c.key})
	case paletteSearchMsg:
		focus := m.switchNav(1)
		s := m.roots[1].(*search)
		s.in.SetValue(msg.q)
		return tea.Batch(focus, s.run())
	case openShowMsg:
		s, cmd := newShow(m, msg.ID)
		m.push(s)
		return cmd
	case playMsg:
		return m.startPlay(msg)
	case joinMsg:
		return m.join(msg.room)
	case findMsg, pickedMsg, playDoneMsg, updateDoneMsg, downloadDoneMsg:
		return m.handlePlay(msg)
	}
	// broadcast async results to every live screen
	var cmds []tea.Cmd
	for i, r := range m.roots {
		var c tea.Cmd
		m.roots[i], c = r.Update(msg)
		cmds = append(cmds, c)
	}
	for i, s := range m.stack {
		var c tea.Cmd
		m.stack[i], c = s.Update(msg)
		cmds = append(cmds, c)
	}
	if m.modal != nil {
		var c tea.Cmd
		m.modal, c = m.modal.Update(msg)
		cmds = append(cmds, c)
	}
	return tea.Batch(cmds...)
}

func (m *Model) handleKey(k tea.KeyPressMsg) tea.Cmd {
	ks := k.String()
	if ks == "ctrl+c" {
		return tea.Quit
	}
	if len(m.d.Missing) > 0 {
		switch ks {
		case "q", "esc":
			return tea.Quit
		case "c":
			if c := installCmd(runtime.GOOS); c != "" {
				m.copied = true
				return tea.SetClipboard(c)
			}
		}
		return nil
	}
	if m.modal != nil {
		var cmd tea.Cmd
		m.modal, cmd = m.modal.Update(k)
		return cmd
	}
	// Tab and ctrl+k never type anything, so they work even while a text box has focus.
	switch ks {
	case "ctrl+k":
		return m.openPalette()
	case "tab":
		return m.switchNav((m.nav + 1) % len(navNames))
	case "shift+tab":
		return m.switchNav((m.nav + len(navNames) - 1) % len(navNames))
	}
	capturing := false
	if c, ok := m.top().(capturer); ok {
		capturing = c.Capturing()
	}
	if !capturing {
		switch ks {
		case "q":
			return tea.Quit
		case "1", "2", "3":
			return m.switchNav(int(ks[0] - '1'))
		case "/":
			return m.switchNav(1)
		case "U":
			if m.newVersion != "" {
				m.modal = &msgModal{m: m, title: "ani-tv " + m.newVersion + " is out", text: upgradeText(m.d.UpgradeCmd),
					copyText: m.d.UpgradeCmd}
			}
			return nil
		case "?":
			m.modal = helpModal{}
			return nil
		case ":":
			return m.openPalette()
		case "s":
			m.modal = &settingsModal{m: m}
			return nil
		case "esc":
			if len(m.stack) > 0 {
				m.stack = m.stack[:len(m.stack)-1]
				return nil
			}
		}
	}
	s, cmd := m.top().Update(k)
	m.setTop(s)
	return cmd
}

func (m *Model) View() tea.View {
	frame := m.frame
	if frame == "" {
		frame = m.render()
	}
	v := tea.NewView(frame)
	v.AltScreen = true
	v.WindowTitle = "ani-tv"
	v.MouseMode = tea.MouseModeCellMotion // clicks and wheel, no hover traffic
	if os.Getenv("NO_COLOR") == "" {
		v.BackgroundColor, v.ForegroundColor = page, ink
	}
	if m.busy() { // Windows Terminal and others show this on the tab
		v.ProgressBar = tea.NewProgressBar(tea.ProgressBarIndeterminate, 0)
	}
	return v
}

const minW, minH = 80, 24

func (m *Model) render() string {
	m.gfx.order = m.gfx.order[:0]
	m.hits = m.hits[:0]
	w, h := m.w, m.h
	if len(m.d.Missing) > 0 {
		return setupView(m.d.Missing, max(w, 40), m.copied)
	}
	if w < minW || h < minH {
		return lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center,
			dimStyle.Render("Make the window bigger (80×24)"))
	}
	names, _ := tabs(navNames, m.nav)
	left := " " + gradient("✦ ani-tv", accent, violet) + "   "
	x := lipgloss.Width(left)
	for i, n := range navNames {
		cw := lipgloss.Width(n) + 2
		m.zone(x, 0, cw, 2, func() tea.Cmd { return m.switchNav(i) })
		x += cw + 1
	}
	right := dimStyle.Render(audioName(m.d.Lib.Settings.Dub)+" · "+m.d.Lib.Settings.Quality+" quality") + "  " + keycaps("? help", 20) + " "
	if lipgloss.Width(left)+lipgloss.Width(names)+lipgloss.Width(right) >= w {
		right = keycaps("? help", 20) + " " // narrow window: the audio/quality status goes first
	}
	if m.newVersion != "" {
		right = selStyle.Render("⬆ "+m.newVersion+" out") + " " + keycaps("U", 6) + "  " + right
	}
	gap := max(1, w-lipgloss.Width(left)-lipgloss.Width(names)-lipgloss.Width(right))
	helpW := lipgloss.Width(keycaps("? help", 20))
	m.zone(w-1-helpW, 0, helpW, 1, func() tea.Cmd { return m.press(tea.KeyPressMsg{Code: '?', Text: "?"}) })
	header := left + names + strings.Repeat(" ", gap) + right
	underline := rule(w)

	hints := m.top().Hints()
	if m.modal != nil {
		hints = m.modal.Hints()
	}
	footer := " " + keycaps(hints, w-2)
	if m.status != "" {
		footer = " " + errStyle.Render(m.status) + "\n" + footer
	}
	bodyH := h - 3 - strings.Count(footer, "\n")
	first := len(m.hits)
	body := m.top().View(w, bodyH)
	for i := first; i < len(m.hits); i++ {
		m.hits[i].y += 2 // screens register zones relative to the body, which starts under the header
	}
	body = lipgloss.NewStyle().Width(w).MaxWidth(w).Height(bodyH).MaxHeight(bodyH).Render(body)
	return m.compose(strings.Join([]string{header, underline, body, footer}, "\n"), w, h)
}

// listMove applies up/down keys to a cursor over n items.
func listMove(ks string, cur, n int) int {
	switch ks {
	case "up", "k":
		cur--
	case "down", "j":
		cur++
	}
	return max(0, min(cur, n-1))
}

// window returns the [from,to) slice of n rows to show so cur stays visible.
func window(cur, n, height int) (int, int) {
	if height <= 0 || n <= height {
		return 0, n
	}
	from := max(0, min(cur-height/2, n-height))
	return from, from + height
}
