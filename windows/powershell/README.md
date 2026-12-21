# PowerShell Module (`KikiteIpc.psm1`)

Native **Windows PowerShell 5.1+** and **PowerShell 7+** client module for controlling and streaming live state from Kikite Desktop over IPC v1 — zero Python, zero external dependencies.

Auto-discovers `%LOCALAPPDATA%\kikite\ipc.json`, honors `KIKITE_IPC_URL`, and falls back to `http://127.0.0.1:47823`.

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

`Watch-KikiteState` opens a zero-polling Server-Sent Events (SSE) stream to `/events` using `System.Net.Http.HttpClient` and yields parsed state objects to the pipeline as playback changes:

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

> **Tip — ultra-fast (<2 ms) hotkeys & Stream Deck actions:** Spawning a fresh PowerShell process takes ~150–300 ms per keypress. For zero-latency hotkeys or Stream Deck buttons, prefer the native **`kikite-ctl.exe`** binary (e.g., `kikite-ctl.exe play-pause`, `kikite-ctl.exe star`, `kikite-ctl.exe seek-by +10000`) or the [AutoHotkey v2 script](../autohotkey/README.md), both of which complete in under 2 ms with no shell startup overhead.

## Exported Functions

| Function | Endpoint / Purpose |
| --- | --- |
| `Get-KikiteIpcUrl` | Resolves IPC base URL (`-Url` -> `KIKITE_IPC_URL` -> `%LOCALAPPDATA%\kikite\ipc.json` -> default) |
| `Get-KikiteHealth` | `GET /health` liveness and protocol check |
| `Get-KikiteState` | `GET /state` current playback snapshot |
| `Get-KikiteLivePosition` | Client-side interpolated playback position in ms (accepts pipeline input) |
| `Watch-KikiteState` | `GET /events` zero-polling SSE stream (`-Reconnect`, `-MaxEvents`) |
| `Send-KikiteControl` | `POST /control` playback, volume, seek, shuffle, repeat, star, and window actions |
| `Save-KikiteCover` | `GET /cover` saves current or specified track artwork to disk |
| `Get-KikiteLyrics` | `GET /lyrics` returns OpenSubsonic `StructuredLyrics` objects |

## Running Tests

Unit tests use [Pester v5](https://pester.dev/):

```powershell
Install-Module Pester -Scope CurrentUser -MinimumVersion 5.0.0 -Force
Invoke-Pester .\KikiteIpc.Tests.ps1 -Output Detailed
```
