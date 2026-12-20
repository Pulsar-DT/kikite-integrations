# PowerShell Module (`KikiteIpc.psm1`)

Native Windows PowerShell / PowerShell 7 module for controlling and inspecting Kikite Desktop over IPC v1.

## Usage

```powershell
Import-Module .\KikiteIpc.psm1

# Inspect playback state (auto-discovers %LOCALAPPDATA%\kikite\ipc.json)
$state = Get-KikiteState
"$($state.track.artist) - $($state.track.title) (playing: $($state.playing))"

# Playback & window controls
Send-KikiteControl -Action togglePlayPause
Send-KikiteControl -Action next
Send-KikiteControl -Action volume -Value 0.65
Send-KikiteControl -Action repeat -Value 'one'
Send-KikiteControl -Action toggleStar
Send-KikiteControl -Action toggleWindow

# Export current album art & lyrics
Save-KikiteCover -OutFile "$env:TEMP\kikite-cover.jpg"
Get-KikiteLyrics | ConvertTo-Json -Depth 5
```

## Stream Deck / Shortcut One-Liner

```powershell
pwsh -NoProfile -WindowStyle Hidden -Command "Import-Module C:\path\to\KikiteIpc.psm1; Send-KikiteControl -Action toggleStar"
```
