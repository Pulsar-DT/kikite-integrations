# Kikite Plasma Widget

KDE Plasma 6 plasmoid showing Kikite's now-playing state with playback controls.

## Install

```bash
kpackagetool6 --type Plasma/Applet --install .
```

Then right-click your panel → **Add Widgets** → search "Kikite".

## Update

```bash
kpackagetool6 --type Plasma/Applet --upgrade .
```

## Remove

```bash
kpackagetool6 --type Plasma/Applet --remove org.kikite.plasmoid
```

## Requirements

- Kikite running with the IPC server enabled (default on desktop).
- Plasma 6 (`plasmoidviewer` for headless testing).

The widget polls `GET /state` once per second and sends controls via `POST /control`.