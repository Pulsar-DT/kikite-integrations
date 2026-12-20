# Contributing to Kikite Integrations

Contributions for any desktop OS, window manager, bar, launcher, or streaming tool are welcome!

## Guidelines

1. **Use Protocol `v1`:** Target the documented HTTP/JSON + SSE endpoints in [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md).
2. **Support `ipc.json` discovery:** Read the per-user `ipc.json` discovery file first, allow an override via `KIKITE_IPC_URL`, and fall back to `http://127.0.0.1:47823`.
3. **Prefer `GET /events` (SSE) over polling:** For bars and live widgets, subscribe to `GET /events` and reconnect with backoff if Kikite is not running, rather than polling `GET /state` in a tight loop.
4. **Always send `Content-Type: application/json`** on `POST /control` requests (required by Kikite's loopback CSRF protection).
5. **Keep each integration self-contained:** Place it under `<platform>/<tool-name>/` with a `README.md` showing installation, dependencies, and configuration snippets.
6. **Zero secrets:** Never hardcode Subsonic URLs, passwords, or API keys — use `GET /cover` and `GET /lyrics` directly from Kikite's IPC server.
