#!/bin/sh
# ani-tv installer for macOS and Linux.
#   curl -fsSL https://raw.githubusercontent.com/Sudhanshu-Bharti/ani-tv/main/install.sh | sh
# Uses Homebrew when it's there (it also installs ani-cli and mpv); otherwise puts
# the ani-tv program in ~/.local/bin. Run it again to update.
set -eu

repo="Sudhanshu-Bharti/ani-tv"

if command -v brew >/dev/null 2>&1 && [ -z "${ANI_TV_NO_BREW:-}" ]; then
    echo "Installing with Homebrew..."
    brew update
    if brew list ani-tv >/dev/null 2>&1; then
        brew upgrade ani-tv || true # already the newest version is fine
    else
        brew install "$repo/ani-tv"
    fi
    # Syncplay (watch parties) is a cask, which a formula can't depend on.
    if [ "$(uname -s)" = Darwin ] && ! brew list --cask syncplay >/dev/null 2>&1; then
        brew install --cask syncplay || echo "Couldn't install Syncplay; watch parties need it: brew install --cask syncplay"
    fi
    echo
    echo "Done! Type:  ani-tv"
    exit 0
fi

os="${ANI_TV_OS:-$(uname -s)}"
arch="${ANI_TV_ARCH:-$(uname -m)}"
case "$os-$arch" in
    Linux-x86_64 | Linux-amd64) file=linux_x86_64 ;;
    Linux-aarch64 | Linux-arm64) file=linux_arm64 ;;
    Darwin-arm64) file=macos_apple-silicon ;;
    Darwin-x86_64) file=macos_intel ;;
    *)
        echo "Sorry, there's no ani-tv download for $os on $arch." >&2
        exit 1
        ;;
esac

tag=$(curl -fsSL "https://api.github.com/repos/$repo/releases/latest" |
    sed -n 's/.*"tag_name": *"\([^"]*\)".*/\1/p' | head -n 1)
[ -n "$tag" ] || { echo "Couldn't find the latest release. Check your internet connection." >&2; exit 1; }
url="https://github.com/$repo/releases/download/$tag/ani-tv_${tag#v}_$file.tar.gz"

if [ -n "${ANI_TV_DRY_RUN:-}" ]; then
    echo "$url"
    exit 0
fi

bin="${ANI_TV_BIN_DIR:-$HOME/.local/bin}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
echo "Downloading ani-tv $tag..."
curl -fsSL "$url" | tar -xz -C "$tmp"
mkdir -p "$bin"
mv "$tmp/ani-tv" "$bin/ani-tv"
chmod +x "$bin/ani-tv"
echo "Installed ani-tv $tag to $bin/ani-tv"

case ":$PATH:" in
    *":$bin:"*) ;;
    *) echo "Add $bin to your PATH to run it from anywhere, e.g.:  export PATH=\"$bin:\$PATH\"" ;;
esac

missing=""
command -v ani-cli >/dev/null 2>&1 || missing="$missing ani-cli"
command -v mpv >/dev/null 2>&1 || missing="$missing mpv"
command -v syncplay >/dev/null 2>&1 || missing="$missing syncplay"
if [ -n "$missing" ]; then
    echo
    echo "ani-tv also needs:$missing"
    echo "Install them with your package manager (native mpv, not Flatpak). Syncplay is only for watch parties."
    echo "See https://github.com/pystardust/ani-cli#install"
fi
echo
echo "Done! Type:  ani-tv"
