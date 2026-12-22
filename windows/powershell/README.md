**English** | [简体中文](README.zh-CN.md)

# PowerShell Module (`KikiteIpc.psm1`)

Native **Windows PowerShell 5.1+** and **PowerShell 7+** client module for controlling and streaming live state from **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop over IPC Protocol `v1` — zero Python, zero external dependencies.

Auto-discovers `%LOCALAPPDATA%\kikite\ipc.json` (fallback `%APPDATA%\kikite\ipc.json`), honors `KIKITE_IPC_URL`, bypasses system/VPN proxies for SSE streaming (`UseProxy = $false`), and falls back to `http://127.0.0.1:47823`.

See [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the full IPC v1 specification.

## Download

Grab `kikite-windows-scripts-<version>.zip` (bundles both `powershell/` and `autohotkey/`) from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or a pinned `windows-scripts/v*` tag on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

```powershell
# Download an exact versioned tag:
$ver = "v0.0.1"
Invoke-WebRequest -Uri "https://github.com/Pulsar-DT/kikite-integrations/releases/download/windows-scripts/$ver/kikite-windows-scripts-$ver.zip" -OutFile "kikite-windows-scripts.zip"
Expand-Archive kikite-windows-scripts.zip -DestinationPath "$env:LOCALAPPDATA\Programs\kikite-windows-scripts" -Force
```

## Quick Start

```powershell
Import-Module .\KikiteIpc.psm1

# Inspect playback state
$state = Get-KikiteState
"$($state.track.artist) - $($state.track.title) (playing: $($state.playing))"

# Playback & window controls
Send-KikiteControl -Action togglePlayPause
Send-KikiteControl -Action next
Send-KikiteControl -Action volume -Value 0.65
Send-KikiteControl -Action repeat -Value 'one'
Send-KikiteControl -Action shuffle
Send-KikiteControl -Action toggleStar
Send-KikiteControl -Action playTrack -Value '<trackId>'
Send-KikiteControl -Action toggleWindow

# Export current album art & synced lyrics
Save-KikiteCover -OutFile "$env:TEMP\kikite-cover.jpg"
Get-KikiteLyrics | ConvertTo-Json -Depth 5
```

## Live Progress Without Polling (`Get-KikiteLivePosition`)

`Get-KikiteLivePosition` computes the interpolated playback position in milliseconds from `positionMs`, `positionUpdatedAtMs`, `speed`, and `durationMs`:

```powershell
$state = Get-KikiteState
$posMs = Get-KikiteLivePosition -State $state
$pos = [TimeSpan]::FromMilliseconds($posMs).ToString('mm\:ss')
$dur = [TimeSpan]::FromMilliseconds($state.durationMs).ToString('mm\:ss')
"$($state.track.title) [$pos / $dur]"
```

You can also pipe a state snapshot directly:

```powershell
Get-KikiteState | Get-KikiteLivePosition
```

## Real-Time Streaming (`Watch-KikiteState`)

`Watch-KikiteState` opens a zero-polling Server-Sent Events (SSE) stream to `GET /events` using `System.Net.Http.HttpClient` (with `UseProxy = $false` so VPN or corporate proxies never intercept loopback traffic) and yields parsed state objects to the pipeline as playback changes:

```powershell
# Print track changes live (press Ctrl+C to stop)
Watch-KikiteState | ForEach-Object {
    if ($_.track) {
        $icon = if ($_.playing) { '>' } else { '||' }
        $pos  = [TimeSpan]::FromMilliseconds((Get-KikiteLivePosition -State $_)).ToString('mm\:ss')
        Write-Host "$icon $($_.track.artist) - $($_.track.title) ($pos)"
    } else {
        Write-Host 'Idle'
    }
}

# Stay connected across Kikite restarts
Watch-KikiteState -Reconnect -ReconnectDelayMs 2000 | ForEach-Object {
    # Update a local file, widget, or status bar on every state change
    if ($_.track) {
        "$($_.track.artist) - $($_.track.title)" | Set-Content "$env:TEMP\kikite-now-playing.txt" -Encoding UTF8
    }
}
```

## Stream Deck / Shortcut One-Liners

Use **System -> Open** in Elgato Stream Deck (or a Windows shortcut):

```powershell
# PowerShell 7 (pwsh)
pwsh -NoProfile -WindowStyle Hidden -Command "Import-Module 'C:\path\to\KikiteIpc.psm1'; Send-KikiteControl -Action toggleStar"

# Built-in Windows PowerShell 5.1
powershell.exe -NoProfile -WindowStyle Hidden -Command "Import-Module 'C:\path\to\KikiteIpc.psm1'; Send-KikiteControl -Action togglePlayPause"

# Seek forward 15 seconds
pwsh -NoProfile -WindowStyle Hidden -Command "Import-Module 'C:\path\to\KikiteIpc.psm1'; Send-KikiteControl -Action seekRelative -Value 15000"
```

> **Tip — ultra-fast (<2 ms) hotkeys & Stream Deck actions:** Spawning a fresh PowerShell process takes ~150–300 ms per keypress. For zero-latency hotkeys or Stream Deck buttons, prefer the native **`kikite-ctl.exe`** binary ([`cli/README.md`](../../cli/README.md)) or the [AutoHotkey v2 script](../autohotkey/README.md), both of which complete in under 2 ms with no shell startup overhead.

## Exported Functions

| Function | Endpoint / Purpose |
| --- | --- |
| `Get-KikiteIpcUrl` | Resolves IPC base URL (`-Url` -> `KIKITE_IPC_URL` -> `%LOCALAPPDATA%\kikite\ipc.json` -> `%APPDATA%\kikite\ipc.json` -> default) |
| `Get-KikiteHealth` | `GET /health` liveness and protocol check |
| `Get-KikiteState` | `GET /state` current playback snapshot |
| `Get-KikiteLivePosition` | Client-side interpolated playback position in ms (accepts pipeline input) |
| `Watch-KikiteState` | `GET /events` zero-polling SSE stream (`-Reconnect`, `-ReconnectDelayMs`, `-MaxEvents`) |
| `Send-KikiteControl` | `POST /control` playback, volume, seek, shuffle, repeat, speed, `toggleStar`, `playTrack`, and window actions |
| `Save-KikiteCover` | `GET /cover` saves current or specified track artwork to disk |
| `Get-KikiteLyrics` | `GET /lyrics` returns OpenSubsonic `StructuredLyrics` objects |

## Running Tests

Unit tests use [Pester v5](https://pester.dev/):

```powershell
Install-Module Pester -Scope CurrentUser -MinimumVersion 5.0.0 -Force
Invoke-Pester .\KikiteIpc.Tests.ps1 -Output Detailed
```
