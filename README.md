**English** | [简体中文](README.zh-CN.md)

# Kikite Integrations

Official desktop integrations and **Go SDK** for **[Kikite](https://github.com/Pulsar-DT/kikite)** (companion client to **[Onzoku](https://github.com/Pulsar-DT/onzoku)**) built on the cross-platform **Kikite Desktop IPC Protocol (`v1`)**.

Every binary and integration here is **zero-dependency native code** (Go stdlib, PowerShell, AutoHotkey v2, Plasma QML, Denial Dart/Flutter, WM configs) — no Python runtime, ~1–2 ms hotkey startup, ~3–5 MB RAM for live SSE bar watchers, and automatic Unix domain socket + loopback HTTP discovery across **Linux, macOS, and Windows**.

See the full protocol specification in [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md).

---

## Official Go Package (`pkg/ipc`)

Building your own Go tool, widget, hardware controller, or plugin? Import `pkg/ipc` directly (Go 1.23+, zero external dependencies):

```bash
go get github.com/Pulsar-DT/kikite-integrations/pkg/ipc
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func main() {
	client := ipc.NewClient() // auto-discovers ipc.json (Unix socket or loopback HTTP)
	ctx := context.Background()

	state, err := client.State(ctx)
	if err != nil {
		log.Fatal(err)
	}
	if state.Track != nil {
		fmt.Printf("%s — %s\n", state.Track.DisplayArtist(), state.Track.Title)
	}

	// Typed playback controls
	_ = client.TogglePlayPause(ctx)
}
```

See [`pkg/ipc/README.md`](./pkg/ipc/README.md) for the full SDK guide (`WatchLoop`, `LivePositionMs`, `Cover`, `Lyrics`, `Search`, `PlayTrack`, and all typed controls).

---

## Included Binaries & Integrations

| Component | Linux | macOS | Windows | Description |
| --- | --- | --- | --- | --- |
| **`pkg/ipc`** | [✓](./pkg/ipc/) | [✓](./pkg/ipc/) | [✓](./pkg/ipc/) | Official zero-dependency Go client library for Kikite IPC v1 (HTTP + Unix socket + SSE) |
| **`kikite-ctl`** | [✓](./cli/) | [✓](./cli/) | [✓](./cli/) | Instant native CLI (`status`, `watch`, `cover`, `lyrics`, `volume +5%`, `star`, etc.) |
| **`kikite-waybar`** | [✓](./linux/waybar/) | — | — | Live SSE Waybar JSON module with Pango escaping and zero polling |
| **`kikite-polybar`** | [✓](./linux/polybar/) | — | — | Live SSE Polybar `tail = true` module |
| **WM Keybinds** | [hyprland/](./linux/hyprland/) · [sway/](./linux/sway/) · [niri/](./linux/niri/) | — | — | Ready-to-source keybind configs calling `kikite-ctl` |
| **Quickshell** | [✓](./linux/quickshell/) | — | — | QML shell integration via `kikite-waybar` or `kikite-ctl watch --json` subprocess |
| **AGS** | [✓](./linux/ags/) | — | — | TypeScript/GJS shell integration via `Subprocess` API |
| **Eww** | [✓](./linux/eww/) | — | — | Yuck widget system integration via `deflisten` or `defpoll` |
| **Plasma widget** | [✓](./plasma/kikite/) | — | — | KDE Plasma 6 plasmoid: now-playing card with cover art, progress bar, and themed playback controls |
| **`denial_kikite`** | [✓](./denial/) | — | — | Denial compositor plugin: now-playing cards + controls, quick tile & actions, cover visualizer, SSE lyrics overlay, launcher search, status mark, and window rules |
| **`kikite-sketchybar`** | — | [✓](./macos/sketchybar/) | — | Live SSE SketchyBar helper with optional `/cover` artwork caching and LaunchAgent plist |
| **Raycast** | — | [✓](./macos/raycast/) | — | TypeScript extension using `ShellScript` API with `kikite-ctl` |
| **SwiftBar** | — | [✓](./macos/swiftbar/) | — | Shell script menu bar plugin with `kikite-ctl` |
| **PowerShell** | — | — | [✓](./windows/powershell/) | Native `KikiteIpc.psm1` module (`Watch-KikiteState`, `Get-KikiteLivePosition`, Pester tests) |
| **AutoHotkey v2** | — | — | [✓](./windows/autohotkey/) | Zero-dependency global media, volume, seek, shuffle/repeat, and star hotkeys |
| **`kikite-obs`** | [✓](./obs/) | [✓](./obs/) | [✓](./obs/) | Atomic Now-Playing text & `/cover` artwork exporter for OBS Studio |

---

## Releases & Installing

### Prebuilt Releases

- **Pinned rolling [`latest`](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release:** Automatically collects the newest prebuilt archive for every integration in one place, complete with a live version table and combined `SHA256SUMS.txt`.
- **Immutable per-integration releases:** Every integration is versioned and released independently on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases) using `<integration>/v<semver>` tags.

| Integration | Release Tag | Prebuilt Assets (`<ver>` e.g. `v0.0.1`) |
| --- | --- | --- |
| **`kikite-ctl`** | `kikite-ctl/v*` | `kikite-ctl-<ver>-{linux,darwin}-{amd64,arm64}.tar.gz`<br>`kikite-ctl-<ver>-windows-{amd64,arm64}.zip` |
| **`kikite-obs`** | `kikite-obs/v*` | `kikite-obs-<ver>-{linux,darwin}-{amd64,arm64}.tar.gz`<br>`kikite-obs-<ver>-windows-{amd64,arm64}.zip` |
| **`kikite-waybar`** | `kikite-waybar/v*` | `kikite-waybar-<ver>-linux-{amd64,arm64}.tar.gz` |
| **`kikite-polybar`** | `kikite-polybar/v*` | `kikite-polybar-<ver>-linux-{amd64,arm64}.tar.gz` |
| **`kikite-sketchybar`** | `kikite-sketchybar/v*` | `kikite-sketchybar-<ver>-darwin-{amd64,arm64}.tar.gz` |
| **KDE Plasma 6** | `plasma/v*` | `kikite-plasma-<ver>.plasmoid` |
| **Windows Scripts** | `windows-scripts/v*` | `kikite-windows-scripts-<ver>.zip` |

#### Quick Download Examples

Download the newest build from the rolling [`latest`](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release with GitHub CLI (`gh`):

```bash
# Example: Linux amd64 CLI + checksums
gh release download latest -R Pulsar-DT/kikite-integrations \
  -p 'kikite-ctl-*-linux-amd64.tar.gz' -p 'SHA256SUMS.txt'
sha256sum --ignore-missing -c SHA256SUMS.txt
```

Or pin an exact integration version with `curl`:

```bash
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/kikite-ctl/${VER}/kikite-ctl-${VER}-linux-amd64.tar.gz"
tar -xzf "kikite-ctl-${VER}-linux-amd64.tar.gz"
install -m 755 "kikite-ctl-${VER}-linux-amd64/kikite-ctl" ~/.local/bin/
```

### Build From Source (Go 1.23+)

```bash
# Build all binaries appropriate for your OS into ./bin/
make build

# Install into ~/.local/bin (override with PREFIX=/usr/local)
make install

# Or install an individual Go binary directly:
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

---

## How Discovery & IPC v1 Work

When Kikite Desktop (`v0.0.84+`) is running, it exposes a uniform HTTP/1.1 + JSON + Server-Sent Events (SSE) server:

- **Loopback HTTP (Linux, macOS, Windows):** Binds to `http://127.0.0.1:47823`, automatically falling back to an ephemeral loopback port if `47823` is in use.
- **Unix Domain Socket (Linux & macOS, optional alias):** Speaks the exact same HTTP/JSON + SSE protocol over a `0600` per-user socket:
  - **Linux:** `$XDG_RUNTIME_DIR/kikite/ipc.sock` (fallback `~/.cache/kikite/ipc.sock`)
  - **macOS:** `~/Library/Application Support/kikite/ipc.sock`
- **Discovery file (`ipc.json`):** Written atomically on startup and removed on clean shutdown:
  - **Linux:** `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`)
  - **macOS:** `~/Library/Application Support/kikite/ipc.json`
  - **Windows:** `%LOCALAPPDATA%\kikite\ipc.json` (fallback `%APPDATA%\kikite\ipc.json`)

**Endpoints:** `GET /health`, `GET /state`, `GET /events` (SSE), `GET /cover[?trackId=]`, `GET /lyrics[?trackId=]`, `GET /search?q=`, and `POST /control` (playback, volume, seek, shuffle, repeat, speed, `toggleStar`, `playTrack`, and window controls).

All Go binaries and `pkg/ipc` automatically resolve `ipc.json` (preferring the Unix socket on Linux/macOS with transparent fallback to the loopback HTTP URL if a stale socket cannot be dialed, and bypassing system/VPN proxies for loopback traffic), honor `KIKITE_IPC_URL` / `KIKITE_IPC_SOCKET`, and fall back to `http://127.0.0.1:47823`.

---

## Running Tests

```bash
make test
# Runs: go vet ./... && go test -race ./...
```

---

## Ecosystem & Contributing

- **[Kikite](https://github.com/Pulsar-DT/kikite)** — Cross-platform desktop & mobile music client ([IPC v1 specification](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md))
- **[Onzoku](https://github.com/Pulsar-DT/onzoku)** — Self-hosted OpenSubsonic music server

Want to add an integration for your WM, bar, launcher, or OS (Rainmeter, YASB, Stream Deck, Alfred, GNOME Shell, etc.)? See [CONTRIBUTING.md](./CONTRIBUTING.md).
