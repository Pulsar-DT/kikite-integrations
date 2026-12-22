**English** | [简体中文](README.zh-CN.md)

# `kikite-ctl` CLI

Native Go CLI (zero external dependencies) for inspecting and controlling **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop via IPC Protocol `v1` on **Linux, macOS, and Windows**.

Source lives in [`cmd/kikite-ctl/`](../cmd/kikite-ctl/). See [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the protocol specification.

## Install

### Option 1: Prebuilt release binary (recommended)

Grab the latest archive from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or a pinned `kikite-ctl/v*` release on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

- **Linux:** `kikite-ctl-<version>-linux-amd64.tar.gz`, `kikite-ctl-<version>-linux-arm64.tar.gz`
- **macOS:** `kikite-ctl-<version>-darwin-arm64.tar.gz`, `kikite-ctl-<version>-darwin-amd64.tar.gz`
- **Windows:** `kikite-ctl-<version>-windows-amd64.zip`, `kikite-ctl-<version>-windows-arm64.zip`

```bash
# Linux / macOS — newest build from rolling `latest` via GitHub CLI:
gh release download latest -R Pulsar-DT/kikite-integrations -p 'kikite-ctl-*-linux-amd64.tar.gz'
tar -xzf kikite-ctl-*-linux-amd64.tar.gz
install -m 755 kikite-ctl-*-linux-amd64/kikite-ctl ~/.local/bin/

# Or download an exact versioned tag with curl:
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-ctl/${VER}/kikite-ctl-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-ctl-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-ctl-${VER}-linux-amd64/kikite-ctl" ~/.local/bin/
```

```powershell
# Windows (PowerShell) — download an exact versioned tag:
$ver = "v0.0.1"
Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-ctl/$ver/kikite-ctl-$ver-windows-amd64.zip" -OutFile "kikite-ctl.zip"
Expand-Archive kikite-ctl.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-ctl" -Force
```

Add the extracted directory to your `PATH` (for example `~/.local/bin` on Linux/macOS).

### Option 2: `go install`

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

### Option 3: Build from source with `make`

From the repository root (requires Go 1.23+):

```bash
make build
# Or install directly to ~/.local/bin (override with PREFIX=/usr/local):
make install
```

## Endpoint Discovery

`kikite-ctl` automatically discovers a running Kikite Desktop instance using this priority order:

1. `--url <url>` or `--socket <path>` flags (mutually exclusive)
2. `KIKITE_IPC_URL` or `KIKITE_IPC_SOCKET` environment variables
3. Kikite's `ipc.json` discovery file (prefers the Unix domain socket on Linux/macOS when present, transparently falling back to the loopback HTTP `url` if a stale socket cannot be dialed)
4. Default loopback URL `http://127.0.0.1:47823`

Inspect the resolved endpoint at any time:

```bash
kikite-ctl endpoint
kikite-ctl endpoint --json
```

## Usage

```bash
kikite-ctl [global flags] <command> [args]
```

Global flags (may be placed before or after the subcommand; `--` ends flag parsing):

- `--url <url>` — override the IPC HTTP base URL
- `--socket <path>` — override the IPC Unix domain socket path (Linux/macOS)
- `--json` — output raw JSON where applicable (returns `{"ok":true}` for control commands)
- `--version` — print version and exit
- `-h`, `--help` — show help (also `kikite-ctl help`)

## Examples

```bash
# Inspect health, status, and resolved endpoint
kikite-ctl health
kikite-ctl health --json
kikite-ctl status
kikite-ctl status --json
kikite-ctl endpoint

# Stream live updates over SSE (Ctrl+C to exit)
kikite-ctl watch
kikite-ctl watch --json

# Playback & window controls
kikite-ctl play
kikite-ctl pause
kikite-ctl play-pause
kikite-ctl stop
kikite-ctl next
kikite-ctl prev          # alias: previous
kikite-ctl seek 30000
kikite-ctl seek-by +10000
kikite-ctl seek-by -5000
kikite-ctl volume 75%
kikite-ctl volume +5%
kikite-ctl volume -10%
kikite-ctl volume 0.5
kikite-ctl shuffle       # toggle, or explicit: shuffle on | shuffle off
kikite-ctl repeat        # cycle, or explicit: repeat off | all | one
kikite-ctl speed 1.25
kikite-ctl star
kikite-ctl raise
kikite-ctl toggle-window

# Cover art (atomic file write via -o/--output, or raw bytes to stdout) & lyrics
kikite-ctl cover -o /tmp/cover.jpg
kikite-ctl cover --track-id <id> --output /tmp/cover.jpg
kikite-ctl lyrics
kikite-ctl lyrics --plain
kikite-ctl lyrics --track-id <id>
```

## Exit Codes

- `0` — success (or clean exit from `watch` on `SIGINT`/`SIGTERM`/EOF)
- `1` — IPC or runtime error
- `2` — invalid CLI usage or arguments
