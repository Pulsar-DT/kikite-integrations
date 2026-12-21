# AutoHotkey v2 Global Hotkeys (`kikite-hotkeys.ahk`)

Lightweight Windows global hotkeys for Kikite Desktop using native **WinHTTP** (`WinHttp.WinHttpRequest.5.1`) directly over IPC v1:

- **Zero external dependencies** (no Python, no curl, no PowerShell)
- **Instant execution** with **no console window flash**
- **Auto-discovery** of `%LOCALAPPDATA%\kikite\ipc.json` (with `KIKITE_IPC_URL` override and `http://127.0.0.1:47823` fallback)
- Fails silently when Kikite is not running

## Installation

1. Install [AutoHotkey v2.0+](https://www.autohotkey.com/) (or via winget: `winget install AutoHotkey.AutoHotkey`).
2. Double-click `kikite-hotkeys.ahk` to start it in the system tray (hovering the tray icon shows **Kikite Global Hotkeys**).

## Start Automatically with Windows

1. Press `Win+R`, type `shell:startup`, and press **Enter** to open your Startup folder (`%APPDATA%\Microsoft\Windows\Start Menu\Programs\Startup`).
2. Right-click `kikite-hotkeys.ahk` -> **Create shortcut** (or drag it into the Startup folder while holding `Alt`).
3. Move the shortcut into the Startup folder. It will launch silently on every Windows login.

## Default Hotkeys

| Shortcut | Action |
| --- | --- |
| `Media Play/Pause` | Toggle play / pause |
| `Media Next` | Next track |
| `Media Previous` | Previous track / restart track |
| `Media Stop` | Stop playback and reset position to 0 |
| `Ctrl+Alt+S` | Star / unstar current track |
| `Ctrl+Alt+M` | Show / hide Kikite window |
| `Ctrl+Alt+Right` | Seek forward `+10s` |
| `Ctrl+Alt+Left` | Seek backward `-10s` |
| `Ctrl+Alt+Up` | Increase Kikite volume by `+5%` |
| `Ctrl+Alt+Down` | Decrease Kikite volume by `-5%` |
| `Ctrl+Alt+H` | Toggle shuffle |
| `Ctrl+Alt+R` | Cycle repeat mode (`off` -> `all` -> `one`) |

## Customizing Bindings

Open `kikite-hotkeys.ahk` in any text editor, adjust the bindings at the bottom, and reload the script (right-click the tray icon -> **Reload Script**).

### Common Modifiers

| Symbol | Key |
| --- | --- |
| `^` | `Ctrl` |
| `!` | `Alt` |
| `+` | `Shift` |
| `#` | `Win` |
| `~` | Pass-through (do not block other apps from also seeing the key) |

### Examples

```autohotkey
; Exclusively capture media keys for Kikite (remove leading "~")
Media_Play_Pause::SendKikiteControl("togglePlayPause")

; Finer 2% volume steps or larger 30s seek jumps
^!PgUp::AdjustKikiteVolume(0.02)
^!PgDn::AdjustKikiteVolume(-0.02)
^+!Right::SendKikiteControl("seekRelative", "30000")

; Explicitly set repeat mode, playback speed, or raise window
^!1::SendKikiteControl("repeat", '"one"')
^!0::SendKikiteControl("speed", "1.0")
^!k::SendKikiteControl("raiseWindow")
```

> **Note:** String values passed to `SendKikiteControl` must be valid JSON strings (e.g. `'"one"'`), while numbers and booleans are passed unquoted (e.g. `"10000"`, `"1.25"`, `"true"`).
