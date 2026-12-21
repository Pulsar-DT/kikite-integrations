# denial_kikite

A [Denial](../denial) plugin that surfaces [Kikite](../../../go/music/kikite)
playback in the Denial desktop. Read-only surfaces use Denial's MPRIS bridge;
the lyrics overlay streams Kikite's IPC Protocol v1 (`GET /events`,
`GET /lyrics`) over loopback HTTP with client-side position interpolation.

## Contributions

- `ShellSurface` — now-playing widget on the main desktop, plus a synced
  lyrics overlay (`aboveWindows` layer) fed by Kikite IPC SSE.
- `ShellDashboardCard` — now-playing in the dashboard.
- `ShellLockWidget` — now-playing on the lock screen.
- `ShellWindowRules` — opens Kikite windows floating at a fixed size.
- `ShellStatusMark` — playing/paused indicator in the status bar.

All hide themselves when Kikite is not the active player or IPC is unreachable.

## Build & install

From a Denial checkout, or with the installed `denial-plugin-manager`:

```sh
denial-plugins prepare
denial-plugins add "$PWD"
denial-plugins apply
```

## Integration ideas not yet implemented

- `ShellQuickTile` / `ShellAction` — play/pause/next controls. Blocked:
  `activate(WidgetRef)` and `invoke` lack a `BuildContext`/`WidgetRef` to
  reach `ShellServicesScope`; needs a ref captured at build time.
- `ShellLauncherSource` — search Kikite's library via its OpenSubsonic API.
- Cover-art visualizer surface driven by Kikite's audio analyser.
