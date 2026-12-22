**English** | [简体中文](README.zh-CN.md)

# Quickshell Integration

Quickshell is a QML-based Wayland shell. This integration streams live state from **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop using `kikite-waybar` (Waybar-formatted SSE JSON) or `kikite-ctl watch --json` (raw IPC v1 state JSON) as subprocesses.

## Prerequisites

Install `kikite-ctl` (and `kikite-waybar` if using the pre-formatted stream) onto your `PATH` from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release, per-integration releases (`kikite-ctl/v*`, `kikite-waybar/v*`), or `make install`. See [`cli/README.md`](../../cli/README.md) and [`linux/waybar/README.md`](../waybar/README.md).

## Setup

Add to your Quickshell config (`~/.config/quickshell/shell.qml` or similar):

```qml
import QtQuick
import qs.services

Process {
    id: kikite
    command: ["kikite-waybar"]  // or ["kikite-ctl", "watch", "--json"]
    onStdoutChanged: {
        // Parse JSON lines from stdout
        const lines = stdout.toString().trim().split("\n")
        for (const line of lines) {
            if (!line) continue
            const state = JSON.parse(line)
            // Update your UI with state.text, state.tooltip, state.class
        }
    }
}
```

Or use `kikite-ctl watch --json` for raw IPC v1 state JSON:

```qml
Process {
    id: kikite
    command: ["kikite-ctl", "watch", "--json"]
    onStdoutChanged: {
        const state = JSON.parse(stdout.toString().trim())
        // state.playing, state.track.title, state.track.artist, etc.
    }
}
```

## Controls

Bind keys or click handlers to `kikite-ctl` commands:

```qml
MouseArea {
    onClicked: Process.start(["kikite-ctl", "play-pause"])
}
```

See [`cli/README.md`](../../cli/README.md) for all available `kikite-ctl` commands and [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the IPC v1 payload schema.
