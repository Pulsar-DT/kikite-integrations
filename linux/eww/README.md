# Eww Integration

Eww (ElKowars wacky widgets) is a Yuck-based widget system for Wayland/X11. This integration streams live updates with `kikite-waybar` via `deflisten` (zero polling) or queries snapshots with `kikite-ctl status --json`.

## Setup

Add to your Eww config (`~/.config/eww/eww.yuck`):

### Recommended: Zero-polling streaming with `deflisten`

```yuck
(deflisten kikite-line
  :initial '{"text":"","tooltip":"Kikite is not playing","class":["stopped"],"alt":"stopped"}'
  "kikite-waybar --ascii")

(defwidget kikite []
  (eventbox
    :onclick "kikite-ctl play-pause"
    :onrightclick "kikite-ctl next"
    :onmiddleclick "kikite-ctl star"
    (label :text {kikite-line.text}
           :tooltip {kikite-line.tooltip})))
```

### Alternative: Polling with `defpoll`

```yuck
(defpoll kikite-state :interval "1s"
  :initial "{}"
  "kikite-ctl status --json")

(defwidget kikite []
  (eventbox :onclick "kikite-ctl play-pause"
    (label :text {kikite-state.track != "null" ? "${kikite-state.track.artist} — ${kikite-state.track.title}" : ""}
           :tooltip "Click to play/pause")))
```

## Controls

Eww `eventbox` widgets support `:onclick`, `:onrightclick`, `:onmiddleclick`, and `:onscroll` directly in Yuck.

See [`cmd/kikite-ctl/`](../../cmd/kikite-ctl/) for all available commands.
