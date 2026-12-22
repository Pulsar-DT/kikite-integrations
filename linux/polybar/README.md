**English** | [简体中文](README.zh-CN.md)

# Polybar Module (`kikite-polybar`)

Native Go SSE Polybar `tail = true` daemon (`kikite-polybar`) for **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop — zero polling, zero Python dependencies, automatic `ipc.json` / Unix socket discovery, and automatic reconnection across restarts.

Outputs single-line formatted playback status (`▶`/`⏸`, `Artist — Title`, and ` ★` when starred), emits an empty line when stopped or disconnected, and deduplicates consecutive identical lines.

## Installation

### Option 1: Prebuilt release binaries (recommended)

Grab `kikite-polybar` (and `kikite-ctl` for click/scroll actions) from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or pinned `kikite-polybar/v*` and `kikite-ctl/v*` tags on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

- **Assets:** `kikite-polybar-<version>-linux-{amd64,arm64}.tar.gz` and `kikite-ctl-<version>-linux-{amd64,arm64}.tar.gz`

```bash
# Newest builds from rolling `latest` via GitHub CLI (replace amd64 with arm64 if needed):
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-polybar-*-linux-amd64.tar.gz' -p 'kikite-ctl-*-linux-amd64.tar.gz'
tar -xzf kikite-polybar-*-linux-amd64.tar.gz
tar -xzf kikite-ctl-*-linux-amd64.tar.gz
install -m 755 kikite-polybar-*-linux-amd64/kikite-polybar kikite-ctl-*-linux-amd64/kikite-ctl ~/.local/bin/

# Or download an exact versioned tag with curl:
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-polybar/${VER}/kikite-polybar-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-polybar-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-polybar-${VER}-linux-amd64/kikite-polybar" ~/.local/bin/
```

### Option 2: `go install` or build from source (Go 1.23+)

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-polybar@latest
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

Or from the repository root (installs into `~/.local/bin`; override with `PREFIX=/usr/local`):

```bash
make install
```

Ensure `~/.local/bin` is on your `PATH`.

## Polybar Configuration

Add this block to your `~/.config/polybar/config.ini` and include `kikite` in `modules-left`, `modules-center`, or `modules-right`:

```ini
[module/kikite]
type = custom/script
exec = kikite-polybar
tail = true
click-left = kikite-ctl play-pause
click-right = kikite-ctl next
click-middle = kikite-ctl star
scroll-up = kikite-ctl volume +5%
scroll-down = kikite-ctl volume -5%
```

If you prefer seeking on scroll instead of volume adjustment, swap `scroll-up` / `scroll-down` to `kikite-ctl seek-by +5000` / `kikite-ctl seek-by -5000`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--max-len <n>` | `48` | Maximum `Artist — Title` label length in characters (`0` disables truncation) |
| `--url <url>` | *(auto)* | Override Kikite IPC HTTP base URL |
| `--socket <path>` | *(auto)* | Override Kikite IPC Unix domain socket path (mutually exclusive with `--url`) |
| `--version` | `false` | Print version and exit |

See [`cli/README.md`](../../cli/README.md) for all `kikite-ctl` commands and [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the IPC v1 specification.
