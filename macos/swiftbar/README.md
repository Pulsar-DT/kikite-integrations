# SwiftBar Integration

SwiftBar is a macOS menu bar app that runs shell scripts. This integration uses `kikite-ctl` or `kikite-waybar` directly.

## Setup

Install SwiftBar from [swiftbar.app](https://swiftbar.app) or `brew install swiftbar`.

Create a plugin script (`~/Library/Application Support/SwiftBar/kikite.5s.sh`):

```bash
#!/bin/bash
# <bitbar.title>Kikite</bitbar.title>
# <bitbar.version>v1.0</bitbar.version>
# <bitbar.author>Kikite</bitbar.author>
# <bitbar.desc>Now playing from Kikite</bitbar.desc>

state=$(kikite-ctl status --json 2>/dev/null)
if [ -z "$state" ]; then
  echo "⏸ | color=gray"
  echo "---"
  echo "Kikite not running | color=gray"
  exit 0
fi

playing=$(echo "$state" | jq -r '.playing')
title=$(echo "$state" | jq -r '.track.title // "Unknown"')
artist=$(echo "$state" | jq -r '.track.artist // "Unknown"')

if [ "$playing" = "true" ]; then
  icon="▶"
  color="green"
else
  icon="⏸"
  color="orange"
fi

echo "$icon $title | color=$color"
echo "---"
echo "$artist"
echo "---"
echo "Play/Pause | bash='kikite-ctl play-pause' terminal=false"
echo "Next | bash='kikite-ctl next' terminal=false"
echo "Previous | bash='kikite-ctl previous' terminal=false"
```

Make executable:

```bash
chmod +x ~/Library/Application\ Support/SwiftBar/kikite.5s.sh
```

SwiftBar runs the script every 5 seconds (adjust filename suffix). The `|` separator creates menu items; `bash=` runs commands on click.

## Controls

SwiftBar menu items support `bash=`, `osascript=`, and `href=` for actions. See [`cmd/kikite-ctl/`](../../cmd/kikite-ctl/) for all available commands.
