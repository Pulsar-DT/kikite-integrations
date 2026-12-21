// Package ipc is the official, zero-dependency Go client for the Kikite Desktop
// IPC Protocol (v1).
//
// ProtocolVersion reports the wire protocol this package implements. Kikite
// exposes it on GET /health, in ipc.json discovery metadata, and on every
// /state and SSE state frame; consumers should reject servers reporting a
// different major version.
//
// It communicates with a running Kikite Desktop instance over loopback HTTP
// (Linux, macOS, Windows) or a per-user Unix domain socket (Linux, macOS), with
// automatic endpoint discovery via ipc.json and environment variables.
//
// # Quickstart
//
// Fetch the current playback snapshot and control playback:
//
//	ctx := context.Background()
//	client := ipc.NewClient()
//
//	state, err := client.State(ctx)
//	if err != nil {
//		log.Fatal(err)
//	}
//	if state.Track != nil {
//		pos := state.LivePositionMs(time.Now())
//		fmt.Printf("%s — %s (%s / %s)\n",
//			state.Track.Title,
//			state.Track.Artist,
//			ipc.FormatDuration(pos),
//			ipc.FormatDuration(state.DurationMs),
//		)
//	}
//
//	if err := client.TogglePlayPause(ctx); err != nil {
//		log.Fatal(err)
//	}
//
// # Streaming Live Updates (SSE)
//
// Use WatchLoop to follow state updates in real time without polling,
// automatically re-discovering the endpoint if Kikite restarts:
//
//	err := client.WatchLoop(ctx, func(state *ipc.State) {
//		if state == nil {
//			fmt.Println("Kikite disconnected")
//			return
//		}
//		if state.Track != nil {
//			fmt.Printf("Now playing: %s — %s\n", state.Track.Title, state.Track.Artist)
//		}
//	})
//	if err != nil {
//		log.Fatal(err)
//	}
package ipc
