# `pkg/ipc` — Official Go Client for Kikite Desktop IPC (v1)

Zero-dependency (Go standard library only) client for the **Kikite Desktop IPC Protocol v1** across Linux, macOS, and Windows.

## Install

```bash
go get github.com/Pulsar-DT/kikite-integrations/pkg/ipc
```

Requires Go 1.23+.

## Endpoint Discovery

`ipc.NewClient()` automatically discovers a running Kikite instance using this priority order:

1. Explicit option: `ipc.WithURL(...)` or `ipc.WithSocket(...)`
2. Environment variables: `KIKITE_IPC_URL` or `KIKITE_IPC_SOCKET`
3. Discovery file (`ipc.json`):
   - **Linux:** `$XDG_RUNTIME_DIR/kikite/ipc.json` (fallback `~/.cache/kikite/ipc.json`)
   - **macOS:** `~/Library/Application Support/kikite/ipc.json`
   - **Windows:** `%LOCALAPPDATA%\kikite\ipc.json`
   - On Linux/macOS, prefers `socketPath` when it exists on disk and no explicit HTTP URL was requested; transparently falls back to `url` if a stale Unix socket cannot be dialed.
4. Default loopback fallback: `http://127.0.0.1:47823`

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
			state.Track.Artist,
			ipc.FormatDuration(pos),
			ipc.FormatDuration(state.DurationMs),
		)
	}

	// Typed control helpers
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
	fmt.Printf("playing=%v %s — %s\n", state.Playing, state.Track.Title, state.Track.Artist)
})
```

### Artwork & Synced Lyrics

```go
data, contentType, err := client.Cover(ctx, "") // empty trackID = current track
lyrics, err := client.Lyrics(ctx, "")           // []ipc.StructuredLyrics
```
