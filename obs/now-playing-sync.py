#!/usr/bin/env python3
"""Cross-platform SSE Now-Playing file exporter for OBS Studio (Kikite IPC v1).

Writes atomic text and cover art files to --out-dir whenever Kikite's state changes:
  - now-playing.txt  ("<Artist> — <Title>")
  - title.txt
  - artist.txt
  - album.txt
  - cover.<ext>      (jpg / png / webp; removed or kept empty when stopped)
"""

from __future__ import annotations

import argparse
import json
import os
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any

DEFAULT_URL = "http://127.0.0.1:47823"

CONTENT_TYPE_EXT = {
    "image/jpeg": ".jpg",
    "image/jpg": ".jpg",
    "image/png": ".png",
    "image/webp": ".webp",
    "image/gif": ".gif",
}


def discovery_file_path() -> Path | None:
    if sys.platform.startswith("linux"):
        xdg = os.environ.get("XDG_RUNTIME_DIR", "").strip()
        if xdg:
            return Path(xdg) / "kikite" / "ipc.json"
        home = os.environ.get("HOME", "").strip()
        return Path(home) / ".cache" / "kikite" / "ipc.json" if home else None
    if sys.platform == "darwin":
        home = os.environ.get("HOME", "").strip()
        return (
            Path(home) / "Library" / "Application Support" / "kikite" / "ipc.json"
            if home
            else None
        )
    if sys.platform == "win32":
        base = (os.environ.get("LOCALAPPDATA") or os.environ.get("APPDATA") or "").strip()
        return Path(base) / "kikite" / "ipc.json" if base else None
    return None


def resolve_base_url(explicit_url: str | None = None) -> str:
    if explicit_url:
        return explicit_url.rstrip("/")
    env_url = os.environ.get("KIKITE_IPC_URL", "").strip()
    if env_url:
        return env_url.rstrip("/")
    disc = discovery_file_path()
    if disc and disc.is_file():
        try:
            url = str(json.loads(disc.read_text(encoding="utf-8")).get("url", "")).strip()
            if url:
                return url.rstrip("/")
        except (OSError, ValueError):
            pass
    return DEFAULT_URL


def write_text_atomic(path: Path, text: str) -> None:
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_text(text, encoding="utf-8")
    tmp.replace(path)


def write_bytes_atomic(path: Path, data: bytes) -> None:
    tmp = path.with_suffix(path.suffix + ".tmp")
    tmp.write_bytes(data)
    tmp.replace(path)


def fetch_cover(base_url: str, track_id: str) -> tuple[bytes, str] | None:
    qs = f"?trackId={urllib.parse.quote(track_id)}" if track_id else ""
    try:
        with urllib.request.urlopen(f"{base_url}/cover{qs}", timeout=5) as resp:
            ctype = (resp.headers.get("Content-Type") or "image/jpeg").split(";")[0].strip().lower()
            ext = CONTENT_TYPE_EXT.get(ctype, ".jpg")
            data = resp.read()
            return (data, ext) if data else None
    except (OSError, urllib.error.URLError):
        return None


def sync_state(
    out_dir: Path,
    state: dict[str, Any] | None,
    base_url: str,
    last_track_id: str | None = None,
    clear_when_paused: bool = False,
    cover_filename: str = "cover.jpg",
) -> str | None:
    """Write text & cover files for a given IPC state. Returns the synced track ID (or None)."""
    out_dir.mkdir(parents=True, exist_ok=True)
    track = state.get("track") if isinstance(state, dict) else None
    playing = bool(state.get("playing")) if isinstance(state, dict) else False

    if not isinstance(track, dict) or (clear_when_paused and not playing):
        write_text_atomic(out_dir / "now-playing.txt", "")
        write_text_atomic(out_dir / "title.txt", "")
        write_text_atomic(out_dir / "artist.txt", "")
        write_text_atomic(out_dir / "album.txt", "")
        cover_path = out_dir / cover_filename
        if cover_path.exists():
            try:
                cover_path.unlink()
            except OSError:
                pass
        return None

    title = str(track.get("title") or "")
    artist = str(track.get("artist") or "")
    album = str(track.get("album") or "")
    track_id = str(track.get("id") or f"{artist}-{title}")
    now_playing = f"{artist} — {title}" if artist and title else (title or artist)

    write_text_atomic(out_dir / "now-playing.txt", now_playing)
    write_text_atomic(out_dir / "title.txt", title)
    write_text_atomic(out_dir / "artist.txt", artist)
    write_text_atomic(out_dir / "album.txt", album)

    if track_id != last_track_id:
        cover = fetch_cover(base_url, track_id)
        if cover is not None:
            data, _ext = cover
            write_bytes_atomic(out_dir / cover_filename, data)

    return track_id


def run(out_dir: Path, explicit_url: str | None, clear_when_paused: bool) -> int:
    last_track_id: str | None = None
    backoff = 1.0

    while True:
        base_url = resolve_base_url(explicit_url)
        try:
            req = urllib.request.Request(
                f"{base_url}/events",
                headers={"Accept": "text/event-stream"},
            )
            with urllib.request.urlopen(req, timeout=60) as resp:
                backoff = 1.0
                event_name = "message"
                data_lines: list[str] = []
                for raw_line in resp:
                    line = raw_line.decode("utf-8", errors="replace").rstrip("\r\n")
                    if not line:
                        if data_lines:
                            raw = "\n".join(data_lines)
                            data_lines.clear()
                            if event_name == "state":
                                try:
                                    state = json.loads(raw)
                                except ValueError:
                                    state = None
                                last_track_id = sync_state(
                                    out_dir,
                                    state,
                                    base_url,
                                    last_track_id=last_track_id,
                                    clear_when_paused=clear_when_paused,
                                )
                        event_name = "message"
                        continue
                    if line.startswith(":"):
                        continue
                    if line.startswith("event:"):
                        event_name = line[6:].strip()
                    elif line.startswith("data:"):
                        data_lines.append(line[5:].lstrip())
        except KeyboardInterrupt:
            return 0
        except Exception:
            last_track_id = sync_state(out_dir, None, base_url, last_track_id=last_track_id)
            time.sleep(backoff)
            backoff = min(5.0, backoff * 1.5)


def main() -> int:
    parser = argparse.ArgumentParser(
        description="Sync Kikite Desktop Now-Playing metadata & cover art to files for OBS."
    )
    parser.add_argument(
        "--out-dir",
        default="./kikite-obs",
        help="Output directory for text files and cover.jpg (default: ./kikite-obs)",
    )
    parser.add_argument("--url", help="Override Kikite IPC URL")
    parser.add_argument(
        "--clear-when-paused",
        action="store_true",
        help="Clear text files and remove cover.jpg whenever playback is paused",
    )
    args = parser.parse_args()
    return run(Path(args.out_dir), args.url, args.clear_when_paused)


if __name__ == "__main__":
    raise SystemExit(main())
