**English** | [简体中文](README.zh-CN.md)

# Waybar Module (`kikite-waybar`)

Native Go SSE Waybar daemon (`kikite-waybar`) for **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop — updates instantaneously on track, play/pause, favorite, volume, or Listen-Along changes with zero polling and zero Python dependencies.

- Automatically discovers Kikite via `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`), preferring the Unix domain socket with transparent loopback HTTP fallback, and reconnects cleanly across restarts.
- Escapes Pango markup (`&`, `<`, `>`) in track metadata so titles like `R&B` or `<3` render cleanly.
- Deduplicates consecutive identical state frames to avoid unnecessary Waybar redraws.

## Installation

### Option 1: Prebuilt release binaries (recommended)

Grab `kikite-waybar` (and `kikite-ctl` for click/scroll actions) from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or pinned `kikite-waybar/v*` and `kikite-ctl/v*` tags on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

- **Assets:** `kikite-waybar-<version>-linux-{amd64,arm64}.tar.gz` (includes `kikite-waybar` and `config.jsonc`) and `kikite-ctl-<version>-linux-{amd64,arm64}.tar.gz`

```bash
# Newest builds from rolling `latest` via GitHub CLI (replace amd64 with arm64 if needed):
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-waybar-*-linux-amd64.tar.gz' -p 'kikite-ctl-*-linux-amd64.tar.gz'
tar -xzf kikite-waybar-*-linux-amd64.tar.gz
tar -xzf kikite-ctl-*-linux-amd64.tar.gz
install -m 755 kikite-waybar-*-linux-amd64/kikite-waybar kikite-ctl-*-linux-amd64/kikite-ctl ~/.local/bin/

# Or download an exact versioned tag with curl:
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-waybar/${VER}/kikite-waybar-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-waybar-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-waybar-${VER}-linux-amd64/kikite-waybar" ~/.local/bin/
```

### Option 2: `go install` or build from source (Go 1.23+)

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-waybar@latest
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

Or from the repository root (installs into `~/.local/bin`; override with `PREFIX=/usr/local`):

```bash
make install
```

Ensure `~/.local/bin` is on your `PATH`.

## Waybar Configuration

Merge [`config.jsonc`](./config.jsonc) into `~/.config/waybar/config.jsonc` and add `"custom/kikite"` to `modules-left`, `modules-center`, or `modules-right`:

```jsonc
{
  "custom/kikite": {
    "exec": "kikite-waybar",
    "return-type": "json",
    "restart-interval": 5,
    "on-click": "kikite-ctl play-pause",
    "on-click-right": "kikite-ctl next",
    "on-click-middle": "kikite-ctl star",
    "on-scroll-up": "kikite-ctl volume +5%",
    "on-scroll-down": "kikite-ctl volume -5%"
  }
}
```

If you prefer seeking on scroll instead of volume adjustment, swap `on-scroll-up` / `on-scroll-down` to `kikite-ctl seek-by +5000` / `kikite-ctl seek-by -5000`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--max-len <n>` | `48` | Maximum `Artist — Title` label length in characters (`0` disables truncation) |
| `--ascii` | `false` | Use standard Unicode icons (`▶`/`⏸`/`★`) instead of Nerd Font glyphs |
| `--url <url>` | *(auto)* | Override Kikite IPC HTTP base URL |
| `--socket <path>` | *(auto)* | Override Kikite IPC Unix domain socket path (mutually exclusive with `--url`) |
| `--version` | `false` | Print version and exit |

Without a Nerd Font installed, set `"exec": "kikite-waybar --ascii"`.

## CSS Classes

- `.playing` / `.paused` / `.stopped`
- `.starred` (added when the current track is favorited)

Example `~/.config/waybar/style.css` snippet:

```css
#custom-kikite.stopped {
  opacity: 0;
  padding: 0;
  margin: 0;
}

#custom-kikite.paused {
  opacity: 0.7;
}

#custom-kikite.starred {
  color: #f9e2af;
}
```

See [`cli/README.md`](../../cli/README.md) for all `kikite-ctl` commands and [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the IPC v1 specification.
