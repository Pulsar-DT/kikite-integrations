# OBS Studio Now-Playing Sync (`kikite-obs`)

A native, single-binary, cross-platform (**Linux, macOS, Windows**) SSE watcher written in Go with zero runtime dependencies. It atomically writes the current track metadata and album artwork to disk for OBS Studio Text and Image sources.

> **Windows OBS users:** Download `kikite-obs.exe` and run it directly — **no Python, Node.js, or other runtime required**.

## Installation

### Download a prebuilt binary

Grab the binary for your OS/architecture (`kikite-obs` on Linux/macOS, `kikite-obs.exe` on Windows) from the [Releases](../../releases) page.

### Build from source (Go 1.23+)

```bash
# Linux / macOS
go build -o kikite-obs ./cmd/kikite-obs

# Windows (PowerShell / cmd)
go build -o kikite-obs.exe ./cmd/kikite-obs
```

Or use the repository `Makefile`:

```bash
make build
```

## Usage

### Linux / macOS

```bash
./kikite-obs --out-dir ~/obs-now-playing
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
| `--cover-name` | `cover.jpg` | Filename for the downloaded cover artwork inside `--out-dir` |
| `--format` | `{artist} — {title}` | Template for `now-playing.txt`; supports `{artist}`, `{title}`, and `{album}` |
| `--url` | *(auto)* | Override automatic `ipc.json` discovery with an explicit HTTP base URL (e.g. `http://127.0.0.1:47823`) |
| `--socket` | *(auto)* | Override automatic discovery with an explicit Unix domain socket path (Linux/macOS) |
| `--version` | `false` | Print version and exit |

Example with a custom template and clear-on-pause:

```bash
kikite-obs --out-dir ~/obs-now-playing --format "♫ {title} — {artist} ({album})" --clear-when-paused
```

## Generated Files

All files are written atomically (written to a `.tmp` file in `--out-dir`, then renamed into place) and only when their contents actually change — avoiding redundant SSD writes and unnecessary OBS source reloads.

| File | Contents |
| --- | --- |
| `now-playing.txt` | Formatted track string (`--format`, default `<Artist> — <Title>`) |
| `title.txt` | Track title |
| `artist.txt` | Track artist |
| `album.txt` | Album name |
| `status.txt` | Playback state: `playing`, `paused`, or `stopped` |
| `cover.jpg` *(or `--cover-name`)* | Current track artwork (fetched from `/cover` only when the track ID changes; removed when stopped, disconnected, or paused with `--clear-when-paused`; OBS Studio automatically detects JPEG/PNG/WebP/GIF magic bytes regardless of filename extension) |

## OBS Studio Setup

1. Add a **Text (GDI+)** (Windows) or **Text (FreeType 2)** (Linux/macOS) source, check **Read from file**, and point it to `now-playing.txt` (or add separate sources for `title.txt`, `artist.txt`, `album.txt`, or `status.txt`).
2. Add an **Image** source pointing to `cover.jpg`. OBS automatically reloads the image whenever the file is atomically replaced.
3. Start `kikite-obs` alongside Kikite Desktop. It automatically reconnects whenever Kikite restarts and shuts down cleanly on `Ctrl+C` (`SIGINT`/`SIGTERM`).
