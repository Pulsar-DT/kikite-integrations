# Waybar Module

Native Go SSE Waybar daemon (`kikite-waybar`) for Kikite Desktop — updates instantaneously on track, play/pause, favorite, volume, or Listen-Along changes with zero polling and zero Python dependencies.

- Automatically discovers Kikite via `$XDG_RUNTIME_DIR/kikite/ipc.json` (preferring the Unix domain socket when available) and reconnects cleanly across restarts.
- Escapes Pango markup (`&`, `<`, `>`) in track metadata so titles like `R&B` or `<3` render cleanly.
- Deduplicates consecutive identical state frames to avoid unnecessary Waybar redraws.

## Setup

1. Build and install `kikite-waybar` and `kikite-ctl` into `~/.local/bin` (ensure `~/.local/bin` is on your `PATH`):

   ```bash
   make install
   ```

2. Merge [`config.jsonc`](./config.jsonc) into `~/.config/waybar/config.jsonc` and add `"custom/kikite"` to `modules-left`, `modules-center`, or `modules-right`:

   ```jsonc
   {
     "custom/kikite": {
       "exec": "kikite-waybar",
       "return-type": "json",
       "restart-interval": 5,
       "on-click": "kikite-ctl play-pause",
       "on-click-right": "kikite-ctl next",
       "on-click-middle": "kikite-ctl star",
       "on-scroll-up": "kikite-ctl volume +5%",
       "on-scroll-down": "kikite-ctl volume -5%"
     }
   }
   ```

   If you prefer seeking on scroll instead of volume adjustment, swap `on-scroll-up` / `on-scroll-down` to `kikite-ctl seek-by +5000` / `kikite-ctl seek-by -5000`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--max-len <n>` | `48` | Maximum `Artist — Title` label length in characters (`0` disables truncation) |
| `--ascii` | `false` | Use standard Unicode icons (`▶`/`⏸`/`★`) instead of Nerd Font glyphs |
| `--url <url>` | auto | Override Kikite IPC HTTP base URL |
| `--socket <path>` | auto | Override Kikite IPC Unix domain socket path |
| `--version` | — | Print version and exit |

Without a Nerd Font installed, set `"exec": "kikite-waybar --ascii"`.

## CSS Classes

- `.playing` / `.paused` / `.stopped`
- `.starred` (added when the current track is favorited)

Example `~/.config/waybar/style.css` snippet:

```css
#custom-kikite.stopped {
  opacity: 0;
  padding: 0;
  margin: 0;
}

#custom-kikite.paused {
  opacity: 0.7;
}

#custom-kikite.starred {
  color: #f9e2af;
}
```
