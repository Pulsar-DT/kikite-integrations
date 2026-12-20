"""End-to-end tests for kikite-ctl and starter integrations against a mock IPC v1 server."""

from __future__ import annotations

import importlib.machinery
import importlib.util
import io
import json
import os
import subprocess
import sys
import tempfile
import threading
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any

REPO_ROOT = Path(__file__).resolve().parent.parent
CLI_PATH = REPO_ROOT / "cli" / "kikite-ctl"
WAYBAR_PATH = REPO_ROOT / "linux" / "waybar" / "kikite-waybar.py"
POLYBAR_PATH = REPO_ROOT / "linux" / "polybar" / "kikite-polybar.py"
SKETCHYBAR_PATH = REPO_ROOT / "macos" / "sketchybar" / "kikite-sketchybar.py"
OBS_PATH = REPO_ROOT / "obs" / "now-playing-sync.py"

SAMPLE_COVER = b"\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01MOCKJPEG"


def load_module(name: str, path: Path) -> Any:
    loader = importlib.machinery.SourceFileLoader(name, str(path))
    spec = importlib.util.spec_from_loader(name, loader)
    assert spec is not None
    mod = importlib.util.module_from_spec(spec)
    loader.exec_module(mod)
    return mod


class MockIpcState:
    def __init__(self) -> None:
        self.state: dict[str, Any] = {
            "protocol": 1,
            "playing": True,
            "positionMs": 42000,
            "durationMs": 215000,
            "volume": 0.8,
            "shuffle": False,
            "repeat": "off",
            "speed": 1.0,
            "starred": False,
            "track": {
                "id": "tr-1",
                "title": "Digital Love",
                "artist": "Daft Punk",
                "album": "Discovery",
            },
            "session": {"listeners": 2},
        }
        self.controls: list[dict[str, Any]] = []


def make_handler(store: MockIpcState) -> type[BaseHTTPRequestHandler]:
    class Handler(BaseHTTPRequestHandler):
        def log_message(self, format: str, *args: Any) -> None:  # noqa: A002
            return

        def _send_json(self, code: int, payload: Any) -> None:
            raw = json.dumps(payload).encode("utf-8")
            self.send_response(code)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(raw)))
            self.end_headers()
            self.wfile.write(raw)

        def do_GET(self) -> None:  # noqa: N802
            if self.path in ("/health", "/"):
                self._send_json(200, {"ok": True, "protocol": 1, "app": "kikite"})
                return
            if self.path == "/state":
                self._send_json(200, store.state)
                return
            if self.path.startswith("/cover"):
                self.send_response(200)
                self.send_header("Content-Type", "image/jpeg")
                self.send_header("Content-Length", str(len(SAMPLE_COVER)))
                self.end_headers()
                self.wfile.write(SAMPLE_COVER)
                return
            if self.path.startswith("/lyrics"):
                self._send_json(
                    200,
                    {
                        "synced": True,
                        "lines": [{"timeMs": 1000, "text": "Last night I had a dream about you"}],
                    },
                )
                return
            if self.path == "/events":
                self.send_response(200)
                self.send_header("Content-Type", "text/event-stream")
                self.end_headers()
                self.wfile.write(b": keepalive\n\n")
                payload = json.dumps(store.state).encode("utf-8")
                self.wfile.write(b"event: state\ndata: " + payload + b"\n\n")
                self.wfile.flush()
                return
            self._send_json(404, {"error": "not found"})

        def do_POST(self) -> None:  # noqa: N802
            if self.path != "/control":
                self._send_json(404, {"error": "not found"})
                return
            ctype = (self.headers.get("Content-Type") or "").lower()
            if "application/json" not in ctype:
                self._send_json(415, {"error": "Content-Type must be application/json"})
                return
            length = int(self.headers.get("Content-Length", "0"))
            body = json.loads(self.rfile.read(length).decode("utf-8"))
            store.controls.append(body)
            action = body.get("action")
            value = body.get("value")
            if action == "togglePlayPause":
                store.state["playing"] = not store.state["playing"]
            elif action == "volume" and value is not None:
                store.state["volume"] = float(value)
            elif action == "repeat" and value is not None:
                store.state["repeat"] = str(value)
            elif action == "shuffle":
                store.state["shuffle"] = (
                    not store.state["shuffle"] if value is None else bool(value)
                )
            elif action == "seek" and value is not None:
                store.state["positionMs"] = int(value)
            elif action == "seekRelative" and value is not None:
                store.state["positionMs"] = max(0, store.state["positionMs"] + int(value))
            elif action == "toggleStar":
                store.state["starred"] = not store.state["starred"]
            self._send_json(200, {"ok": True, "action": action, "state": store.state})

    return Handler


class IntegrationTests(unittest.TestCase):
    def setUp(self) -> None:
        self.store = MockIpcState()
        self.server = ThreadingHTTPServer(("127.0.0.1", 0), make_handler(self.store))
        self.port = self.server.server_address[1]
        self.base_url = f"http://127.0.0.1:{self.port}"
        self.thread = threading.Thread(target=self.server.serve_forever, daemon=True)
        self.thread.start()

    def tearDown(self) -> None:
        self.server.shutdown()
        self.server.server_close()

    def _run_cli(
        self,
        *args: str,
        env_overrides: dict[str, str] | None = None,
    ) -> subprocess.CompletedProcess[str]:
        env = os.environ.copy()
        env.pop("KIKITE_IPC_URL", None)
        if env_overrides:
            env.update(env_overrides)
        return subprocess.run(
            [sys.executable, str(CLI_PATH), *args],
            capture_output=True,
            text=True,
            env=env,
            timeout=10,
            check=False,
        )

    def test_cli_health_status_and_controls(self) -> None:
        res = self._run_cli("--url", self.base_url, "health")
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertTrue(json.loads(res.stdout)["ok"])

        res = self._run_cli("--url", self.base_url, "status")
        self.assertEqual(res.returncode, 0, res.stderr)
        self.assertIn("Daft Punk — Digital Love", res.stdout)
        self.assertIn("0:42 / 3:35", res.stdout)

        res = self._run_cli("--url", self.base_url, "--json", "status")
        self.assertEqual(res.returncode, 0)
        self.assertEqual(json.loads(res.stdout)["track"]["id"], "tr-1")

        # Control commands
        for cmd in (
            ("play-pause",),
            ("volume", "75%"),
            ("repeat", "one"),
            ("shuffle", "on"),
            ("seek", "15000"),
            ("seek-by", "5000"),
            ("star",),
        ):
            r = self._run_cli("--url", self.base_url, *cmd)
            self.assertEqual(r.returncode, 0, f"{cmd}: {r.stderr}")

        self.assertFalse(self.store.state["playing"])
        self.assertAlmostEqual(self.store.state["volume"], 0.75)
        self.assertEqual(self.store.state["repeat"], "one")
        self.assertTrue(self.store.state["shuffle"])
        self.assertEqual(self.store.state["positionMs"], 20000)
        self.assertTrue(self.store.state["starred"])

    def test_cli_discovery_file_cover_lyrics_and_sse_watch(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            tmp_path = Path(tmp)
            disc_dir = tmp_path / "kikite"
            disc_dir.mkdir()
            (disc_dir / "ipc.json").write_text(
                json.dumps({"protocol": 1, "url": self.base_url}),
                encoding="utf-8",
            )
            env = {"XDG_RUNTIME_DIR": tmp}

            # Watch SSE stream using ipc.json discovery (no --url)
            res = self._run_cli("--json", "watch", env_overrides=env)
            self.assertEqual(res.returncode, 0, res.stderr)
            events = [json.loads(line) for line in res.stdout.strip().splitlines() if line]
            self.assertEqual(len(events), 1)
            self.assertEqual(events[0]["track"]["title"], "Digital Love")

            # Cover download
            cover_out = tmp_path / "cover.jpg"
            res = self._run_cli("cover", "-o", str(cover_out), env_overrides=env)
            self.assertEqual(res.returncode, 0, res.stderr)
            self.assertEqual(cover_out.read_bytes(), SAMPLE_COVER)

            # Lyrics JSON
            res = self._run_cli("lyrics", env_overrides=env)
            self.assertEqual(res.returncode, 0, res.stderr)
            lyrics = json.loads(res.stdout)
            self.assertTrue(lyrics["synced"])
            self.assertEqual(len(lyrics["lines"]), 1)

    def test_waybar_formatter(self) -> None:
        waybar = load_module("kikite_waybar", WAYBAR_PATH)

        stopped = waybar.format_waybar_payload(None)
        self.assertEqual(stopped["class"], "stopped")
        self.assertEqual(stopped["text"], "")

        playing = waybar.format_waybar_payload(self.store.state)
        self.assertEqual(playing["class"], ["playing"])
        self.assertIn("Daft Punk — Digital Love", playing["text"])
        self.assertIn("Listen-Along: 2 devices", playing["tooltip"])

        starred_state = {**self.store.state, "playing": False, "starred": True}
        paused = waybar.format_waybar_payload(starred_state, max_len=12)
        self.assertEqual(paused["class"], ["paused", "starred"])
        self.assertIn("…", paused["text"])

    def test_polybar_and_sketchybar_formatters(self) -> None:
        polybar = load_module("kikite_polybar", POLYBAR_PATH)
        self.assertEqual(polybar.format_line(None), "")
        self.assertEqual(polybar.format_line(self.store.state), "▶ Daft Punk — Digital Love")

        sketchybar = load_module("kikite_sketchybar", SKETCHYBAR_PATH)
        drawing, icon, label = sketchybar.format_label(self.store.state)
        self.assertTrue(drawing)
        self.assertEqual(label, "Daft Punk — Digital Love")
        self.assertTrue(icon)
        cmd = sketchybar.update_sketchybar("kikite", None)
        self.assertEqual(cmd, ["sketchybar", "--set", "kikite", "drawing=off"])

    def test_obs_now_playing_sync(self) -> None:
        obs = load_module("kikite_obs", OBS_PATH)
        with tempfile.TemporaryDirectory() as tmp:
            out_dir = Path(tmp)
            tid = obs.sync_state(out_dir, self.store.state, self.base_url)
            self.assertEqual(tid, "tr-1")
            self.assertEqual((out_dir / "now-playing.txt").read_text("utf-8"), "Daft Punk — Digital Love")
            self.assertEqual((out_dir / "title.txt").read_text("utf-8"), "Digital Love")
            self.assertEqual((out_dir / "artist.txt").read_text("utf-8"), "Daft Punk")
            self.assertEqual((out_dir / "album.txt").read_text("utf-8"), "Discovery")
            self.assertEqual((out_dir / "cover.jpg").read_bytes(), SAMPLE_COVER)

            # Stopping clears text and removes cover.jpg
            tid = obs.sync_state(out_dir, None, self.base_url, last_track_id=tid)
            self.assertIsNone(tid)
            self.assertEqual((out_dir / "now-playing.txt").read_text("utf-8"), "")
            self.assertFalse((out_dir / "cover.jpg").exists())


if __name__ == "__main__":
    unittest.main()
