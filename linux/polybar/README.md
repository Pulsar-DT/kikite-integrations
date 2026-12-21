# Polybar Module

Native Go SSE Polybar `tail = true` daemon (`kikite-polybar`) for Kikite Desktop — zero polling, zero Python dependencies, automatic IPC discovery and reconnection.

## Setup

1. Build and install `kikite-polybar` and `kikite-ctl` into `~/.local/bin` (ensure `~/.local/bin` is on your `PATH`):

   ```bash
   make install
   ```

2. Add this block to your `~/.config/polybar/config.ini` and include `kikite` in `modules-left`, `modules-center`, or `modules-right`:

   ```ini
   [module/kikite]
   type = custom/script
   exec = kikite-polybar
   tail = true
   click-left = kikite-ctl play-pause
   click-right = kikite-ctl next
   click-middle = kikite-ctl star
   scroll-up = kikite-ctl volume +5%
   scroll-down = kikite-ctl volume -5%
   ```

   If you prefer seeking on scroll instead of volume adjustment, swap `scroll-up` / `scroll-down` to `kikite-ctl seek-by +5000` / `kikite-ctl seek-by -5000`.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--max-len <n>` | `48` | Maximum `Artist — Title` label length in characters (`0` disables truncation) |
| `--url <url>` | auto | Override Kikite IPC HTTP base URL |
| `--socket <path>` | auto | Override Kikite IPC Unix domain socket path |
| `--version` | — | Print version and exit |
