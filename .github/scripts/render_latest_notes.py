#!/usr/bin/env python3
"""Render Markdown release notes for the rolling `latest` GitHub Release.

Reads GitHub releases JSON from stdin (output of `gh api --paginate repos/<owner>/<repo>/releases`)
and writes formatted Markdown to stdout.
"""

from __future__ import annotations

import json
import os
import re
import sys
from typing import Any

INTEGRATIONS = [
    ("kikite-ctl", "CLI (`kikite-ctl`)", "Linux, macOS, Windows (`amd64`/`arm64`)"),
    ("kikite-obs", "OBS Exporter (`kikite-obs`)", "Linux, macOS, Windows (`amd64`/`arm64`)"),
    ("kikite-waybar", "Waybar Module (`kikite-waybar`)", "Linux (`amd64`/`arm64`)"),
    ("kikite-polybar", "Polybar Module (`kikite-polybar`)", "Linux (`amd64`/`arm64`)"),
    ("kikite-sketchybar", "SketchyBar Helper (`kikite-sketchybar`)", "macOS (`amd64`/`arm64`)"),
    ("plasma", "KDE Plasma 6 Widget (`.plasmoid`)", "Linux (Plasma 6)"),
    ("windows-scripts", "Windows PowerShell & AutoHotkey", "Windows"),
]

SEMVER_RE = re.compile(r"^v(\d+)\.(\d+)\.(\d+)(?:-(.+))?$")


def semver_key(ver: str) -> tuple[int, int, int, int, str]:
    m = SEMVER_RE.match(ver)
    if not m:
        return (0, 0, 0, 0, ver)
    major, minor, patch = int(m.group(1)), int(m.group(2)), int(m.group(3))
    prerelease = m.group(4)
    # Stable release (no prerelease) sorts higher than prerelease of same tuple.
    return (major, minor, patch, 1 if prerelease is None else 0, prerelease or "")


def main() -> None:
    repo = os.environ.get("GITHUB_REPOSITORY", "Pulsar-DT/kikite-integrations")
    raw = sys.stdin.read().strip()
    releases: list[dict[str, Any]] = json.loads(raw) if raw else []

    newest: dict[str, dict[str, Any]] = {}
    for rel in releases:
        if rel.get("draft"):
            continue
        tag = rel.get("tag_name", "")
        if "/" not in tag:
            continue
        slug, ver = tag.split("/", 1)
        if not SEMVER_RE.match(ver):
            continue
        prev = newest.get(slug)
        if prev is None or semver_key(ver) > semver_key(prev["version"]):
            published = (rel.get("published_at") or rel.get("created_at") or "")[:10]
            newest[slug] = {
                "tag": tag,
                "version": ver,
                "url": rel.get("html_url") or f"https://github.com/{repo}/releases/tag/{tag}",
                "published": published,
            }

    lines = [
        "# Latest Kikite Integrations",
        "",
        "This pinned rolling release automatically collects the newest prebuilt assets for every Kikite integration whenever an individual integration is released.",
        "",
        "For individual changelogs and immutable versioned downloads, see each integration's release below.",
        "",
        "| Integration | Version | Platforms | Published | Release |",
        "| --- | --- | --- | --- | --- |",
    ]

    for slug, label, platforms in INTEGRATIONS:
        info = newest.get(slug)
        if info:
            lines.append(
                f"| **{label}** | `{info['version']}` | {platforms} | {info['published']} | [`{info['tag']}`]({info['url']}) |"
            )
        else:
            lines.append(f"| **{label}** | _not yet released_ | {platforms} | — | — |")

    lines.extend(
        [
            "",
            "### Quick Notes",
            "- **Go SDK (`pkg/ipc`):** `go get github.com/Pulsar-DT/kikite-integrations/pkg/ipc`",
            "- **KDE Plasma 6:** Install the `.plasmoid` package with `kpackagetool6 --type Plasma/Applet --install kikite-plasma-*.plasmoid` (or `--upgrade` to update).",
            "- **Checksums:** Verify any download against `SHA256SUMS.txt` attached to this release.",
            "",
        ]
    )

    sys.stdout.write("\n".join(lines))


if __name__ == "__main__":
    main()
