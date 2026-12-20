# OBS Studio Now-Playing Sync

A cross-platform (Linux, macOS, Windows) zero-dependency SSE watcher that atomically writes the current track metadata and album artwork to disk for OBS Studio Text and Image sources.

## Usage

```bash
python3 now-playing-sync.py --out-dir ~/obs-now-playing
```

Optional flags:

- `--clear-when-paused` — blanks the text files and removes `cover.jpg` whenever playback is paused.
- `--url http://127.0.0.1:47823` — override automatic `ipc.json` discovery.

## Generated Files

| File | Contents |
| --- | --- |
| `now-playing.txt` | `<Artist> — <Title>` |
| `title.txt` | Track title |
| `artist.txt` | Track artist |
| `album.txt` | Album name |
| `cover.jpg` | Current track artwork (atomically replaced only when the track changes) |

## OBS Studio Setup

1. Add a **Text (FreeType 2 / GDI+)** source, check **Read from file**, and point it to `now-playing.txt` (or separate sources for `title.txt` / `artist.txt`).
2. Add an **Image** source pointing to `cover.jpg`. OBS automatically reloads the image whenever the file is atomically replaced.
