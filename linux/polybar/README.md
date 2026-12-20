# Polybar Module

Add this block to your `~/.config/polybar/config.ini`:

```ini
[module/kikite]
type = custom/script
exec = python3 ~/.config/polybar/scripts/kikite-polybar.py
tail = true
click-left = kikite-ctl play-pause
click-right = kikite-ctl next
click-middle = kikite-ctl star
scroll-up = kikite-ctl seek-by +5000
scroll-down = kikite-ctl seek-by -5000
```
