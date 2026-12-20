#!/usr/bin/env python3
"""Live SSE SketchyBar helper for Kikite Desktop IPC v1 (macOS)."""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import tempfile
import time
import urllib.error
import urllib.parse
import urllib.request
from pathlib import Path
from typing import Any

DEFAULT_URL = "http://127.0.0.1:47823"


def resolve_base_url() -> str:
    env_url = os.environ.get("KIKITE_IPC_URL", "").strip()
    if env_url:
        return env_url.rstrip("/")
    disc = Path.home() / "Library" / "Application Support" / "kikite" / "ipc.json"
    if disc.is_file():
        try:
            url = str(json.loads(disc.read_text(encoding="utf-8")).get("url", "")).strip()
            if url:
                return url.rstrip("/")
        except (OSError, ValueError):
            pass
    return DEFAULT_URL


def format_label(state: dict[str, Any] | None, max_len: int = 44) -> tuple[bool, str, str]:
    """Return (drawing, icon, label) for a SketchyBar item."""
    if not state or not isinstance(state.get("track"), dict):
        return False, "", ""
    track = state["track"]
    artist = str(track.get("artist") or "Unknown Artist")
    title = str(track.get("title") or "Unknown Track")
    label = f"{artist} — {title}"
    if len(label) > max_len:
        label = label[: max_len - 1].rstrip() + "…"
    if state.get("starred"):
        label = f"{label} ★"
    icon = "􀊄" if state.get("playing") else "􀊆"
    return True, icon, label


def fetch_cover_to_file(base_url: str, track_id: str, cover_path: Path) -> bool:
    qs = f"?trackId={urllib.parse.quote(track_id)}" if track_id else ""
    try:
        with urllib.request.urlopen(f"{base_url}/cover{qs}", timeout=5) as resp:
            data = resp.read()
        if not data:
            return False
        tmp = cover_path.with_suffix(".tmp")
        tmp.write_bytes(data)
        tmp.replace(cover_path)
        return True
    except (OSError, urllib.error.URLError):
        return False


def update_sketchybar(
    item_name: str,
    state: dict[str, Any] | None,
    cover_path: Path | None = None,
    max_len: int = 44,
) -> list[str]:
    drawing, icon, label = format_label(state, max_len=max_len)
    if not drawing:
        cmd = ["sketchybar", "--set", item_name, "drawing=off"]
    else:
        cmd = [
            "sketchybar",
            "--set",
            item_name,
            "drawing=on",
            f"icon={icon}",
            f"label={label}",
        ]
        if cover_path and cover_path.is_file():
            cmd.extend(
                [
                    f"background.image={cover_path}",
                    "background.image.drawing=on",
                ]
            )
    return cmd


def run(item_name: str, max_len: int, with_cover: bool) -> int:
    cover_dir = Path(tempfile.gettempdir()) / "kikite-sketchybar"
    cover_dir.mkdir(parents=True, exist_ok=True)
    cover_path = cover_dir / "cover.img"
    last_track_id: str | None = None
    backoff = 1.0

    while True:
        base_url = resolve_base_url()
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
                                track = state.get("track") if isinstance(state, dict) else None
                                track_id = str(track.get("id", "")) if isinstance(track, dict) else ""
                                active_cover: Path | None = None
                                if with_cover and track_id:
                                    if track_id != last_track_id:
                                        if fetch_cover_to_file(base_url, track_id, cover_path):
                                            last_track_id = track_id
                                    if cover_path.is_file():
                                        active_cover = cover_path
                                elif not track_id:
                                    last_track_id = None
                                cmd = update_sketchybar(
                                    item_name,
                                    state,
                                    cover_path=active_cover,
                                    max_len=max_len,
                                )
                                subprocess.run(cmd, check=False)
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
            subprocess.run(update_sketchybar(item_name, None), check=False)
            time.sleep(backoff)
            backoff = min(5.0, backoff * 1.5)


def main() -> int:
    parser = argparse.ArgumentParser(description="Live SSE SketchyBar helper for Kikite IPC v1")
    parser.add_argument("--item", default="kikite", help="SketchyBar item name (default: kikite)")
    parser.add_argument("--max-len", type=int, default=44, help="Max label length")
    parser.add_argument("--cover", action="store_true", help="Also sync /cover to background.image")
    args = parser.parse_args()
    return run(args.item, args.max_len, args.cover)


if __name__ == "__main__":
    raise SystemExit(main())
