# SketchyBar Integration (macOS)

A zero-polling SSE helper that updates a SketchyBar item whenever Kikite's playback state changes, with optional album cover art export.

## Setup

1. Install `kikite-ctl` somewhere on your `PATH` (e.g., `/usr/local/bin/kikite-ctl`).
2. Add the item to `~/.config/sketchybar/sketchybarrc`:

```bash
sketchybar --add item kikite right \
           --set kikite \
                 drawing=off \
                 icon.font="SF Pro:Regular:14.0" \
                 label.max_chars=44 \
                 click_script="kikite-ctl play-pause" \
                 script=""
```

3. Start the SSE daemon in the background (for example at the end of `sketchybarrc` or via a LaunchAgent):

```bash
pkill -f kikite-sketchybar.py 2>/dev/null || true
/path/to/kikite-integrations/macos/sketchybar/kikite-sketchybar.py --item kikite &
```

Pass `--cover` if you also want the helper to download `/cover` to `$TMPDIR/kikite-sketchybar/cover.img` and attach it as `background.image`.
