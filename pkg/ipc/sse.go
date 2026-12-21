package ipc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Watch connects to GET /events and streams Server-Sent Events until the server
// closes the stream, a protocol error occurs, or ctx is canceled.
//
// Comment lines (such as ": keepalive") are ignored, multi-line "data:" fields
// are joined with "\n", and each "event: state" frame is decoded and passed to
// onState.
func (c *Client) Watch(ctx context.Context, onState func(State)) error {
	ep := c.Endpoint()
	resp, err := c.do(ctx, ep, http.MethodGet, "/events", nil, "", "text/event-stream", true)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp)
	}

	reader := bufio.NewReaderSize(resp.Body, 16*1024)
	var eventName string
	var dataLines []string

	dispatch := func() error {
		if len(dataLines) == 0 {
			eventName = ""
			return nil
		}
		ev := eventName
		if ev == "" {
			ev = "message"
		}
		payload := strings.Join(dataLines, "\n")
		eventName = ""
		dataLines = dataLines[:0]

		if ev != "state" {
			return nil
		}

		var st State
		if err := json.Unmarshal([]byte(payload), &st); err != nil {
			return fmt.Errorf("decode SSE state event: %w", err)
		}
		if onState != nil {
			onState(st)
		}
		return nil
	}

	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case line == "":
				if derr := dispatch(); derr != nil {
					return derr
				}
			case strings.HasPrefix(line, ":"):
				// SSE comment (e.g., ": keepalive"); ignore.
			default:
				field, value, hasColon := strings.Cut(line, ":")
				if !hasColon {
					field = line
					value = ""
				} else if strings.HasPrefix(value, " ") {
					value = value[1:]
				}
				switch field {
				case "event":
					eventName = value
				case "data":
					dataLines = append(dataLines, value)
				}
			}
		}

		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, io.EOF) {
				return io.EOF
			}
			return err
		}
	}
}

// WatchLoop continuously maintains a live SSE connection to Kikite,
// re-resolving the IPC endpoint on every reconnect so port or socket changes
// after Kikite restarts are picked up automatically.
//
// On disconnect (or initial connection failure), onState is called once with
// nil until a subsequent State event is received. Reconnect attempts use
// exponential backoff from 1s up to 5s. WatchLoop exits cleanly and returns nil
// when ctx is canceled.
func (c *Client) WatchLoop(ctx context.Context, onState func(*State)) error {
	minBackoff := c.watchBackoffMin
	if minBackoff <= 0 {
		minBackoff = defaultBackoffMin
	}
	maxBackoff := c.watchBackoffMax
	if maxBackoff < minBackoff {
		maxBackoff = minBackoff
	}

	backoff := minBackoff
	disconnectedNotified := false

	for {
		if ctx.Err() != nil {
			return nil
		}

		receivedState := false
		_ = c.Watch(ctx, func(st State) {
			receivedState = true
			disconnectedNotified = false
			backoff = minBackoff
			if onState != nil {
				copyState := st
				onState(&copyState)
			}
		})

		if ctx.Err() != nil {
			return nil
		}

		if !disconnectedNotified {
			disconnectedNotified = true
			if onState != nil {
				onState(nil)
			}
		}

		wait := backoff
		if !receivedState {
			backoff *= 2
			if backoff > maxBackoff {
				backoff = maxBackoff
			}
		}

		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return nil
		case <-timer.C:
		}
	}
}
