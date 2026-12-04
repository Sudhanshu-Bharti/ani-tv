# ani-tv UI Overhaul Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rebuild the ani-tv interface as a streaming-site-style TUI (hero + poster rows, banner show page, poster grids, overlay dialogs) with half-block cover art.

**Architecture:** New `internal/img` package fetches/caches covers and renders them as half-block strings. AniList client and library gain art fields. `internal/ui` is rewritten on the same root-model + screen-stack skeleton, adding shared components (poster card, row strip, grid, buttons, tabs) and an overlay layer built with Lip Gloss v2's compositor. Playback/matching logic from v1 is kept.

**Tech Stack:** Go 1.26, `charm.land/bubbletea/v2`, `charm.land/bubbles/v2` (textinput, viewport, spinner, help), `charm.land/lipgloss/v2` (Layer/Compositor), stdlib `image`, `image/jpeg`, `image/png`.

**Spec:** `docs/superpowers/specs/2026-12-04-ui-overhaul-design.md` (and v1 spec `2026-12-04-ani-tv-design.md` for behaviour kept)

## Global Constraints

- Branch `feat/ui-overhaul` from `feat/ani-tv` HEAD.
- No new module dependencies (Charm v2 + stdlib + already-present `golang.org/x/sys`).
- Cross-platform Windows/macOS/Linux; each task ends with `go vet ./...`, `GOOS=linux go vet ./...`, `GOOS=darwin go vet ./...`.
- library.json stays backward compatible (new fields only, `omitempty`).
- All network and image decoding runs in `tea.Cmd`s, never in `Update`/`View`.
- Sizes (cols × rows): row poster 14×10 (+2 caption lines); hero cover 24×17; show cover 28×20; banner full width × 6 (centre-cropped); history thumb 6×4.
- Minimum terminal 80×24, else centred message `Make the window bigger (80×24)`.
- Timers go through package var `tick = tea.Tick`; tests replace it with a no-op so the synchronous test driver never sleeps.
- Images cached on disk forever at `UserCacheDir/ani-tv/img/<sha256(url)>`; rendered strings memoised in memory per (url, cols, rows, crop).

## Review Focus

1. **Cover download fails / URL empty / non-image bytes** → grey placeholder stays, no crash, no retry storm → Task 1 test `TestStoreBadImage`, Task 3 test `TestPosterPlaceholderWithoutArt`.
2. **Very long or CJK/emoji titles** → captions truncated by display width, card width stays exactly 14 → Task 3 test `TestPosterCardWidthWideTitle`.
3. **Terminal resized smaller than 80×24 and back** → message shown, then layout restores; no panic on negative widths → Task 3 test `TestTooSmall`.
4. **Empty rows (no continue watching, AniList offline)** → row hidden or shows a one-line hint; focus never lands on an empty row → Task 4 test `TestHomeSkipsEmptyRows`.
5. **Show with no streamingEpisodes and unknown episode count** → episode list falls back to "Episode N" lines up to the known count / next ep → Task 5 test `TestEpisodesWithoutTitles`.

---

### Task 1: `internal/img` — half-block renderer + cached store

**Files:** Create `internal/img/halfblock.go`, `internal/img/store.go`; Test `internal/img/img_test.go`

**Interfaces — Produces:**
- `func HalfBlock(m image.Image, cols, rows int, crop bool) string` — `rows` lines of `cols` cells; each cell `\x1b[38;2;R;G;Bm\x1b[48;2;R;G;Bm▀` (fg = upper pixel, bg = lower pixel), each line ends `\x1b[0m`. Image is resized to cols × rows*2 by box filter (average of covered source pixels). `crop=true` centre-crops to the target aspect first; `crop=false` stretches.
- `func Placeholder(cols, rows int) string` — same shape, flat `#2A2A35`.
- `type Store struct { Dir string; HTTP *http.Client }`; `func NewStore(dir string) *Store`
- `func (s *Store) Load(ctx context.Context, url string) (image.Image, error)` — disk cache by sha256(url), else GET (15s timeout, 10 MB cap), write cache, decode (jpeg/png via `image.Decode`).
- `func (s *Store) Render(url string, cols, rows int, crop bool) (string, bool)` — memoised render if `Load` has succeeded before for url (keeps decoded images in a mutex-guarded map), else `"", false`.

- [ ] **Step 1: Failing tests**
  - `TestHalfBlock2x2`: 1×2 image top red bottom blue, `HalfBlock(m,1,1,false)` == `"\x1b[38;2;255;0;0m\x1b[48;2;0;0;255m▀\x1b[0m"`.
  - `TestHalfBlockShape`: 30×40 image, `HalfBlock(m,14,10,false)` → 10 lines; `ansi.StringWidth` of each line == 14 (use `charm.land/x/ansi` if present in module graph, else strip `\x1b\[[0-9;]*m` and count runes).
  - `TestHalfBlockCrop`: 100×10 image left half black right half white, `crop=true` to 2×1 → both cells from the centre region (not pure black/white averages of the full width).
  - `TestStoreCaches`: httptest serves a PNG; two `Load` calls → 1 server hit; second `NewStore(sameDir).Load` → 0 new hits.
  - `TestStoreBadImage`: server returns `"not an image"` → `Load` error; `Render` returns `false`.
  - `TestRenderMemo`: after `Load`, `Render(url,14,10,false)` returns `true` and identical string twice.
- [ ] **Step 2:** `go test ./internal/img/` → FAIL. **Step 3:** implement. **Step 4:** PASS + vet ×3.
- [ ] **Step 5:** Commit `feat(img): half-block covers with disk cache`.

### Task 2: Data — AniList art fields, seasonal list, library art

**Files:** Modify `internal/anilist/anilist.go`, `internal/library/library.go`; Tests: extend both `_test.go`

**Interfaces — Produces:**
- `anilist.Media` adds: `CoverImage struct{ Large, ExtraLarge, Color string }`, `BannerImage string`, `NextAiringEpisode *struct{ Episode int; AiringAt int64 }`, `StreamingEpisodes []struct{ Title string }` (JSON names as AniList). `fields` const extended accordingly.
- `func (c *Client) Popular(ctx context.Context, season string, year int) ([]Media, error)` — `Page(perPage:20){media(type:ANIME,season:$s,seasonYear:$y,sort:POPULARITY_DESC,isAdult:false)}`, TTL 6h.
- `func CurrentSeason(t time.Time) (string, int)` — Dec/Jan/Feb → WINTER (Dec counts as next year), Mar–May SPRING, Jun–Aug SUMMER, Sep–Nov FALL.
- `func (m Media) EpisodeTitle(n int) string` — matches `^Episode n - (.+)$` in StreamingEpisodes; returns the part after ` - `, else `""`.
- `library.Show` adds `Cover string` and `Color string` (`json:",omitempty"`); `func (l *Library) SetArt(id int, cover, color string)` (creates entry via `Ensure`, only overwrites non-empty values).

- [ ] **Step 1: Failing tests**
  - `TestMediaArtFields`: fixture with coverImage/bannerImage/nextAiringEpisode/streamingEpisodes parses into fields.
  - `TestCurrentSeason`: 2026-12-04 → (`WINTER`, 2027); 2026-04-01 → (`SPRING`, 2026); 2026-10-01 → (`FALL`, 2026).
  - `TestPopularSendsSeason`: server asserts request body contains `"s":"WINTER"` and `"y":2027`.
  - `TestEpisodeTitle`: streamingEpisodes `["Episode 2 - It Didn't Have to Be Magic...","Episode 10 - X"]` → `EpisodeTitle(2)=="It Didn't Have to Be Magic..."`, `EpisodeTitle(1)==""`, `EpisodeTitle(10)=="X"`.
  - `TestSetArt` (library): SetArt then Save/Load round-trip keeps Cover/Color; SetArt with empty strings keeps old values.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** PASS + vet ×3. **Step 5:** Commit `feat: art fields, seasonal list, library art`.

### Task 3: UI foundation — theme, components, overlays, image plumbing

**Files:** Rewrite `internal/ui/styles.go` → `internal/ui/theme.go`; Create `internal/ui/components.go`, `internal/ui/overlay.go`; Modify `internal/ui/app.go`, `internal/ui/helpers_test.go`; Test `internal/ui/components_test.go`

**Interfaces — Produces (used by Tasks 4–7):**
- `Deps` adds `Img *img.Store` (main.go: `img.NewStore(filepath.Join(cache,"img"))`).
- Model: `func (m *Model) art(url string, cols, rows int, crop bool) string` — returns render if ready, else `img.Placeholder` and (once per url) queues a load; queued loads are returned from `Update` as cmds producing `imgLoadedMsg{url string}` (which just triggers a re-render).
  Implementation note: `art` is called from `View`, so it records wanted urls in `m.want`; `Update` (any msg) drains `m.want` into load cmds. Track `m.requested map[string]bool` so each url loads once.
- `var tick = tea.Tick` (tests override in `TestMain` to return nil).
- `func accentFor(hex string) color.Color` — parse `#rrggbb`, fallback to theme accent `#F25D94`; brighten if luminance < 0.35 so it reads on dark backgrounds.
- `type card struct{ URL, Title, Sub, Color string }`; `func (m *Model) posterCard(c card, focused bool) string` — 14 wide: art 14×10, then title (bold, truncated with `…` by display width) and sub (dim). Focused: rounded border in accent + title in accent (card grows to 16×14 with border; unfocused gets a blank 1-cell margin so widths match).
- `func (m *Model) rowStrip(title string, cards []card, cur int, focused bool, w int) string` — header `title ───── ‹ ›` then as many cards as fit in `w` (card slot 16 + 1 gap), window scrolled so `cur` is visible; `‹`/`›` dimmed when nothing more that side.
- `func (m *Model) grid(cards []card, cur int, w, h int) string` + `func gridCols(w int) int` — wrapped rows, scrolled so `cur` row visible.
- `func button(label string, focused bool, accent color.Color) string` — `[ ▶ Play ]` style; focused = filled accent background.
- `func tabs(names []string, cur int) string` — underline under active.
- `type toast struct{ text string; until time.Time }`; Model `m.notify(text string) tea.Cmd` (shows 2s, expiry via `tick`).
- Overlay: `type overlay interface { Update(tea.Msg) (overlay, tea.Cmd); View(w, h int) string; Hints() string }`; Model field `m.modal overlay`; when set it receives all keys, base page is rendered dimmed (`lipgloss.NewStyle().Faint(true)`) and the modal box (rounded border, padding 1 2) is centred via `lipgloss.NewCompositor(lipgloss.NewLayer(base), lipgloss.NewLayer(box).X(x).Y(y).Z(1)).Render()`; toasts drawn top-right as another layer.
- Header: logo, `tabs([Home Search MyList])`, right side `sub · best`, `? help`. Footer: key hints from top screen/modal.
- Too small: `w<80 || h<24` → only `Make the window bigger (80×24)` centred.

- [ ] **Step 1: Failing tests** (`components_test.go`, using test helpers; `TestMain` sets `tick` no-op)
  - `TestPosterCardWidth`: unfocused and focused card: every line `lipgloss.Width == 16`; line count 14.
  - `TestPosterCardWidthWideTitle`: title `"進撃の巨人 The Final Season Part 2 🔥"` → widths still 16, caption ends with `…`.
  - `TestPosterPlaceholderWithoutArt`: `URL:""` → no panic, contains placeholder colour code `48;2;42;42;53`.
  - `TestRowStripScrolls`: 20 cards, w=100 → shows 5 cards; `cur=12` → card 12's title visible, card 0's not; `›` present.
  - `TestGridCols`: `gridCols(80)==4`, `gridCols(160)==9`.
  - `TestOverlayCentred`: Model with a stub modal → view contains modal text and the base header; modal line starts near the middle column.
  - `TestTooSmall`: `WindowSizeMsg{60,20}` → contains `Make the window bigger`; then `{100,40}` → contains `Home` and `My List` (header tabs back).
  - `TestAccentFor`: `"#bbf1a1"` → same colour; `""` → theme accent; `"#101010"` → brightened (luminance ≥ 0.35).
- [ ] **Step 2:** FAIL → **Step 3:** implement (existing v1 screens keep compiling; adapt their header use) → **Step 4:** `go test ./internal/ui/` PASS (update v1 assertions only where header text changed, e.g. `Library`→`My List`) + vet ×3.
- [ ] **Step 5:** Commit `feat(ui): theme, components, overlays, image plumbing`.

### Task 4: Home — hero + poster rows

**Files:** Rewrite `internal/ui/home.go`; Test `internal/ui/home_test.go` (move v1 home tests here and adapt)

**Interfaces:** Consumes Task 3 components, `AL.Trending`, `AL.Popular(CurrentSeason(now))`, library lists. Produces nothing new.
- Rows in order: Continue watching (`ep N/T` sub), My List (watch later), Trending now (`★ 8.2`), Popular this season. Empty rows are skipped entirely (Continue watching empty → hint line `Nothing in progress — pick something below`). AniList failure → row replaced by `offline — your lists still work`.
- Focus: `row, col`; ↑↓ change row (skipping empty), ←→ col (clamped). Hero = focused item: AniList media if known (from trending/popular data, or `AL.Get` lazily for library-only items via a cmd), else library title.
- Hero: cover 24×17 left; right: title in accent (`Color`), romaji dim, meta line, synopsis wrapped to 3 lines, buttons `▶ Resume ep N` (Continue watching) or `▶ Play ep 1`, and `+ My List` / `✓ In My List`. Hero height fixed 17 so rows don't jump.
- Keys: Enter = Continue watching → `playMsg`; others → `openShowMsg`. `o` always opens show. `w` toggle My List + toast `Added to My List` / `Removed from My List`. Calls `SetArt` whenever media is known for a library show.
- Body scroll: if hero + rows exceed height, show hero + as many rows as fit starting so the focused row is visible.

- [ ] **Step 1: Failing tests**
  - `TestHomeRowsAndHero`: trending fixture (with coverImage color) → view contains `Trending now`, `Popular this season`, hero title `Trendy Show`, `▶ Play ep 1`.
  - `TestHomeSkipsEmptyRows`: empty library → no `My List` row header; `down` from Trending goes to Popular, not to an empty row.
  - `TestHomeContinueWatchingPlays`: library show watched ep 3 → hero shows `▶ Resume ep 4`; Enter emits play (fake player records `#4`).
  - `TestHomeWatchLaterToast`: `w` on trending item → `InWatchLater(5)` and view contains `Added to My List`.
  - `TestHomeOffline`: AniList server 500 → view contains `offline — your lists still work`.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** PASS + vet ×3. **Step 5:** Commit `feat(ui): streaming-style home`.

### Task 5: Show page — banner, cover, synopsis, episodes

**Files:** Rewrite `internal/ui/show.go`; Test `internal/ui/show_test.go` (move/adapt v1 show tests)

**Interfaces:** Consumes Task 2 fields, Task 3 components. Keeps v1 key behaviour (`w`, `d` clears match, `r` re-match, `p` next clamped, Enter plays focused ep).
- Layout top→bottom: banner (full width × 6, crop) if `BannerImage` else nothing; then cover 28×20 left | right column: title (accent), romaji, meta line (★ · genres · status · `N eps` · `sub|dub` · `✓ In My List`), `Next: ep N in 3d 4h` when `NextAiringEpisode` set, synopsis in a `viewport` (height to fill beside the cover minus buttons), buttons `▶ Play ep N` `+ My List` `Sub/Dub` `Re-match`.
- Below: `Episodes` list: `✓  1  The Journey's End`, `▶  2  It Didn't Have to Be Magic...` (next), `   3  Killing Magic`; titles via `EpisodeTitle`, fallback `Episode N`. Count = existing `episodes()` logic. Focus moves with ↑↓ in the list; `J/K` (shift) scroll synopsis.
- Focus zones: Tab inside the page is taken by global nav, so buttons are reached by key letters only (p play, w list, d sub/dub, r re-match) and shown with the letter underlined; ↑↓/Enter operate the episode list.
- Calls `SetArt` on load when the show exists in the library.

- [ ] **Step 1: Failing tests**
  - `TestShowLayout`: fixture with banner, 3 streamingEpisodes → contains `Frieren: Beyond Journey's End`, `★ 9.0`, `The Journey's End`, `Killing Magic`, `▶ Play ep 1`.
  - `TestShowWatchedMarks`: watched 1–2 → line with `The Journey's End` contains `✓`; line for ep 3 has `▶`.
  - `TestEpisodesWithoutTitles`: no streamingEpisodes, episodes 0, watched up to 2 → shows `Episode 3`, not `Episode 4`.
  - `TestNextAiring`: `NextAiringEpisode{Episode:5, AiringAt: now+3d4h}` → contains `Next: ep 5 in 3d 4h`.
  - Moved v1 tests still pass: watch later, re-match clears, dub clears match, completed show plays last ep.
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** PASS + vet ×3. **Step 5:** Commit `feat(ui): show page with banner and episode titles`.

### Task 6: Search grid + My List page

**Files:** Rewrite `internal/ui/search.go`, replace `internal/ui/libraryview.go` with `internal/ui/mylist.go`; Tests `internal/ui/search_test.go`, `internal/ui/mylist_test.go`

- Search: input on top (bubbles textinput, blink off), Enter searches, results as `grid` of posters (sub = `★ 8.2 · 2023`); ↓ from input enters grid, ↑ on first grid row returns to input; arrows move in grid; Enter opens; `w` toggles My List + toast.
- My List: `tabs(Watching, Watch later, Completed, History)`; `[` / `]` switch tabs (←→ move inside the grid; 1–3 are global nav). Grids use library `Cover`/`Color`; History = list rows with 6×4 thumb, `title · ep N · 2h ago`.

- [ ] **Step 1: Failing tests**
  - `TestSearchGrid`: type `frieren`, Enter → grid contains `Frieren: Beyond…` (truncated caption ok — assert `Frieren`) and `★ 9.0`; Enter → show page (`Killing Magic` from show fixture).
  - `TestSearchTypingIgnoresShortcuts` (v1, keep).
  - `TestMyListTabs`: completed + in-progress shows → `]` `]` shows completed title; `]` shows `ep 3 ·`.
  - `TestMyListEnterOpensShow` (v1 adapted).
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** PASS + vet ×3. **Step 5:** Commit `feat(ui): search grid and My List`.

### Task 7: Overlays — picker, now playing, help, settings, toasts

**Files:** Modify `internal/ui/play.go`; Create `internal/ui/dialogs.go`; Test: adapt `internal/ui/play_test.go`, add `internal/ui/dialogs_test.go`

- Picker becomes a modal (`overlay`) titled `Which one is it?`; finding becomes modal `Finding <title>…` with spinner frame (cancel with esc, keep v1 pending-cancel logic). Now Playing modal: cover 14×10 + `Playing <title>` / `Episode N · <ep title>` / `Close mpv to come back`; locked (only ctrl+c). Errors → modal with esc to close.
- Help modal `?`: two-column key table for the current page + globals.
- Settings modal `s`: two rows `Default audio  ‹ sub | dub ›`, `Quality  ‹ best | 1080p | 720p | 480p ›`; ↑↓ choose row, ←→ change, saved immediately; esc closes.
- Toasts from Task 3 used for: added/removed My List, match saved (`Matched: <ani-cli title>`), save errors (replace `m.status` footer line).

- [ ] **Step 1: Failing tests**
  - v1 play tests adapted (strings `Which one is it?`, `No match found`, `ani-cli -U`, `Playback failed` still asserted; progress/match assertions unchanged).
  - `TestSettingsQuality`: `s`, `down`, `right` → `Settings.Quality == "1080p"` and saved to disk (reload library).
  - `TestHelpOverlay`: `?` → contains `re-match` and `My List`; esc closes.
  - `TestNowPlayingLocked`: during play (use a fake player whose cmd blocks until a channel closes is overkill — instead assert the modal state right after `Update(playMsg)` with saved match, before running the cmd): view contains `Close mpv to come back`; `q` does not quit (returned cmd is nil or not `tea.Quit`).
- [ ] **Step 2:** FAIL → **Step 3:** implement → **Step 4:** `go test ./...` PASS + vet ×3. **Step 5:** Commit `feat(ui): dialogs, settings, toasts`.

### Task 8: Visual check, README, cross-builds

**Files:** Create `internal/ui/snapshot_test.go` (build tag `snapshot`); Modify `README.md`

- [ ] **Step 1:** Snapshot test (`go test -tags snapshot -run Snapshot ./internal/ui/`) renders Home, Show, Search, My List and the picker at 120×40 and 80×24 into `.superpowers/snapshots/*.ans` (ANSI kept) and `*.txt` (ANSI stripped). Review the `.txt` files: no line wider than the terminal, no wrapped/garbled card rows, hero and rows aligned. Fix any layout bug found with a regular unit test first (RED→GREEN).
- [ ] **Step 2:** README: new screenshots section placeholder text, keys table (`? help`, `s settings`, `[ ]` tabs, `w My List`, `p r d`), note on half-block covers and truecolor terminals.
- [ ] **Step 3:** `go test ./...`, vet ×3, `GOOS=windows/darwin(arm64)/linux go build -o /dev/null .` all succeed.
- [ ] **Step 4:** Commit `docs: readme for new ui; snapshot check`.
