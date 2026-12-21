# Contributing to Kikite Integrations

Contributions for any desktop OS, window manager, bar, launcher, or streaming tool are welcome!

## Guidelines

1. **Use Protocol `v1`:** Target the documented HTTP/JSON + SSE endpoints in [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md).
2. **Use `pkg/ipc` for Go integrations:** Reuse `github.com/Pulsar-DT/kikite-integrations/pkg/ipc` (zero external dependencies) for automatic `ipc.json` + Unix socket discovery, typed controls, and `WatchLoop` SSE reconnection.
3. **Prefer native / lightweight runtimes:** Avoid heavy interpreter runtimes (such as Python) for hotkey commands or always-on bar daemons — prefer Go binaries under `cmd/` or platform-native tools (PowerShell, AutoHotkey, shell configs, Swift, etc.).
4. **Support `ipc.json` discovery:** Non-Go integrations should read the per-user `ipc.json` discovery file first, respect `KIKITE_IPC_URL`, and fall back to `http://127.0.0.1:47823`.
5. **Prefer `GET /events` (SSE) over polling:** Subscribe to `GET /events` and reconnect with backoff if Kikite is not running, rather than polling `GET /state` in a tight loop.
6. **Always send `Content-Type: application/json`** on `POST /control` requests (required by Kikite's loopback CSRF protection).
7. **Zero secrets:** Never hardcode Subsonic URLs, passwords, or API keys — use `GET /cover` and `GET /lyrics` directly from Kikite's IPC server.
8. **Run `make test`** (`go vet ./... && go test -race ./...`) before opening a PR.
