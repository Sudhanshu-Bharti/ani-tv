# ani-tv

Watch anime from your terminal, with a streaming-site layout: cover art, rows of
shows, a details page for every series, and a list that remembers where you
stopped. No account, no ads, and your history stays on your computer.

![ani-tv in action: Home, a show's page with episodes, search, browse by genre, and My List](docs/screenshots/demo.svg)

ani-tv is a front end. [ani-cli](https://github.com/pystardust/ani-cli) finds the
episodes and [mpv](https://mpv.io) plays them; show details, scores and trending
lists come from [AniList](https://anilist.co), which needs no login.

## Install

**Windows**: open PowerShell and paste:

```powershell
irm https://raw.githubusercontent.com/Sudhanshu-Bharti/ani-tv/main/install.ps1 | iex
```

**macOS and Linux**: open a terminal and paste:

```sh
curl -fsSL https://raw.githubusercontent.com/Sudhanshu-Bharti/ani-tv/main/install.sh | sh
```

Then type `ani-tv` to start. On Windows the installer sets up [Scoop](https://scoop.sh) if
needed, plus ani-cli, mpv and Syncplay. On macOS and Linux it uses [Homebrew](https://brew.sh) when you
have it (which also installs ani-cli, mpv and, on macOS, Syncplay); otherwise it puts ani-tv in `~/.local/bin` and
tells you what else to install.

**Updating:** ani-tv tells you when a new version is out. Press `U` to see the command, or
run the same installer again.

<details>
<summary><b>Install with Scoop or Homebrew yourself</b></summary>

```powershell
scoop bucket add extras
scoop bucket add ani-tv https://github.com/Sudhanshu-Bharti/homebrew-ani-tv
scoop install ani-tv/ani-tv
```

```sh
brew install Sudhanshu-Bharti/ani-tv/ani-tv
```

To update, close ani-tv, then run `scoop update; scoop update ani-tv` or
`brew update && brew upgrade ani-tv`. (`scoop update` on its own refreshes the package
list; without it Scoop may say you already have the latest version.)

</details>

<details>
<summary><b>Manual download</b></summary>

Download the file for your computer from the
[Releases page](https://github.com/Sudhanshu-Bharti/ani-tv/releases) and unpack it.

| Your computer | File |
|---------------|------|
| Windows PC | `ani-tv_<version>_windows_x64.zip` |
| Windows on ARM (Snapdragon laptops) | `ani-tv_<version>_windows_arm64.zip` |
| Mac with Apple silicon (M1 and later) | `ani-tv_<version>_macos_apple-silicon.tar.gz` |
| Intel Mac | `ani-tv_<version>_macos_intel.tar.gz` |
| Linux | `ani-tv_<version>_linux_x86_64.tar.gz` |
| Linux on ARM (Raspberry Pi 4/5) | `ani-tv_<version>_linux_arm64.tar.gz` |

You also need ani-cli 5.2.1 or newer and mpv, plus [Syncplay](https://syncplay.pl) for watch parties:

| | |
|-|-|
| Windows | `scoop bucket add extras; scoop install git ani-cli mpv syncplay` |
| macOS | `brew install ani-cli mpv && brew install --cask syncplay` (use mpv itself, not IINA) |
| Linux | your package manager; see the [ani-cli install guide](https://github.com/pystardust/ani-cli#install). Avoid the Flatpak mpv |

If either is missing, ani-tv tells you what to run and can copy the command for you.

ani-tv isn't code-signed yet, so the first launch may show a warning:

- **macOS** says Apple could not verify it. Run `xattr -d com.apple.quarantine ./ani-tv`
  in the unpacked folder, or click **Open Anyway** in System Settings → Privacy & Security.
- **Windows** may say "Windows protected your PC". Click **More info**, then **Run anyway**.

</details>

## A quick look

Every show has a details page with its banner, story, episode titles and how far
you've got. Press `p` to play the next episode, or `g` to jump to any episode number.

![Details page for Frieren with banner, synopsis, buttons and episode list](docs/screenshots/details.svg)

Search shows results as posters. Click one, or move to it and press Enter.

![Search results for Attack on Titan as a grid of posters](docs/screenshots/search.svg)

My List keeps what you're watching, what you saved for later, what you finished,
and your history.

![My List showing six shows in progress with progress bars](docs/screenshots/mylist.svg)

## Using it

The mouse works: click tabs, posters, buttons and episodes, and scroll to move
around (Shift+scroll moves a row sideways). Click outside a window to close it.

If you prefer the keyboard:

| Key | What it does |
|-----|--------------|
| `←→↑↓` or `h j k l` | Move around |
| `Enter` | Watch (in Continue watching) or open a show's details |
| `Tab`, `1` `2` `3` | Home, Search, My List |
| `/` | Search |
| `w` | Add to or remove from My List |
| `p` | Play the next episode (details page) |
| `P` | Start a watch party on the chosen episode (needs Syncplay) |
| `J` | Join a watch party: paste the invite (Home) |
| `g` | Go to an episode number (details page) |
| `D` | Download the selected episode to watch offline (details page) |
| `d` | Switch between Japanese audio with subtitles and English dub |
| `r` | The wrong show played: pick the right one next time |
| `g` / `y` | Browse by genre / season (Search, after leaving the text box) |
| `u` | Update ani-cli and try again (when a show won't play) |
| `f` | Filter My List by name |
| `s` | Settings: audio, video quality, high contrast, skip intros |
| `U` | How to update, when a new version is out |
| `?` | Show every key |
| `Ctrl+K` or `:` | Commands: type what you want to do, or a show to jump to it |
| `Esc` | Back |
| `q` | Quit |

An episode counts as watched when you close the player.

## Good to know

**Sharp covers.** Covers show as real images in Windows Terminal, WezTerm, iTerm2,
foot and mlterm (Sixel), and in kitty and Ghostty (the Kitty image protocol). Other
terminals, and tmux, draw them with block characters, which looks more like pixel art.
Set `ANI_TV_IMAGES` to `sixel`, `kitty` or `blocks` to choose. The window needs to be
at least 80×24.

**Watching a show.** When an episode ends, "Up next" offers the next one with a
10-second countdown: press Enter to start it now or Esc to stop. Shows you follow get
a "● New ep" badge when an episode you haven't seen came out in the last week.
Rewatching an old episode doesn't move your place back.

**Downloads.** Press `D` on a show's page to save an episode for offline watching. It
downloads in the background to `Videos/ani-tv/<show>/` (`Movies/ani-tv` on macOS), gets
a ⤓ in the episode list, and from then on plays from the file, even without internet.
Downloads need `yt-dlp` or `ffmpeg` (`scoop install yt-dlp` / `brew install yt-dlp`).

**Skipping intros.** If `ani-skip` is installed, Settings shows a "Skip intros" switch.

**AniList.** Already track your anime on AniList? In Settings, choose AniList and press →
to link your account. After each episode ani-tv updates your progress there, and marks the
show completed after the last one. It never moves your progress backwards. Linking is
optional; the sign-in token stays on your computer in `anilist.json`, next to your library.

**Discord status.** Turn on "Discord status" in Settings and your Discord profile shows "Watching" with the show, episode and cover while mpv is open. It talks to the Discord app on your computer, and the status clears when mpv closes.

**Watch parties.** Pick an episode and press `P` (the installer sets up [Syncplay](https://syncplay.pl), which does the syncing). ani-tv copies an invite like `ani-tv join anitv-154587-20-x7k2`; friends run it, or press `J` on Home and paste it, and their ani-tv plays the same episode, kept in sync with yours: pause, seek and chat (press enter in mpv) are shared. Friends without ani-tv can join that room in Syncplay on `syncplay.pl:8999`. Everyone streams their own copy, so a few seconds of drift at the start is normal while Syncplay lines you up.

**When a show won't play.** ani-cli's video source changes often. The error message
offers `u` to update ani-cli and try again, without leaving the app.

**Picking up where you left off.** Close mpv partway through an episode and ani-tv
remembers the spot: Home shows "▶ Resume ep 4 · 13:20 left" and playback starts just
before where you stopped. An episode counts as watched once you're past 90% of it
or into the last 90 seconds. This needs an mpv with Lua scripting, which the usual
builds include; without it, closing mpv marks the episode as watched.

**Finding the right show.** AniList and ani-cli often name a show differently
("Frieren: Beyond Journey's End" vs "Sousou no Frieren"). The first time you play
something, ani-tv picks the closest match by title and season and asks you when it
isn't sure. It remembers your answer.

**Watching in VLC.** If VLC is installed, Settings has a "Video player" switch (with only
VLC installed, ani-tv uses it without asking). VLC can't report where you stopped, so
closing it marks the episode as watched and there's no resume. Skipping intros and watch
parties still use mpv.

**Accessibility.** Settings has a high-contrast mode. `NO_COLOR=1` turns colours
off; the selected item stays marked without them.

**Your data.** Your list and history are a file on your computer. The only network
traffic is to AniList for show info and to the sites ani-cli streams from.

| | Windows | macOS | Linux |
|-|---------|-------|-------|
| Library (`library.json`) | `%AppData%\ani-tv` | `~/Library/Application Support/ani-tv` | `~/.config/ani-tv` |
| Cache | `%LocalAppData%\ani-tv` | `~/Library/Caches/ani-tv` | `~/.cache/ani-tv` |

If `library.json` gets damaged, ani-tv saves it as `library.json.bad` and starts fresh.

## In your browser

The same shows, in a web app you run yourself, for your computer and any phone on the same
Wi-Fi. It isn't part of the installer yet: you need this repository, [Node.js](https://nodejs.org)
20.11 or newer and [Go](https://go.dev/dl).

```sh
node web/start.mjs
```

The first run builds it, which takes a few minutes. After that it opens in seconds and prints
the address for your phone, where your browser's *Add to Home Screen* gives it an icon. Anyone
on the same network can open that address while it runs. Windows may ask whether to let Node.js
through the firewall; your phone needs that on private networks.

Your list stays in each browser. To have the same one everywhere, open **My list** and link
[AniList](https://anilist.co): it keeps your shows and the episode you're on, though not the
minute. Episodes only ever move forward there, as with the terminal app.

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md)
for how to build, test and cut a release.

## License and disclaimer

MIT, see [LICENSE](LICENSE).

The web app uses two components from [OpenSourceUI](https://opensourceui.in), in
`web/app/components/opensourceui/`. They are © Bidyut Kundu, free for personal and
non-commercial use with credit, and not covered by the MIT license. Its icons, in
`web/app/components/typicon.tsx`, are from [Typicons](https://github.com/stephenhutchings/typicons.font) by
Stephen Hutchings, [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), with
the arrows moved slightly.

ani-tv doesn't host, store or distribute any video. It's an interface over ani-cli,
which finds streams on third-party sites; whether watching them is legal depends on
where you live. Show information and cover art come from AniList and belong to
their respective owners.
