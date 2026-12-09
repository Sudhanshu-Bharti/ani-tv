# Contributing to ani-tv

Thanks for wanting to help. Small, focused pull requests get merged fastest; for
anything bigger, open an issue first so we can agree on the approach.

## Reporting a bug

Please include:

- `ani-tv --version`, and `ani-cli -V`
- your OS and terminal (Windows Terminal, iTerm2, kitty, inside tmux or not)
- what you did, what you expected, and what happened
- a screenshot if it's visual

If a show plays the wrong series, say which one and what ani-cli calls it.

## Building

You need Go 1.26 or newer, plus ani-cli and mpv to actually play anything.

```sh
git clone https://github.com/Sudhanshu-Bharti/ani-tv
cd ani-tv
go build .
./ani-tv          # .\ani-tv.exe on Windows
```

## Tests

```sh
go test ./...                                    # everything offline
go test -tags integration ./internal/anicli/     # real ani-cli search, needs network
```

CI runs the tests and a full GoReleaser snapshot build on every push to `main`.

## Where things are

| Path | What it does |
|------|--------------|
| `main.go` | Wires everything together, `--version` |
| `internal/ui` | Bubble Tea screens: Home, Search, My List, details page, dialogs |
| `internal/ui/graphics.go` | Sixel covers drawn on top of the text frame |
| `internal/anilist` | AniList GraphQL client with an on-disk cache |
| `internal/anicli` | Runs ani-cli to search and to play through mpv |
| `internal/match` | Picks the ani-cli result that matches an AniList show |
| `internal/library` | `library.json`: progress, My List, history, settings |
| `internal/img` | Downloads and caches covers, half-block rendering |

### One rule for UI changes

Sixel covers are painted over the text after each frame, and the terminal erases
them whenever text on the same line changes. So lines that hold cover art must not
change when focus moves: show focus on the frame or caption lines around a cover,
not on the cover's own lines. `TestFocusKeepsArtLinesIdentical` checks this for
poster cards.

## Code style

- `gofmt` and `go vet` clean.
- Keep the user-facing words plain. Say "English dub", not "dub"; "Wrong show?",
  not "re-match".
- New behaviour gets a test, ideally through `send(...)` in `internal/ui`, which
  drives the real model with fake ani-cli and AniList servers.

## Screenshots

The images in the README are rendered from the app with live AniList data:

```sh
ANI_TV_SHOTS=docs/screenshots go test -run TestScreenshots ./internal/ui
```

## Releasing (maintainers)

Check that episodes still play (miruro blocks GitHub's runners, so this only works locally):

```sh
go test -tags integration -run TestStreamLive ./internal/anicli
```

Then push a version tag. GitHub Actions builds every package with GoReleaser, publishes
the GitHub Release, and updates the Homebrew formula and Scoop manifest in
[homebrew-ani-tv](https://github.com/Sudhanshu-Bharti/homebrew-ani-tv).

```sh
git tag -a v0.2.0 -m "ani-tv v0.2.0"
git push origin v0.2.0
```

That needs the `TAP_GITHUB_TOKEN` repository secret: a token with write access to
`homebrew-ani-tv`.
