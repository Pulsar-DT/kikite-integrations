# Raycast Integration

Raycast is a TypeScript/React extension system for macOS. This integration uses `kikite-ctl` via Raycast's `ShellScript` API.

## Setup

Create a Raycast extension directory (`~/.raycast/extensions/kikite/` or install from source):

```bash
mkdir -p ~/.raycast/extensions/kikite
cd ~/.raycast/extensions/kikite
npm init -y
npm install @raycast/api @raycast/utils
```

Create `package.json`:

```json
{
  "name": "kikite",
  "title": "Kikite",
  "description": "Control Kikite music player",
  "icon": "/icon.png",
  "commands": [
    {
      "name": "play-pause",
      "title": "Play/Pause",
      "mode": "background"
    },
    {
      "name": "next",
      "title": "Next Track",
      "mode": "background"
    },
    {
      "name": "status",
      "title": "Now Playing",
      "mode": "view"
    }
  ]
}
```

Create `play-pause.tsx`:

```tsx
import { ShellScript } from "@raycast/api";

export default async function () {
  await ShellScript.run("kikite-ctl play-pause");
}
```

Create `status.tsx`:

```tsx
import { ShellScript, List } from "@raycast/api";

export default async function () {
  const output = await ShellScript.run("kikite-ctl status --json");
  const state = JSON.parse(output);
  if (!state.track) {
    return <List.EmptyView title="Kikite is not playing" />;
  }
  return (
    <List>
      <List.Item
        title={state.track.title}
        subtitle={state.track.artist}
        accessories={[{ text: state.playing ? "▶" : "⏸" }]}
      />
    </List>
  );
}
```

## Controls

Raycast commands can be bound to hotkeys or invoked from the command palette. See [`cmd/kikite-ctl/`](../../cmd/kikite-ctl/) for all available commands.
