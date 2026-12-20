# `kikite-ctl` CLI

Zero-dependency Python 3 CLI for inspecting and controlling Kikite Desktop on **Linux, macOS, and Windows**.

## Install

```bash
chmod +x kikite-ctl
# Linux / macOS: symlink into PATH
ln -s "$(pwd)/kikite-ctl" ~/.local/bin/kikite-ctl
```

On Windows, run with `python kikite-ctl <command>`.

## Examples

```bash
kikite-ctl status
kikite-ctl --json status
kikite-ctl --json watch
kikite-ctl play-pause
kikite-ctl seek 30000
kikite-ctl seek-by +10000
kikite-ctl volume 75%
kikite-ctl repeat one
kikite-ctl shuffle on
kikite-ctl star
kikite-ctl cover -o /tmp/cover.jpg
kikite-ctl lyrics
```
