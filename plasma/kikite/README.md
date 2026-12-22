**English** | [简体中文](README.zh-CN.md)

# Kikite Plasma 6 Widget

KDE Plasma 6 plasmoid (`org.kikite.plasmoid`) for **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop displaying the current track with album cover art, playback progress bar, and Plasma-themed media controls.

## Features

- **Now-playing card:** Shows 64×64 track cover art (when `track.coverPath` is cached locally by Kikite), track title, themed artist subtitle, and a live progress bar.
- **Themed playback controls:** Previous, Play/Pause, and Next `ToolButton` controls sent over `POST /control`.
- **Panel status integration:** Updates the plasmoid icon (`media-playback-start` / `media-playback-pause`) and transitions between `ActiveStatus` while playing and `PassiveStatus` when paused/idle.

## Install

### Option 1: Prebuilt `.plasmoid` package (recommended)

Download `kikite-plasma-<version>.plasmoid` from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release or a pinned `plasma/v*` tag on [GitHub Releases](https://github.com/Pulsar-DT/kikite-integrations/releases):

```bash
# Newest build from rolling `latest` via GitHub CLI:
gh release download latest -R Pulsar-DT/kikite-integrations -p 'kikite-plasma-*.plasmoid'
kpackagetool6 --type Plasma/Applet --install kikite-plasma-*.plasmoid

# Or download an exact versioned tag with curl:
VER=v0.0.1
curl -fsSLO "https://github.com/Pulsar-DT/kikite-integrations/releases/download/plasma/${VER}/kikite-plasma-${VER}.plasmoid"
kpackagetool6 --type Plasma/Applet --install "kikite-plasma-${VER}.plasmoid"
```

To upgrade an existing installation, replace `--install` with `--upgrade`.

### Option 2: Install from source checkout

From `plasma/kikite/`:

```bash
kpackagetool6 --type Plasma/Applet --install .
# Or upgrade:
kpackagetool6 --type Plasma/Applet --upgrade .
```

Then right-click your panel or desktop → **Add Widgets** → search **Kikite**.

## Remove

```bash
kpackagetool6 --type Plasma/Applet --remove org.kikite.plasmoid
```

## Requirements & Notes

- **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop running with the local IPC server enabled (default `http://127.0.0.1:47823`; see [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md)).
- KDE Plasma 6 (`X-Plasma-API-Minimum-Version: 6.0`). You can preview the applet standalone with `plasmoidviewer -a org.kikite.plasmoid`.
- The widget polls `GET /state` once per second and sends control commands via `POST /control` against `http://127.0.0.1:47823` (configurable via the `ipcUrl` property in [`contents/ui/main.qml`](./contents/ui/main.qml)).
