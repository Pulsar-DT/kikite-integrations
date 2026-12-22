**English** | [简体中文](README.zh-CN.md)

# OBS Studio Now-Playing Sync (`kikite-obs`)

A native, single-binary, cross-platform (**Linux, macOS, Windows**) SSE watcher for **[Kikite](https://github.com/Pulsar-DT/kikite)** written in Go with zero runtime dependencies. It atomically writes current track metadata and album artwork from `/cover` to disk for OBS Studio Text and Image sources.

> **Windows OBS users:** Download `kikite-obs.exe` and run it directly — **no Python, Node.js, or other runtime required**.

## Installation

### Option 1: Prebuilt release binary (recommended)

Grab the newest archive from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or a pinned `kikite-obs/v*` tag on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

- **Linux:** `kikite-obs-<version>-linux-amd64.tar.gz`, `kikite-obs-<version>-linux-arm64.tar.gz`
- **macOS:** `kikite-obs-<version>-darwin-arm64.tar.gz`, `kikite-obs-<version>-darwin-amd64.tar.gz`
- **Windows:** `kikite-obs-<version>-windows-amd64.zip`, `kikite-obs-<version>-windows-arm64.zip`

```bash
# Linux / macOS — newest build from rolling `latest` via GitHub CLI:
gh release download latest -R Pulsar-DT/kikite-integrations -p 'kikite-obs-*-linux-amd64.tar.gz'
tar -xzf kikite-obs-*-linux-amd64.tar.gz
install -m 755 kikite-obs-*-linux-amd64/kikite-obs ~/.local/bin/

# Or download an exact versioned tag with curl:
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-obs/${VER}/kikite-obs-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-obs-${VER}-linux-amd64.tar.gz"
```

```powershell
# Windows (PowerShell) — download an exact versioned tag:
$ver = "v0.0.1"
Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-obs/$ver/kikite-obs-$ver-windows-amd64.zip" -OutFile "kikite-obs.zip"
Expand-Archive kikite-obs.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-obs" -Force
```

### Option 2: `go install` or build from source (Go 1.23+)

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-obs@latest
```

Or from a repository checkout:

```bash
make build
# Or explicitly:
# Linux / macOS: go build -o kikite-obs ./cmd/kikite-obs
# Windows:       go build -o kikite-obs.exe ./cmd/kikite-obs
```

## Usage

### Linux / macOS

```bash
kikite-obs --out-dir ~/obs-now-playing
```

### Windows (PowerShell)

```powershell
.\kikite-obs.exe --out-dir "$env:USERPROFILE\obs-now-playing"
```

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--out-dir` | `./kikite-obs` | Output directory for text files and cover artwork |
| `--clear-when-paused` | `false` | Blank metadata text files (`now-playing.txt`, `title.txt`, `artist.txt`, `album.txt`) and remove the cover image whenever playback is paused (`status.txt` reports `paused`) |
| `--cover-name` | `cover.jpg` | Filename for the downloaded cover artwork inside `--out-dir` (filename only, no path separators) |
| `--format` | `{artist} — {title}` | Template for `now-playing.txt`; supports `{artist}`, `{title}`, and `{album}` |
| `--url` | *(auto)* | Override automatic `ipc.json` discovery with an explicit HTTP base URL (e.g. `http://127.0.0.1:47823`) |
| `--socket` | *(auto)* | Override automatic discovery with an explicit Unix domain socket path (Linux/macOS; mutually exclusive with `--url`) |
| `--version` | `false` | Print version and exit |

Example with a custom template and clear-on-pause:

```bash
kikite-obs --out-dir ~/obs-now-playing --format "♫ {title} — {artist} ({album})" --clear-when-paused
```

## Generated Files

All files are written atomically (written to a `.tmp` file in `--out-dir`, then renamed into place, with automatic retry on Windows if OBS momentarily holds a read lock) and only when their contents actually change — avoiding redundant disk writes and unnecessary OBS source reloads.

| File | Contents |
| --- | --- |
| `now-playing.txt` | Formatted track string (`--format`, default `<Artist> — <Title>`) |
| `title.txt` | Track title |
| `artist.txt` | Track artist |
| `album.txt` | Album name |
| `status.txt` | Playback state: `playing`, `paused`, or `stopped` |
| `cover.jpg` *(or `--cover-name`)* | Current track artwork (fetched from `GET /cover` only when the track changes; removed when stopped, disconnected, or paused with `--clear-when-paused`; OBS Studio automatically detects JPEG/PNG/WebP/GIF magic bytes regardless of filename extension) |

## OBS Studio Setup

1. Add a **Text (GDI+)** (Windows) or **Text (FreeType 2)** (Linux/macOS) source, check **Read from file**, and point it to `now-playing.txt` (or add separate sources for `title.txt`, `artist.txt`, `album.txt`, or `status.txt`).
2. Add an **Image** source pointing to `cover.jpg`. OBS automatically reloads the image whenever the file is atomically replaced.
3. Start `kikite-obs` alongside Kikite Desktop. It subscribes to `GET /events` (SSE), automatically reconnects whenever Kikite restarts, and shuts down cleanly on `Ctrl+C` (`SIGINT`/`SIGTERM`).

See [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the underlying IPC v1 protocol details.
