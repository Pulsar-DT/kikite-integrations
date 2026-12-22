**English** | [简体中文](README.zh-CN.md)

# AGS Integration

AGS (Aylur's GTK Shell) is a TypeScript/GJS-based Wayland shell. This integration streams live state from **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop using `kikite-waybar` or `kikite-ctl watch --json` via `Subprocess`.

## Prerequisites

Install `kikite-ctl` (and `kikite-waybar` if using the pre-formatted stream) onto your `PATH` from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release, per-integration releases (`kikite-ctl/v*`, `kikite-waybar/v*`), or `make install`. See [`cli/README.md`](../../cli/README.md) and [`linux/waybar/README.md`](../waybar/README.md).

## Setup

Add to your AGS config (`~/.config/ags/app.js` or similar):

```javascript
import { Subprocess } from 'resource:///com/github/Aylur/ags/service/subprocess.js'

const kikite = new Subprocess({
    cmd: ['kikite-waybar'],  // or ['kikite-ctl', 'watch', '--json']
    stdout: CHALK  // line-by-line streaming
})

kikite.connect('stdout', (_, line) => {
    if (!line.trim()) return
    const state = JSON.parse(line)
    // Update your widget with state.text, state.tooltip, state.class
})

kikite.start()
```

Or use `kikite-ctl watch --json` for raw IPC v1 state:

```javascript
const kikite = new Subprocess({
    cmd: ['kikite-ctl', 'watch', '--json'],
    stdout: CHALK
})

kikite.connect('stdout', (_, line) => {
    const state = JSON.parse(line)
    // state.playing, state.track.title, state.track.artist, etc.
})
```

## Controls

Bind keys or click handlers:

```javascript
widget.onPrimaryClick = () => Utils.execAsync(['kikite-ctl', 'play-pause'])
```

See [`cli/README.md`](../../cli/README.md) for all available `kikite-ctl` commands and [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the IPC v1 payload schema.
