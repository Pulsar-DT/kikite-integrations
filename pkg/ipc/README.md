**English** | [简体中文](README.zh-CN.md)

# `pkg/ipc` — Official Go Client for Kikite Desktop IPC (`v1`)

Zero-dependency (Go standard library only) client for the **[Kikite](https://github.com/Pulsar-DT/kikite)** Desktop IPC Protocol `v1` across **Linux, macOS, and Windows**.

See [`kikite/docs/ipc.md`](https://github.com/Pulsar-DT/kikite/blob/main/docs/ipc.md) for the full wire protocol specification.

## Install

```bash
go get github.com/Pulsar-DT/kikite-integrations/pkg/ipc
```

Requires **Go 1.23+**.

## Endpoint Discovery

`ipc.NewClient()` automatically discovers a running Kikite instance using this priority order:

1. **Explicit option:** `ipc.WithURL(...)` or `ipc.WithSocket(...)` (also supports `ipc.WithHTTPClient(...)` for custom transports/timeouts)
2. **Environment variables:** `KIKITE_IPC_URL` or `KIKITE_IPC_SOCKET`
3. **Discovery file (`ipc.json`):**
   - **Linux:** `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`)
   - **macOS:** `~/Library/Application Support/kikite/ipc.json`
   - **Windows:** `%LOCALAPPDATA%\kikite\ipc.json` (fallback `%APPDATA%\kikite\ipc.json`)
   - On Linux and macOS, prefers `socketPath` when it exists on disk and no explicit HTTP URL was requested, with transparent fallback to the loopback `url` if a stale Unix socket cannot be dialed.
   - Built-in TCP transport sets `Proxy: nil` so system or VPN proxies never intercept loopback IPC requests.
4. **Default loopback fallback:** `http://127.0.0.1:47823`

## Usage

### Query State & Control Playback

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func main() {
	ctx := context.Background()
	client := ipc.NewClient()

	state, err := client.State(ctx)
	if err != nil {
		log.Fatal(err)
	}

	if state.Track != nil {
		pos := state.LivePositionMs(time.Now())
		fmt.Printf("%s — %s [%s / %s]\n",
			ipc.TruncateRunes(state.Track.Title, 40),
			state.Track.DisplayArtist(),
			ipc.FormatDuration(pos),
			ipc.FormatDuration(state.DurationMs),
		)
	}

	// Typed playback & window controls
	_ = client.TogglePlayPause(ctx)
	_ = client.SetVolume(ctx, 0.75)
	_ = client.SetRepeat(ctx, ipc.RepeatAll)
	_ = client.SetShuffle(ctx, true)
	_ = client.SeekRelative(ctx, 10_000)
}
```

### Live SSE Updates (Zero Polling)

`WatchLoop` streams real-time state updates over `GET /events`, notifies your callback with `nil` once on disconnect, and automatically re-resolves `ipc.json` with exponential backoff (`1s`–`5s`) when Kikite restarts:

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
defer stop()

client := ipc.NewClient()
_ = client.WatchLoop(ctx, func(state *ipc.State) {
	if state == nil {
		fmt.Println("disconnected")
		return
	}
	if state.Track == nil {
		fmt.Println("idle")
		return
	}
	fmt.Printf("playing=%v %s — %s\n", state.Playing, state.Track.Title, state.Track.DisplayArtist())
})
```

For a single non-reconnecting SSE session, call `client.Watch(ctx, func(state ipc.State) { ... })`.

### Cover Art, Synced Lyrics & Library Search

```go
// Artwork bytes + HTTP Content-Type (empty trackID = current track)
data, contentType, err := client.Cover(ctx, "")

// Structured OpenSubsonic lyrics (or LyricsRaw for raw JSON)
lyrics, err := client.Lyrics(ctx, "")
rawLyrics, err := client.LyricsRaw(ctx, "")

// Search up to 20 matching tracks on the active OpenSubsonic server
results, err := client.Search(ctx, "night drive")
if err == nil && len(results) > 0 {
	// Play a track by ID (from the current queue)
	_ = client.PlayTrack(ctx, results[0].ID)
}
```

### API Summary

- **Discovery & health:** `DiscoveryFilePath()`, `ReadDiscovery()`, `ResolveEndpoint(url, socket)`, `client.Endpoint()`, `client.Health(ctx)`
- **State & streaming:** `client.State(ctx)`, `client.Watch(ctx, fn)`, `client.WatchLoop(ctx, fn)`, `state.LivePositionMs(now)`, `track.DisplayArtist()`
- **Media & search:** `client.Cover(ctx, trackID)`, `client.Lyrics(ctx, trackID)`, `client.LyricsRaw(ctx, trackID)`, `client.Search(ctx, query)`
- **Controls (`POST /control`):** `Control`, `Play`, `Pause`, `TogglePlayPause`, `Stop`, `Next`, `Previous`, `Seek`, `SeekRelative`, `SetVolume`, `ToggleShuffle`, `SetShuffle`, `CycleRepeat`, `SetRepeat`, `SetSpeed`, `ToggleStar`, `PlayTrack`, `RaiseWindow`, `ToggleWindow`
- **Formatting:** `FormatDuration(ms)`, `TruncateRunes(s, max)`
