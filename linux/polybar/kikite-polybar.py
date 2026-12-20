#!/usr/bin/env python3
"""Live SSE Polybar tail module for Kikite Desktop IPC v1."""

from __future__ import annotations

import json
import os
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
    for path in (
        Path(xdg) / "kikite" / "ipc.json" if xdg else None,
        Path.home() / ".cache" / "kikite" / "ipc.json",
    ):
        if path and path.is_file():
            try:
                url = str(json.loads(path.read_text(encoding="utf-8")).get("url", "")).strip()
                if url:
                    return url.rstrip("/")
            except (OSError, ValueError):
                pass
    return DEFAULT_URL


def format_line(state: dict[str, Any] | None, max_len: int = 48) -> str:
    if not state or not isinstance(state.get("track"), dict):
        return ""
    track = state["track"]
    icon = "▶" if state.get("playing") else "⏸"
    star = " ★" if state.get("starred") else ""
    label = f"{track.get('artist') or 'Unknown'} — {track.get('title') or 'Unknown'}"
    if len(label) > max_len:
        label = label[: max_len - 1].rstrip() + "…"
    return f"{icon} {label}{star}"


def main() -> int:
    backoff = 1.0
    while True:
        try:
            req = urllib.request.Request(
                f"{resolve_base_url()}/events",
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
                                    print(format_line(json.loads(raw)), flush=True)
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
            print("", flush=True)
            time.sleep(backoff)
            backoff = min(5.0, backoff * 1.5)


if __name__ == "__main__":
    raise SystemExit(main())
