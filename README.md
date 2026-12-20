# Kikite Integrations

Official and community desktop integrations for **[Kikite](https://github.com/Pulsar-DT/kikite)** built on the cross-platform **Kikite Desktop IPC Protocol (`v1`)**.

Every integration in this repository speaks the same local HTTP/JSON + Server-Sent Events (SSE) protocol (`GET /state`, `GET /events`, `GET /cover`, `GET /lyrics`, `POST /control`) across **Linux, macOS, and Windows** — see the full protocol specification in [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md).

---

## Included Integrations

| Path | Platform | Description |
| --- | --- | --- |
| [`cli/`](./cli/) | Linux, macOS, Windows | Zero-dependency `kikite-ctl` CLI for querying state, watching SSE updates, fetching cover art/lyrics, and controlling playback |
| [`linux/waybar/`](./linux/waybar/) | Linux (Wayland) | Live SSE Waybar custom module (zero polling) with click & scroll controls |
| [`linux/polybar/`](./linux/polybar/) | Linux (X11) | Live SSE Polybar `tail = true` module |
| [`linux/hyprland/`](./linux/hyprland/) | Linux (Hyprland) | Ready-to-source Hyprland keybind config using `kikite-ctl` |
| [`macos/sketchybar/`](./macos/sketchybar/) | macOS | Live SSE SketchyBar helper with cover art export and click controls |
| [`windows/powershell/`](./windows/powershell/) | Windows | PowerShell module (`KikiteIpc.psm1`) for scripting, Stream Deck, and shortcuts |
| [`windows/autohotkey/`](./windows/autohotkey/) | Windows | AutoHotkey v2 global playback & favorite hotkeys |
| [`obs/`](./obs/) | Linux, macOS, Windows | Live SSE Now-Playing file sync for OBS Text & Image sources |

---

## How Discovery Works

When Kikite Desktop (`v0.0.84+`) is running, it binds to `http://127.0.0.1:47823` (falling back to an ephemeral loopback port if `47823` is taken) and writes a discovery file:

- **Linux:** `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`)
- **macOS:** `~/Library/Application Support/kikite/ipc.json`
- **Windows:** `%LOCALAPPDATA%\kikite\ipc.json`

All scripts here automatically read `ipc.json`, respect `KIKITE_IPC_URL` if set, and fall back to `http://127.0.0.1:47823`.

---

## Quick Start

```bash
# Check status
./cli/kikite-ctl status

# Stream live JSON state events over SSE
./cli/kikite-ctl watch

# Control playback
./cli/kikite-ctl play-pause
./cli/kikite-ctl next
./cli/kikite-ctl volume 0.7
./cli/kikite-ctl star
```

---

## Running Tests

```bash
python3 -m unittest discover -s tests -v
```

---

## Contributing

Want to add an integration for your WM, bar, launcher, or OS (Quickshell, AGS, Eww, Denial, Raycast, SwiftBar, Rainmeter, YASB, Stream Deck, etc.)? See [CONTRIBUTING.md](./CONTRIBUTING.md).
