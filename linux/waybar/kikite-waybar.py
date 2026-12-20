#!/usr/bin/env python3
"""Live SSE Waybar custom module for Kikite Desktop IPC v1 (zero polling)."""

from __future__ import annotations

import json
import os
import sys
import time
import urllib.request
from pathlib import Path
from typing import Any

DEFAULT_URL = "http://127.0.0.1:47823"


def resolve_base_url() -> str:
    env_url = os.environ.get("KIKITE_IPC_URL", "").strip()
    if env_url:
        return env_url.rstrip("/")
    xdg = os.environ.get("XDG_RUNTIME_DIR", "").strip()
    candidates = [
        Path(xdg) / "kikite" / "ipc.json" if xdg else None,
        Path.home() / ".cache" / "kikite" / "ipc.json",
    ]
    for path in candidates:
        if path and path.is_file():
            try:
                url = str(json.loads(path.read_text(encoding="utf-8")).get("url", "")).strip()
                if url:
                    return url.rstrip("/")
            except (OSError, ValueError):
                pass
    return DEFAULT_URL


def format_waybar_payload(state: dict[str, Any] | None, max_len: int = 48) -> dict[str, Any]:
    if not state or not isinstance(state.get("track"), dict):
        return {
            "text": "",
            "tooltip": "Kikite is not playing",
            "class": "stopped",
            "alt": "stopped",
        }
    track = state["track"]
    playing = bool(state.get("playing"))
    starred = bool(state.get("starred"))
    artist = str(track.get("artist") or "Unknown Artist")
    title = str(track.get("title") or "Unknown Track")
    album = str(track.get("album") or "")

    label = f"{artist} — {title}"
    if len(label) > max_len:
        label = label[: max_len - 1].rstrip() + "…"

    icon = "󰐊" if playing else "󰏤"
    star = " 󰓎" if starred else ""
    tooltip_lines = [f"{title}", f"Artist: {artist}"]
    if album:
        tooltip_lines.append(f"Album: {album}")
    tooltip_lines.append(f"Volume: {int(round(float(state.get('volume', 1.0)) * 100))}%")
    session = state.get("session")
    if isinstance(session, dict) and session.get("listeners", 0) > 1:
        tooltip_lines.append(f"Listen-Along: {session['listeners']} devices")

    classes = ["playing" if playing else "paused"]
    if starred:
        classes.append("starred")

    return {
        "text": f"{icon} {label}{star}",
        "tooltip": "\n".join(tooltip_lines),
        "class": classes,
        "alt": "playing" if playing else "paused",
    }


def emit(payload: dict[str, Any]) -> None:
    print(json.dumps(payload, ensure_ascii=False), flush=True)


def run() -> int:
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
                                    emit(format_waybar_payload(json.loads(raw)))
                                except ValueError:
                                    pass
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
            emit(format_waybar_payload(None))
            time.sleep(backoff)
            backoff = min(5.0, backoff * 1.5)


if __name__ == "__main__":
    raise SystemExit(run())
