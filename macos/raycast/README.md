**English** | [简体中文](README.zh-CN.md)

# Raycast Integration (macOS)

Raycast is a TypeScript/React extension system for macOS. This integration controls and inspects **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop using `kikite-ctl` via Raycast's `ShellScript` API.

## Prerequisites

Install `kikite-ctl` onto your `PATH` (for example `/usr/local/bin/kikite-ctl` or `/opt/homebrew/bin/kikite-ctl`) from the pinned rolling [**Latest Integrations**](https://github.com/Pulsar-DT/kikite-integrations/releases/tag/latest) release (`kikite-ctl-<version>-darwin-{arm64,amd64}.tar.gz`), a pinned `kikite-ctl/v*` release, or `make install`. See [`cli/README.md`](../../cli/README.md).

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

Raycast commands can be bound to hotkeys or invoked from the command palette. See [`cli/README.md`](../../cli/README.md) for all available `kikite-ctl` commands and [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the IPC v1 payload schema.
