# SketchyBar Integration (macOS)

A native Go, zero-polling SSE helper (`kikite-sketchybar`) that updates a SketchyBar item whenever Kikite's playback state changes, with optional album cover art export.

## Installation

### Option 1: GitHub Release (recommended)

Download the macOS archive for your architecture (`kikite-integrations-<version>-darwin-arm64.tar.gz` for Apple Silicon or `kikite-integrations-<version>-darwin-amd64.tar.gz` for Intel) from [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases), then install `kikite-sketchybar` and `kikite-ctl` onto your `PATH`:

```bash
tar -xzf kikite-integrations-<version>-darwin-arm64.tar.gz
cd kikite-integrations-<version>-darwin-arm64
sudo install -m 755 kikite-sketchybar kikite-ctl /usr/local/bin/
```

### Option 2: Build from source

Requires Go 1.23+:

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

When `--cover` is enabled, `kikite-sketchybar` downloads `/cover` atomically to `$TMPDIR/kikite-sketchybar/cover.<ext>` (`.jpg`, `.png`, `.webp`, or `.gif` matching the image's MIME type, only when the track ID changes) and sets `background.image` and `background.image.drawing=on`. You can style the thumbnail in `sketchybarrc` with `background.image.scale`, `background.image.corner_radius`, and `background.image.padding_right`.

## Running the Helper

### Option 1: LaunchAgent (recommended)

Copy the included LaunchAgent template [`com.kikite.sketchybar.plist`](./com.kikite.sketchybar.plist) to `~/Library/LaunchAgents/`:

```bash
mkdir -p ~/Library/LaunchAgents
cp macos/sketchybar/com.kikite.sketchybar.plist ~/Library/LaunchAgents/
```

If you installed `kikite-sketchybar` somewhere other than `/usr/local/bin/kikite-sketchybar` (for example `~/.local/bin/kikite-sketchybar`) or want to enable `--cover`, edit `ProgramArguments` in `~/Library/LaunchAgents/com.kikite.sketchybar.plist`.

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
kikite-sketchybar --item kikite &
```

## CLI Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--item` | `kikite` | SketchyBar item name to update |
| `--max-len` | `44` | Max label length in Unicode runes |
| `--cover` | `false` | Download `/cover` and attach it to `background.image` |
| `--cover-dir` | `$TMPDIR/kikite-sketchybar` | Directory where `cover.<ext>` is cached |
| `--sketchybar` | `sketchybar` | Path to the `sketchybar` binary |
| `--url` | *(auto-discovered)* | Override Kikite IPC HTTP base URL |
| `--socket` | *(auto-discovered)* | Override Kikite IPC Unix domain socket path |
| `--version` | `false` | Print version and exit |
