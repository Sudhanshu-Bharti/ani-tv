# ani-tv installer for Windows.
#   irm https://raw.githubusercontent.com/Sudhanshu-Bharti/ani-tv/main/install.ps1 | iex
# Installs Scoop if needed, then ani-tv with git, ani-cli, mpv and Syncplay (watch parties). Run it again to update.
$ErrorActionPreference = 'Stop'

if (-not (Get-Command scoop -ErrorAction SilentlyContinue)) {
    Write-Host 'Installing Scoop (https://scoop.sh), the package manager ani-tv uses...' -ForegroundColor Cyan
    Set-ExecutionPolicy -ExecutionPolicy RemoteSigned -Scope CurrentUser -Force
    Invoke-RestMethod -Uri 'https://get.scoop.sh' | Invoke-Expression
}

# Buckets are git repositories, so git comes first.
if (-not (Get-Command git -ErrorAction SilentlyContinue)) { scoop install git }

$buckets = @(scoop bucket list | ForEach-Object { $_.Name })
if ($buckets -notcontains 'extras') { scoop bucket add extras }
if ($buckets -notcontains 'ani-tv') { scoop bucket add ani-tv https://github.com/Sudhanshu-Bharti/homebrew-ani-tv }

# Refresh the package lists, or Scoop may think an old version is the latest.
scoop update

# Windows can't replace a running program.
Get-Process ani-tv -ErrorAction SilentlyContinue | Stop-Process -Force -ErrorAction SilentlyContinue

$root = if ($env:SCOOP) { $env:SCOOP } else { Join-Path $env:USERPROFILE 'scoop' }
if (Test-Path (Join-Path $root 'apps\ani-tv\current')) {
    scoop update ani-tv
} else {
    scoop install ani-tv/ani-tv
}

# Scoop installs dependencies only on first install, so add Syncplay for people updating.
if (-not (Test-Path (Join-Path $root 'apps\syncplay\current'))) { scoop install extras/syncplay }

Write-Host ''
Write-Host 'Done! Open a new terminal and type:  ani-tv' -ForegroundColor Green
