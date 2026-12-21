package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func sampleState() *ipc.State {
	return &ipc.State{
		ProtocolVersion: ipc.ProtocolVersion,
		Playing:         true,
		Volume:          0.8,
		Starred:         false,
		Track: &ipc.Track{
			ID:     "tr-1",
			Title:  "Digital Love",
			Artist: "Daft Punk",
			Album:  "Discovery",
		},
	}
}

func TestFormatPolybarLine(t *testing.T) {
	t.Run("nil state", func(t *testing.T) {
		if got := formatPolybarLine(nil, defaultMaxLen); got != "" {
			t.Errorf("got %q, want empty string", got)
		}
	})

	t.Run("nil track", func(t *testing.T) {
		if got := formatPolybarLine(&ipc.State{Playing: false}, defaultMaxLen); got != "" {
			t.Errorf("got %q, want empty string", got)
		}
	})

	t.Run("playing", func(t *testing.T) {
		got := formatPolybarLine(sampleState(), defaultMaxLen)
		want := "▶ Daft Punk — Digital Love"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("paused and starred", func(t *testing.T) {
		st := sampleState()
		st.Playing = false
		st.Starred = true
		got := formatPolybarLine(st, defaultMaxLen)
		want := "⏸ Daft Punk — Digital Love ★"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("truncates by rune count", func(t *testing.T) {
		st := &ipc.State{
			Playing: true,
			Track: &ipc.Track{
				Artist: "宇多田ヒカル",
				Title:  "First Love (Remastered)",
			},
		}
		got := formatPolybarLine(st, 12)
		want := "▶ 宇多田ヒカル — Fi…"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("maxLen 0 disables truncation", func(t *testing.T) {
		st := &ipc.State{
			Playing: true,
			Track: &ipc.Track{
				Artist: strings.Repeat("A", 40),
				Title:  strings.Repeat("B", 40),
			},
		}
		got := formatPolybarLine(st, 0)
		if strings.Contains(got, "…") {
			t.Errorf("unexpected truncation when maxLen == 0: %q", got)
		}
	})

	t.Run("sanitizes newlines and handles empty fields", func(t *testing.T) {
		st := &ipc.State{
			Playing: true,
			Track: &ipc.Track{
				Artist: "Line1\nLine2",
				Title:  "  ",
			},
		}
		got := formatPolybarLine(st, defaultMaxLen)
		want := "▶ Line1 Line2 — Unknown Track"
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
	ch  chan string
}

func newSyncBuffer() *syncBuffer {
	return &syncBuffer{ch: make(chan string, 32)}
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	n, err := b.buf.Write(p)
	trimmed := strings.TrimSuffix(string(p), "\n")
	for _, line := range strings.Split(trimmed, "\n") {
		select {
		case b.ch <- line:
		default:
		}
	}
	return n, err
}

func (b *syncBuffer) Lines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	raw := b.buf.String()
	if raw == "" {
		return nil
	}
	raw = strings.TrimSuffix(raw, "\n")
	return strings.Split(raw, "\n")
}

func TestStream_DeduplicatesAndClearsOnDisconnect(t *testing.T) {
	st1 := sampleState()
	st2 := sampleState()
	st2.Playing = false
	st2.Starred = true

	raw1, _ := json.Marshal(st1)
	raw2, _ := json.Marshal(st2)

	var hits int
	var mu sync.Mutex
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/events" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		hits++
		hit := hits
		mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)

		if hit == 1 {
			fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw1)
			fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw1)
			fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw2)
			if flusher != nil {
				flusher.Flush()
			}
			return
		}
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := newSyncBuffer()
	client := ipc.NewClient(ipc.WithURL(srv.URL))

	done := make(chan error, 1)
	go func() {
		done <- stream(ctx, client, out, defaultMaxLen)
	}()

	var gotLines []string
	timeout := time.After(5 * time.Second)
	for len(gotLines) < 3 {
		select {
		case line := <-out.ch:
			gotLines = append(gotLines, line)
		case <-timeout:
			cancel()
			t.Fatalf("timed out waiting for 3 output lines, got %d: %v", len(gotLines), gotLines)
		}
	}

	cancel()
	if err := <-done; err != nil {
		t.Fatalf("stream returned error: %v", err)
	}

	if len(out.Lines()) != 3 {
		t.Fatalf("expected 3 deduplicated lines, got %d: %v", len(out.Lines()), out.Lines())
	}
	if gotLines[0] != "▶ Daft Punk — Digital Love" {
		t.Errorf("line 0 = %q, want playing line", gotLines[0])
	}
	if gotLines[1] != "⏸ Daft Punk — Digital Love ★" {
		t.Errorf("line 1 = %q, want paused+starred line", gotLines[1])
	}
	if gotLines[2] != "" {
		t.Errorf("line 2 = %q, want empty line on disconnect", gotLines[2])
	}
}

func TestRun_Flags(t *testing.T) {
	t.Run("version", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"--version"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
		}
		if !strings.HasPrefix(stdout.String(), "kikite-polybar ") {
			t.Errorf("stdout = %q, want prefix 'kikite-polybar '", stdout.String())
		}
	})

	t.Run("negative max-len", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"--max-len", "-1"}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
	})

	t.Run("url and socket conflict", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"--url", "http://127.0.0.1:47823", "--socket", "/tmp/k.sock"}, &stdout, &stderr)
		if code != 2 {
			t.Fatalf("exit code = %d, want 2", code)
		}
	})
}
