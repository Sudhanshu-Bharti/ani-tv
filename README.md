# ani-tv

A full-screen terminal app for watching anime that feels like a streaming site.
You browse with the keyboard instead of typing commands, there are no accounts,
and your history stays on your machine.

- **ani-cli** finds and plays the episodes in **mpv**.
- **AniList** supplies descriptions, scores, genres and trending lists. It's public,
  so there's no login or API key.
- Built with [Bubble Tea](https://github.com/charmbracelet/bubbletea),
  [Bubbles](https://github.com/charmbracelet/bubbles) and
  [Lip Gloss](https://github.com/charmbracelet/lipgloss).

## Requirements

You need ani-cli **5.2.1 or newer** (`ani-cli -U` updates it) and the regular
**mpv** player. ani-tv waits for mpv to close so it knows an episode is done, and
that only works with the regular mpv player.

| OS      | Install |
|---------|---------|
| Windows | [Git for Windows](https://git-scm.com), then `scoop install ani-cli mpv` |
| macOS   | `brew install ani-cli mpv` (ani-tv always uses mpv, even if IINA is installed) |
| Linux   | ani-cli and mpv from your package manager; see the [ani-cli install guide](https://github.com/pystardust/ani-cli#install). Don't use Flatpak mpv |

If something is missing, ani-tv opens a setup screen with the install command for your OS.

## Build and run

```sh
go build .      # needs Go 1.26+
./ani-tv        # ani-tv.exe on Windows
```

## Keys

| Key | Action |
|-----|--------|
| `Tab` / `1` `2` `3` | Home / Search / Library |
| `↑↓` or `j k` | Move |
| `Enter` | Play (Continue watching) or open a show |
| `o` | Open the show page from Home |
| `/` | Search |
| `w` | Add to or remove from Watch later |
| `p` | Play the next episode (show page) |
| `d` | Switch sub/dub for this show |
| `r` | Re-match: use it when the wrong show plays |
| `←→` | Pick an episode (show page) or switch tabs (Library) |
| `Esc` | Back |
| `q` | Quit |

## How it plays the right show

AniList and ani-cli often name the same show differently, for example
"Frieren: Beyond Journey's End" and "Sousou no Frieren". The first time you play
a show, ani-tv searches ani-cli and picks the result that matches the title and
season. If it isn't sure, it asks you. It remembers the choice, so later episodes
start straight away. If the wrong show ever plays, press `r` on the show page.

An episode counts as watched when you close mpv.

## Where your data lives

| | Windows | macOS | Linux |
|-|---------|-------|-------|
| Library (`library.json`) | `%AppData%\ani-tv` | `~/Library/Application Support/ani-tv` | `~/.config/ani-tv` |
| Cache | `%LocalAppData%\ani-tv` | `~/Library/Caches/ani-tv` | `~/.cache/ani-tv` |

If `library.json` is damaged, ani-tv keeps it as `library.json.bad` and starts with an empty library.

## Development

```sh
go test ./...                                    # unit tests
go test -tags integration ./internal/anicli/     # live ani-cli search (needs network)
```
