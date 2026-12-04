# ani-tv UI overhaul — design

## Intent

The first version works but looks like a list of text. The user wants it to feel like a
streaming website (Crunchyroll/Netflix) living in the terminal: cover art, a featured show,
rows of posters, a proper show page. Chosen layout: **A — streaming-site style** (hero + poster rows).

Playback stays as is: ani-cli + mpv in its own window. Packaging/one-step install is a separate,
later project.

## Goals

- Cover art everywhere a show appears, drawn with half-block characters (`▀`, fg = top pixel,
  bg = bottom pixel) so it works in every truecolor terminal and inside Bubble Tea's renderer.
- **Home:** hero for the focused show (large cover, title, score, genres, 3-line synopsis,
  buttons `▶ Play/Resume ep N` and `+ My List`), then horizontal poster rows:
  Continue watching · My List · Trending now · Popular this season.
  ↑↓ moves between rows, ←→ within a row (row scrolls), the hero follows focus.
- **Show page:** full-width banner strip (AniList `bannerImage`) at top; large cover left;
  right: title, romaji, meta line (★ score · genres · status · eps · sub/dub), next-episode
  countdown when airing, scrollable synopsis (bubbles `viewport`), action buttons.
  Below: episode list with titles from AniList `streamingEpisodes` ("Episode 1 - The Journey's End"),
  ✓ on watched, ▶ on next.
- **Search:** input at top; results as a poster grid that wraps to the width.
- **My List page** (replaces "Library"): tabs Watching · Watch later · Completed as poster grids;
  History as a list with small covers.
- **Overlays** using Lip Gloss v2 layers (drawn over the page, page dimmed behind):
  "Which one is it?" picker dialog, Now Playing card (cover + "Playing ep N — close mpv to return"),
  help (`?`) listing all keys, settings dialog, toasts ("Added to My List") that fade after 2s.
- **Settings dialog** (`s`): default sub/dub, quality (best/1080p/720p/480p). Fixes the earlier
  "no in-app setting" gap.
- Per-show accent colour from AniList `coverImage.color` for the hero title, focused-card border
  and buttons — each show tints the page like streaming sites do.
- Loading states: grey placeholder posters + bubbles `spinner`; nothing jumps when images arrive.
- Responsive: posters per row from terminal width; below 80×24 show "Make the window bigger".

## Non-goals

- Sharp images (Kitty/Sixel/iTerm protocols). They write around Bubble Tea's renderer and break
  in tmux. Possible later via detection; half-blocks first.
- Mouse support (click/scroll). Keyboard only in this pass.
- Video inside the terminal (user accepted mpv window).
- Packaging (next project).

## Anti-goals

- Layout that breaks or garbles at common sizes (80×24 up to full-screen 4K terminals).
- UI freezing while covers download. All network/image work is async.
- Hammering AniList: covers and banners are cached on disk forever; AniList rate limit respected.

## Constraints

- Keep everything from v1 that works: library.json format, ani-cli driver, matcher, play flow,
  cross-platform (Windows/macOS/Linux), Charm v2 libs only (plus stdlib).
- Truecolor escape codes for images; Bubble Tea v2 downsamples on 256-colour terminals
  (macOS Terminal.app), so covers degrade gracefully there.
- Images: decode JPEG/PNG with stdlib; resize with a simple box filter (no new dependency).

## Approaches (images)

- **Half-blocks (chosen).** Universal, plays well with Bubble Tea, ~2 pixels per cell. Posters look
  like pixel art at small sizes, good at hero size.
- Kitty/Sixel protocols: sharp but bypass the renderer, fail on Windows Terminal (Kitty) or tmux;
  rejected for now.
- ASCII art: ugly, rejected.

## Sizes (terminal cells)

- Row poster: 14 wide × 10 tall (≈ 2:3) + 2 lines caption (title truncated, "ep 13/28" or "★ 8.2").
- Hero cover: 24 × 17. Show-page cover: 28 × 20. Banner: full width × 6 rows (cropped centre).
- History thumbnail: 6 × 4.

## Data changes

- AniList query adds: `coverImage{large extraLarge color} bannerImage nextAiringEpisode{episode airingAt}
  streamingEpisodes{title}`; new list `Popular this season` (current season/year, POPULARITY_DESC).
- Library stores cover URL + colour per show so My List / Continue watching render offline.
- Image cache: `UserCacheDir/ani-tv/img/<sha>.jpg` (raw) — renders are memoised in memory per size.

## Left to the builder

- Exact colours beyond accent, spacing, border styles, toast timing.
- How rows scroll (keep focus in view), skeleton look.
- Tests: half-block renderer (known 2×2 image → exact cells), grid/row layout maths, screen
  smoke tests asserting key strings; existing tests keep passing.

## Addendum (2026-12-04): sharp covers with Sixel

The user found half-block covers too blocky and asked for sharp images on Home, Search, My List (and
everywhere covers appear). A spike on Windows Terminal confirmed Sixel works; the remaining defect was a
black flicker on every key press.

Cause: Bubble Tea's renderer rewrites each changed line from its first to its last changed cell, erasing
any Sixel image in that span; images were then repainted 40 ms later.

Design:
- **Mode:** `ANI_TV_IMAGES=sixel|blocks` overrides; auto = Sixel on Windows Terminal (`WT_SESSION`),
  WezTerm, iTerm2, foot, mlterm; never inside tmux; half-blocks otherwise.
- **Cell size:** query `CSI 16 t` at start; Bubble Tea forwards `uv.CellSizeEvent`; default 10×20 until it
  arrives; encoded images are cached per (url, size).
- **Placeholders:** an image area is filled with non-blank invisible cells (NBSP, top-left U+2800 marker)
  so the renderer never "clears" across it and the app can find where each image landed in the frame.
- **No-erase layout:** focus must not change lines that hold images — poster focus shows on the top/bottom
  frame line and caption only; History's ▸ marker sits right of the thumbnail.
- **Precise repaint:** the app diffs the previous and new frame cell-by-cell the same way the renderer
  does (first..last changed cell per line); only images that are new, moved, or overlapped by a changed
  span are repainted, ~25 ms after the frame. Nothing else is touched → no flicker on normal navigation.
- Images are skipped while a dialog is open (dialogs keep half-blocks) and while a toast covers them.
- Kitty graphics protocol (kitty, Ghostty) is out of scope for now; those terminals keep half-blocks.
