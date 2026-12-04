# ani-tv

A full-screen terminal app for watching anime that feels like a streaming site,
with cover art, a featured show and rows of posters.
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

## Install

The easy way also installs ani-cli and mpv and puts `ani-tv` on your PATH.

**Windows** ([Scoop](https://scoop.sh)):

```powershell
scoop bucket add extras
scoop bucket add ani-tv https://github.com/Sudhanshu-Bharti/homebrew-ani-tv
scoop install ani-tv/ani-tv
```

**macOS and Linux** ([Homebrew](https://brew.sh)):

```sh
brew install Sudhanshu-Bharti/ani-tv/ani-tv
```

Then run `ani-tv`. Update later with `scoop update ani-tv` or `brew upgrade ani-tv`.

### Manual download

Get the archive for your system from the
[Releases page](https://github.com/Sudhanshu-Bharti/ani-tv/releases) and unpack it.
You still need ani-cli and mpv (see Requirements).

| You have | Download |
|----------|----------|
| Windows PC (most) | `ani-tv_<version>_windows_x64.zip` |
| Windows on ARM (e.g. Snapdragon laptops) | `ani-tv_<version>_windows_arm64.zip` |
| Mac with an M1/M2/M3/M4 chip | `ani-tv_<version>_macos_apple-silicon.tar.gz` |
| Older Intel Mac | `ani-tv_<version>_macos_intel.tar.gz` |
| Linux PC | `ani-tv_<version>_linux_x86_64.tar.gz` |
| Linux on ARM (e.g. Raspberry Pi 4/5) | `ani-tv_<version>_linux_arm64.tar.gz` |

**First launch.** ani-tv isn't signed yet, so your OS may warn you once:

- **macOS** blocks it ("Apple could not verify…"). In Terminal, in the unpacked
  folder, run `xattr -d com.apple.quarantine ./ani-tv`, then `./ani-tv`. Or open
  System Settings → Privacy & Security and click **Open Anyway**.
- **Windows** may show "Windows protected your PC" when you double-click it.
  Click **More info → Run anyway**, or start it from a terminal with `.\ani-tv.exe`.

`ani-tv --version` prints the installed version.

### Publishing a release (maintainers)

Push a version tag; GitHub Actions builds every package with GoReleaser, publishes
the GitHub Release and updates the Homebrew formula and Scoop manifest in
[homebrew-ani-tv](https://github.com/Sudhanshu-Bharti/homebrew-ani-tv). That step
needs the `TAP_GITHUB_TOKEN` repository secret: a token that can write to that repo.

```sh
git tag -a v0.1.1 -m "ani-tv v0.1.1" && git push origin v0.1.1
```

## Build and run

```sh
go build .      # needs Go 1.26+
./ani-tv        # ani-tv.exe on Windows
```

## Keys

| Key | Action |
|-----|--------|
| `Tab` / `1` `2` `3` | Home / Search / My List |
| `←→↑↓` or `h j k l` | Move around rows and grids |
| `Enter` | Play (Continue watching) or open a show |
| `o` | Open the show page from Home |
| `/` | Search |
| `w` | Add to or remove from My List |
| `p` | Play the next episode (show page) |
| `d` | Switch sub/dub for this show |
| `r` | Re-match: use it when the wrong show plays |
| `J` / `K` | Scroll the synopsis (show page) |
| `[` `]` | Switch My List tabs |
| `s` | Settings: default sub/dub, quality |
| `?` | All keys |
| `Esc` | Back / close |
| `q` | Quit |

## The screens

- **Home** puts the show you're on at the top, with a large cover, score, genres
  and synopsis. Below it are rows of posters: Continue watching, My List,
  Trending now and Popular this season.
- **Show page** has a banner, the cover, details, a countdown to the next
  episode for airing shows, and an episode list with titles.
- **Search** shows results as a poster grid.
- **My List** has Watching, Watch later, Completed and History.

Covers are sharp images (Sixel) in terminals that support them: Windows
Terminal, WezTerm, iTerm2, foot and mlterm. Everywhere else, including tmux,
kitty, Ghostty and macOS Terminal.app, they're drawn with half-block characters
(`▀`), which look like pixel art. To choose yourself, set `ANI_TV_IMAGES=sixel`
or `ANI_TV_IMAGES=blocks`. The window needs to be at least 80×24.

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
