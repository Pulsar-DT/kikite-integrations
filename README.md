# Kikite Integrations

Official desktop integrations and **Go SDK** for **[Kikite](https://github.com/Pulsar-DT/kikite)** built on the cross-platform **Kikite Desktop IPC Protocol (`v1`)**.

Every binary and integration here is **zero-dependency native code** (Go stdlib, PowerShell, AutoHotkey v2, WM configs) — no Python runtime, ~1–2 ms hotkey startup, ~3–5 MB RAM for live SSE bar watchers, and automatic Unix domain socket + loopback HTTP discovery across **Linux, macOS, and Windows**.

See the full protocol specification in [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md).

---

## Official Go Package (`pkg/ipc`)

Building your own Go tool, widget, hardware controller, or plugin? Import `pkg/ipc` directly (zero external dependencies):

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
		fmt.Printf("%s — %s\n", state.Track.Artist, state.Track.Title)
	}

	// Typed playback controls
	_ = client.TogglePlayPause(ctx)
}
```

See [`pkg/ipc/README.md`](./pkg/ipc/README.md) for the full SDK guide (`WatchLoop`, `LivePositionMs`, `Cover`, `Lyrics`, and typed controls).

---

## Included Binaries & Integrations

| Component | Linux | macOS | Windows | Description |
| --- | --- | --- | --- | --- |
| **`pkg/ipc`** | [✓](./pkg/ipc/) | [✓](./pkg/ipc/) | [✓](./pkg/ipc/) | Official zero-dependency Go client library for Kikite IPC v1 (HTTP + Unix socket + SSE) |
| **`kikite-ctl`** | [✓](./cmd/kikite-ctl/) · [cli/](./cli/) | [✓](./cmd/kikite-ctl/) · [cli/](./cli/) | [✓](./cmd/kikite-ctl/) · [cli/](./cli/) | Instant native CLI (`status`, `watch`, `cover`, `lyrics`, `volume +5%`, `star`, etc.) |
| **`kikite-waybar`** | [✓](./cmd/kikite-waybar/) · [waybar/](./linux/waybar/) | — | — | Live SSE Waybar JSON module with Pango escaping and zero polling |
| **`kikite-polybar`** | [✓](./cmd/kikite-polybar/) · [polybar/](./linux/polybar/) | — | — | Live SSE Polybar `tail = true` module |
| **WM Binds** | [hyprland/](./linux/hyprland/) · [sway/](./linux/sway/) · [niri/](./linux/niri/) | — | — | Ready-to-source keybind configs calling `kikite-ctl` |
| **Quickshell** | [✓](./linux/quickshell/) | — | — | QML shell integration via `kikite-waybar` or `kikite-ctl watch --json` subprocess |
| **AGS** | [✓](./linux/ags/) | — | — | TypeScript/GJS shell integration via `Subprocess` API |
| **Eww** | [✓](./linux/eww/) | — | — | Yuck widget system integration via `deflisten` or `defpoll` |
| **`kikite-sketchybar`** | — | [✓](./cmd/kikite-sketchybar/) · [sketchybar/](./macos/sketchybar/) | — | Live SSE SketchyBar helper with cover art caching and LaunchAgent plist |
| **Raycast** | — | [✓](./macos/raycast/) | — | TypeScript extension using `ShellScript` API for playback control |
| **SwiftBar** | — | [✓](./macos/swiftbar/) | — | Shell script menu bar plugin with `kikite-ctl` integration |
| **PowerShell** | — | — | [✓](./windows/powershell/) | Native `KikiteIpc.psm1` module (`Watch-KikiteState`, `Get-KikiteLivePosition`, Pester tests) |
| **AutoHotkey v2** | — | — | [✓](./windows/autohotkey/) | Zero-dependency global media, volume, seek, shuffle/repeat, and star hotkeys |
| **`kikite-obs`** | [✓](./cmd/kikite-obs/) · [obs/](./obs/) | [✓](./cmd/kikite-obs/) · [obs/](./obs/) | [✓](./cmd/kikite-obs/) · [obs/](./obs/) | Atomic Now-Playing text & cover art exporter for OBS Studio |
| **`denial_kikite`** | [✓](./denial/) | — | — | Denial compositor plugin: now-playing surfaces, status mark, window rules, SSE lyrics overlay |
| **Plasma widget** | [✓](./plasma/kikite/) | — | — | KDE Plasma 6 plasmoid: now-playing card with playback controls, polls `/state` |

---

## Building & Installing

### From Prebuilt Releases

- **All newest builds in one place:** Grab any integration from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/latest) release, which automatically collects the latest archive for every integration alongside a combined `SHA256SUMS.txt` and version table.
- **Individual versioned releases:** Each integration is also versioned and released independently via tags like `kikite-ctl/v0.0.1`, `kikite-obs/v0.0.1`, `kikite-waybar/v0.0.1`, `kikite-polybar/v0.0.1`, `kikite-sketchybar/v0.0.1`, `plasma/v0.0.1`, and `windows-scripts/v0.0.1` on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases).

### From Source (Go 1.23+)

```bash
# Build all binaries appropriate for your OS into ./bin/
make build

# Install into ~/.local/bin (override with PREFIX=/usr/local)
make install

# Or install an individual binary directly with Go:
go install github.com/Pulsar-DT/kikite-integrations/cmd/kikite-ctl@latest
```

---

## How Discovery Works

When Kikite Desktop (`v0.0.84+`) is running, it binds to `http://127.0.0.1:47823` (falling back to an ephemeral loopback port if `47823` is taken), optionally exposes a `0600` Unix domain socket on Linux/macOS, and writes `ipc.json`:

- **Linux:** `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`)
- **macOS:** `~/Library/Application Support/kikite/ipc.json`
- **Windows:** `%LOCALAPPDATA%\kikite\ipc.json`

All binaries and `pkg/ipc` automatically discover `ipc.json` (preferring the Unix socket on Linux/macOS when available, with transparent fallback to the loopback HTTP URL if a stale socket cannot be dialed), respect `KIKITE_IPC_URL` / `KIKITE_IPC_SOCKET`, and fall back to `http://127.0.0.1:47823`.

---

## Running Tests

```bash
make test
# Runs: go vet ./... && go test -race ./...
```

---

## Contributing

Want to add an integration for your WM, bar, launcher, or OS (Quickshell, AGS, Eww, Raycast, SwiftBar, Rainmeter, YASB, Stream Deck, etc.)? See [CONTRIBUTING.md](./CONTRIBUTING.md).
