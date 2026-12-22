**English** | [简体中文](README.zh-CN.md)

# SketchyBar Integration (macOS)

A native Go, zero-polling SSE helper (`kikite-sketchybar`) for **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop that updates a SketchyBar item whenever playback state changes, with optional album cover art export from `GET /cover`.

## Installation

### Option 1: Prebuilt release binaries (recommended)

Grab `kikite-sketchybar` (and `kikite-ctl` for click actions) from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or pinned `kikite-sketchybar/v*` and `kikite-ctl/v*` tags on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

- **Assets:**
  - `kikite-sketchybar-<version>-darwin-arm64.tar.gz` (Apple Silicon) or `kikite-sketchybar-<version>-darwin-amd64.tar.gz` (Intel) — includes `kikite-sketchybar` and `com.kikite.sketchybar.plist`
  - `kikite-ctl-<version>-darwin-arm64.tar.gz` or `kikite-ctl-<version>-darwin-amd64.tar.gz`

```bash
# Newest builds from rolling `latest` via GitHub CLI (use darwin-amd64 on Intel):
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-sketchybar-*-darwin-arm64.tar.gz' -p 'kikite-ctl-*-darwin-arm64.tar.gz'
tar -xzf kikite-sketchybar-*-darwin-arm64.tar.gz
tar -xzf kikite-ctl-*-darwin-arm64.tar.gz
sudo install -m 755 kikite-sketchybar-*-darwin-arm64/kikite-sketchybar kikite-ctl-*-darwin-arm64/kikite-ctl /usr/local/bin/

# Or download an exact versioned tag with curl:
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-sketchybar/${VER}/kikite-sketchybar-${VER}-darwin-arm64.tar.gz"
tar -xzf "kikite-sketchybar-${VER}-darwin-arm64.tar.gz"
sudo install -m 755 "kikite-sketchybar-${VER}-darwin-arm64/kikite-sketchybar" /usr/local/bin/
```

### Option 2: `go install` or build from source (Go 1.23+)

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-sketchybar@latest
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

Or from a repository checkout:

```bash
make build
make install PREFIX=/usr/local   # or omit PREFIX to install into ~/.local/bin
```

## SketchyBar Configuration

Add the `kikite` item to `~/.config/sketchybar/sketchybarrc` with `kikite-ctl` bound to click events:

```bash
sketchybar --add item kikite right \
           --set kikite \
                 drawing=off \
                 icon.font="SF Pro:Regular:14.0" \
                 label.max_chars=44 \
                 click_script="kikite-ctl play-pause" \
                 script=""
```

### Album Cover Art (`--cover`)

When `--cover` is enabled, `kikite-sketchybar` downloads `GET /cover?trackId=<id>` atomically to `<cover-dir>/cover.<ext>` (default `$TMPDIR/kikite-sketchybar/cover.<ext>`, choosing `.jpg`, `.png`, `.webp`, or `.gif` from the response `Content-Type` or image magic bytes) only when the track ID changes, removes stale covers when the format changes or playback stops, and sets `background.image=<path>` and `background.image.drawing=on` (or `background.image.drawing=off` when unavailable).

You can style the thumbnail in `sketchybarrc` with `background.image.scale`, `background.image.corner_radius`, and `background.image.padding_right`.

## Running the Helper

### Option 1: LaunchAgent (recommended)

Copy the included LaunchAgent template [`com.kikite.sketchybar.plist`](./com.kikite.sketchybar.plist) (also bundled inside the `kikite-sketchybar` release tarball) to `~/Library/LaunchAgents/`:

```bash
mkdir -p ~/Library/LaunchAgents
cp com.kikite.sketchybar.plist ~/Library/LaunchAgents/
```

If you installed `kikite-sketchybar` somewhere other than `/usr/local/bin/kikite-sketchybar` (for example `~/.local/bin/kikite-sketchybar`) or want to enable `--cover`, edit `ProgramArguments` in `~/Library/LaunchAgents/com.kikite.sketchybar.plist` (e.g. add `<string>--cover</string>`).

Load and start the LaunchAgent:

```bash
launchctl bootstrap "gui/$(id -u)" ~/Library/LaunchAgents/com.kikite.sketchybar.plist
```

To restart or unload it later:

```bash
launchctl kickstart -k "gui/$(id -u)/com.kikite.sketchybar"
# or unload:
launchctl bootout "gui/$(id -u)" ~/Library/LaunchAgents/com.kikite.sketchybar.plist
```

### Option 2: Start from `sketchybarrc`

Alternatively, launch the daemon directly at the end of `~/.config/sketchybar/sketchybarrc`:

```bash
pkill -x kikite-sketchybar 2>/dev/null || true
kikite-sketchybar --item kikite --cover &
```

## CLI Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--item` | `kikite` | SketchyBar item name to update |
| `--max-len` | `44` | Max label length in Unicode runes (must be `> 0`) |
| `--cover` | `false` | Download `/cover` and attach it to `background.image` |
| `--cover-dir` | `$TMPDIR/kikite-sketchybar` | Directory where `cover.<ext>` is cached |
| `--sketchybar` | `sketchybar` | Path to the `sketchybar` binary |
| `--url` | *(auto-discovered)* | Override Kikite IPC HTTP base URL |
| `--socket` | *(auto-discovered)* | Override Kikite IPC Unix domain socket path (mutually exclusive with `--url`) |
| `--version` | `false` | Print version and exit |

See [`cli/README.md`](../../cli/README.md) for all `kikite-ctl` commands and [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the IPC v1 specification.
