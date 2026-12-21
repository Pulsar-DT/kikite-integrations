# Quickshell Integration

Quickshell is a QML-based Wayland shell. This integration uses `kikite-waybar` (SSE streamer) or `kikite-ctl watch --json` (JSON streamer) as subprocesses.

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

Or use `kikite-ctl watch --json` for raw state JSON:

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

See [`cmd/kikite-ctl/`](../../cmd/kikite-ctl/) for all available commands.
