# AGS Integration

AGS (Aylur's GTK Shell) is a TypeScript/GJS-based Wayland shell. This integration uses `kikite-waybar` or `kikite-ctl watch` via `Subprocess`.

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

Or use `kikite-ctl watch --json` for raw state:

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

See [`cmd/kikite-ctl/`](../../cmd/kikite-ctl/) for all available commands.
