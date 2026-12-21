# `kikite-ctl` CLI

Native Go CLI (zero external dependencies) for inspecting and controlling Kikite Desktop via IPC Protocol `v1` on **Linux, macOS, and Windows**.

Source lives in [`cmd/kikite-ctl/`](../cmd/kikite-ctl/).

## Install

### Option 1: Prebuilt release binary

Download the prebuilt `kikite-ctl` archive for your OS/architecture from [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) and place the binary on your `PATH` (for example `~/.local/bin/kikite-ctl` on Linux/macOS).

### Option 2: `go install`

```bash
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

### Option 3: Build from source with `make`

From the repository root:

```bash
make build
# Or install directly to ~/.local/bin (override with PREFIX=/usr/local):
make install
```

## Endpoint Discovery

`kikite-ctl` automatically discovers a running Kikite Desktop instance using the following priority order:

1. `--url <url>` or `--socket <path>` flags
2. `KIKITE_IPC_URL` or `KIKITE_IPC_SOCKET` environment variables
3. Kikite's `ipc.json` discovery file (prefers the Unix domain socket on Linux/macOS when present)
4. Default loopback URL `http://127.0.0.1:47823`

Inspect the resolved endpoint at any time:

```bash
kikite-ctl endpoint
```

## Usage

```bash
kikite-ctl [global flags] <command> [args]
```

Global flags (may be placed before or after the subcommand):

- `--url <url>` — override the IPC HTTP base URL
- `--socket <path>` — override the IPC Unix domain socket path
- `--json` — output raw JSON where applicable
- `--version` — print version and exit
- `-h`, `--help` — show help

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
kikite-ctl prev
kikite-ctl seek 30000
kikite-ctl seek-by +10000
kikite-ctl seek-by -5000
kikite-ctl volume 75%
kikite-ctl volume +5%
kikite-ctl volume -10%
kikite-ctl volume 0.5
kikite-ctl shuffle on
kikite-ctl repeat one
kikite-ctl speed 1.25
kikite-ctl star
kikite-ctl raise
kikite-ctl toggle-window

# Cover art (atomic file write or raw bytes to stdout) & lyrics
kikite-ctl cover -o /tmp/cover.jpg
kikite-ctl cover --track-id <id> -o /tmp/cover.jpg
kikite-ctl lyrics
kikite-ctl lyrics --plain
kikite-ctl lyrics --track-id <id>
```

## Exit Codes

- `0` — success (or clean exit from `watch` on `SIGINT`/`SIGTERM`)
- `1` — IPC or runtime error
- `2` — invalid CLI usage or arguments
