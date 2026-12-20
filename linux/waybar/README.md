# Waybar Module

Live SSE Waybar module for Kikite Desktop — updates instantaneously on track, play/pause, favorite, or Listen-Along changes with zero polling.

## Setup

1. Install `kikite-ctl` into your `PATH` (see [`../../cli/`](../../cli/)).
2. Copy `kikite-waybar.py` to `~/.config/waybar/scripts/kikite-waybar.py` and make it executable (`chmod +x`).
3. Merge [`config.jsonc`](./config.jsonc) into `~/.config/waybar/config.jsonc` and add `"custom/kikite"` to `modules-left`, `modules-center`, or `modules-right`.

## CSS Classes

- `.playing` / `.paused` / `.stopped`
- `.starred` (added when the current track is favorited)
