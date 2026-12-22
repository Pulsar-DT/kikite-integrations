**English** | [简体中文](README.zh-CN.md)

# `denial_kikite`

A Denial desktop compositor plugin that integrates **[Kikite](https://github.com/Pulsar-DT/kikite)** playback, synced lyrics, album artwork, quick controls, and library search directly into the Denial shell.

Now-playing metadata and status indicators observe Kikite's MPRIS service (`org.mpris.MediaPlayer2.kikite`) through Denial's media service, while playback controls, synced lyrics, cover art, and library search talk to **Kikite Desktop IPC Protocol (`v1`)** (`GET /events`, `GET /cover`, `GET /lyrics`, `GET /search`, and `POST /control` including `playTrack`).

See [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the full IPC v1 specification.

## Contributions

- **Now-Playing Surfaces & Controls** (MPRIS state + IPC `POST /control` for `previous`, `togglePlayPause`, `next`):
  - `ShellSurface` (`denial_kikite.desktop_widget`) — desktop now-playing card with progress bar and playback controls.
  - `ShellDashboardCard` (`denial_kikite.dashboard_card`) — compact now-playing card in the dashboard.
  - `ShellLockWidget` (`denial_kikite.lock_widget`) — now-playing card with controls on the lock screen.
- **IPC SSE Surfaces:**
  - `ShellSurface` (`denial_kikite.lyrics_overlay`, `aboveWindows` layer) — synced lyrics overlay streaming `GET /events` (SSE) and `GET /lyrics?trackId=<id>` with client-side position interpolation (`positionUpdatedAtMs` + `speed`).
  - `ShellSurface` (`denial_kikite.cover_visualizer`, `desktop` layer) — cover-art surface streaming `GET /events` and loading artwork via `GET /cover?trackId=<id>`.
- **Quick Controls & Shell Actions** (`POST /control`):
  - `ShellQuickTile` (`denial_kikite.quick_tile`) — shows Kikite's current track and toggles play/pause on activation.
  - `ShellAction` (×3) — `Kikite: Play/Pause`, `Kikite: Next Track`, and `Kikite: Previous Track`.
- **Launcher Search:**
  - `ShellLauncherSource` (`denial_kikite.launcher_source`) — searches Kikite's active OpenSubsonic library via `GET /search?q=<query>` and plays selected tracks via `POST /control` (`{"action":"playTrack","trackId":"<id>"}`).
- **Status Bar & Window Rules:**
  - `ShellStatusMark` (`denial_kikite.status_mark`) — playing/paused indicator in the status bar.
  - `ShellWindowRules` — opens Kikite (`com.pulsar.kikite`) floating at `1100×720`.

Surfaces and indicators hide automatically when Kikite is not the active player or its IPC server is unreachable.

## Endpoint Discovery

The plugin resolves Kikite's IPC base URL in this order:

1. `KIKITE_IPC_URL` environment variable
2. `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`)
3. Default loopback URL `http://127.0.0.1:47823`

## Build & Install

`denial_kikite` is built from source via `denial-plugin-manager` (from inside the `denial/` directory of this repository):

```sh
denial-plugins prepare
denial-plugins add "$PWD"
denial-plugins apply
```
