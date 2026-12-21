# Eww Integration

Eww (ElWm Widget Wrapper) is a YAML-based Wayland widget system. This integration uses `kikite-waybar` or `kikite-ctl watch` via `defpoll` or `define` with `shell`.

## Setup

Add to your Eww config (`~/.config/eww/eww.yuck`):

```yuck
(defpoll kikite-state :interval "1s"
  :initial ""
  :type "string"
  "kikite-ctl status --json")

(defwidget kikite []
  (box :class "kikite-widget"
    (label :text {kikite-state}
           :tooltip "Click to play/pause"
           :onclick "kikite-ctl play-pause"))))
```

Or stream live updates with `kikite-waybar`:

```yuck
(defpoll kikite-line :interval "0s"
  :initial ""
  :type "string"
  "kikite-waybar | head -n 1")

(defwidget kikite []
  (box :class "kikite-widget"
    (label :text {JSON.parse(kikite-line).text}
           :tooltip {JSON.parse(kikite-line).tooltip}
           :onclick "kikite-ctl play-pause")))
```

## Controls

Eww widgets support `:onclick`, `:onrightclick`, `:onmiddleclick`, and `:onscroll` directly in YAML.

See [`cmd/kikite-ctl/`](../../cmd/kikite-ctl/) for all available commands.
