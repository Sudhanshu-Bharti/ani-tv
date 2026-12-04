# ani-tv — design

## Intent

A full-screen terminal app that feels like a streaming website: open it and you are one keypress
from watching. No commands to remember, no accounts, no sign-up. Everything personal (history,
watch later, progress) lives on this machine.

ani-cli does the finding and playing of video. AniList supplies everything you look at
(descriptions, scores, genres, trending lists).

## Goals

- Home screen that is "ready to watch": **Continue watching** first, then **Watch later**, then
  **Trending this season**.
- Search, show page (description, score, genres, episode list), play any episode.
- Local lists: Continue watching (automatic), Watch later (manual), Completed (automatic),
  History (log of what you played, newest first).
- Playing the right show reliably, even when AniList and ani-cli name it differently.
- Built in Go with Charm libraries: Bubble Tea, Bubbles, Lip Gloss.

## Non-goals (v1)

- Accounts, login, cloud sync, AniList list sync (no OAuth, no redirect URL).
- Cover images rendered in the terminal (sixel/kitty). Text-only cards in v1.
- Downloads, syncplay, VLC, skip-intro, multiple episodes queued at once.
- Re-implementing ani-cli's scraping. If ani-cli breaks, `ani-cli -U` fixes it, not us.

## Anti-goals

- Typing ani-cli style commands or flags to do anything.
- Ever showing ani-cli's own fzf/rofi menus.
- Silently playing the wrong show or season.

## Constraints (verified 2026-12-04)

- **Cross-platform: Windows, macOS, Linux.** One codebase; OS-specific code only where noted.
- Needs ani-cli **≥ 5.2.1** (4.10.0 was blocked by its source) and native **mpv** on every OS.
  The app checks for `ani-cli` and `mpv` at startup and shows a setup screen with the install
  command for the current OS: Windows `scoop install ani-cli mpv`, macOS `brew install ani-cli mpv`,
  Linux "install ani-cli and mpv with your package manager" + https://github.com/pystardust/ani-cli#install.
- mpv is forced (`ANI_CLI_PLAYER=mpv.exe` on Windows, `mpv` elsewhere) because ani-cli's
  `--exit-after-play` only waits for native mpv — not IINA (macOS default) nor Flatpak mpv.
- ani-cli is a POSIX shell script. Windows: run through Git Bash's `bash.exe` directly (scoop's
  `ani-cli.cmd` re-quotes args; plain `bash` may be WSL). macOS/Linux: run via `sh`.
- Data dirs come from Go's `os.UserConfigDir` / `os.UserCacheDir` (correct per OS).
- Dev machine is Windows 11 (Go 1.26, ani-cli 5.2.1 verified there; mpv not yet installed).
- AniList: `POST https://graphql.anilist.co`, no key, ~90 req/min (can drop to ~30). Verified working.

## Approaches considered

- **A. AniList for UI, `ani-cli -S 1 "<title>"` to play.** Simplest, but the first ani-cli
  result is often a different season or show, and the user can't see or fix it. Rejected.
- **B. AniList for UI, app captures ani-cli's search results and picks/remembers the match.**
  Reliable playback with full website-style browsing. **Chosen.**
- **C. ani-cli for search, AniList only for extra details.** Exact matches, but no
  trending/seasonal home and search limited to ani-cli's titles. Rejected.

## How talking to ani-cli works (verified)

ani-cli uses an external menu (`--rofi`) and reads the menu's choice from the menu's stdout.
The app puts a tiny fake `rofi` script first on `PATH` for the ani-cli child process:

1. **List matches:** run `ani-cli --rofi "<query>"` with `ANI_CLI_PLAYER=debug`, stdin not a tty.
   The fake rofi writes its stdin (numbered result lines, e.g. `2 Frieren: Beyond Journey's End Season 2`)
   to a temp file and prints nothing; ani-cli then exits ("Invalid anime selection"). The app
   parses the temp file. Verified with "frieren": 10 results captured.
2. **Play:** run `ani-cli -S <n> -e <ep> [--dub] -q <quality> --exit-after-play "<query>"`.
   `--exit-after-play` keeps ani-cli attached until mpv closes, so the app knows when an
   episode ended. Verified `-S 1 -e 1` resolves a stream link (with `ANI_CLI_PLAYER=debug`).
3. **Episode count:** comes from the matched result / AniList; episode list grid is 1..N.

The fake-rofi script is written once to the app's cache dir. The query used for matching and
the chosen index `n` are stored together, since `-S n` only means something for that exact query.

## Matching (AniList show → ani-cli result)

- First play of a show: query ani-cli with the AniList romaji title (fallback: English title).
  Score results by normalized title similarity; season numbers must agree.
- If the top match is clearly ahead, use it. Otherwise show a small "Which one is it?" picker
  listing ani-cli's results (the only time ani-cli's results are ever visible).
- Save `{anilist_id → query, index, ani-cli title}` locally; later plays skip matching.
- Show page has a "Wrong show? Re-match" action that clears and reruns this.

## Screens

Top nav bar like a website: `Home  Search  Library`, switch with Tab / 1-3.

```
 ani-tv   [Home]  Search  Library                         sub · 1080p
 ─────────────────────────────────────────────────────────────────────
 Continue watching
 ▸ Frieren: Beyond Journey's End        ep 13 / 28   ▶ Enter to resume
   Dandadan                              ep 4 / 12
 Watch later
   Kaiju No. 8 · Apothecary Diaries S2
 Trending this season
   ...
 ─────────────────────────────────────────────────────────────────────
 ↑↓ move · Enter play/open · w watch later · / search · q quit
```

- **Home:** the three rows above. Enter on Continue watching plays the next episode immediately.
- **Search:** text box (Bubbles textinput) → AniList results list.
- **Show page:** title, score, genres, status, description (wrapped, scrollable), episode grid
  with watched episodes marked, actions: Play next, Watch later toggle, sub/dub toggle, Re-match.
- **Library:** tabs Watching / Watch later / Completed / History.
- **Now playing:** a simple status screen while mpv is open ("Playing Frieren ep 13 — close mpv
  to return"). Esc does nothing destructive here.
- Keys: arrows/hjkl move, Enter select, Esc back, `/` search, `w` watch later, `q` quit.

## Progress rules

- An episode counts as watched when mpv closes after it was played (v1 has no position tracking).
  shortcut: closing mpv early still counts as watched; upgrade by reading mpv's exit position
  via `ANI_CLI_PLAYER_FLAGS` + mpv `--save-position-on-quit` / IPC later.
- Show moves to Completed when its last known episode is watched; stays in Continue watching otherwise.
- Starting to play a show removes it from Watch later.

## Local storage

- `os.UserConfigDir()/ani-tv/library.json`: lists, per-show progress, match records, settings
  (sub/dub default, quality). Written atomically (temp file + rename) so a crash can't corrupt it.
- `os.UserCacheDir()/ani-tv/`: AniList responses (trending: 6h, show details: 7 days), fake rofi script.
- Single JSON file is enough; shortcut: one file rewritten per change, move to SQLite only if it gets slow.

## Errors

- ani-cli/mpv missing → setup screen with install commands.
- ani-cli finds nothing / source blocked → message on the show page suggesting `ani-cli -U`.
- AniList down or rate-limited → serve from cache, show a small "offline" tag; local lists still work.

## Left to the builder

- Package layout, exact Lip Gloss styling/colors, title-similarity algorithm details.
- Tests: matcher scoring and the fake-rofi output parser get unit tests; library.json round-trip test.
