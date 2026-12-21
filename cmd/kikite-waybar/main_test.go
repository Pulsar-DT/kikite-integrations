package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func samplePlayingState() *ipc.State {
	return &ipc.State{
		ProtocolVersion: ipc.ProtocolVersion,
		Playing:         true,
		Volume:          0.75,
		Starred:         false,
		Track: &ipc.Track{
			ID:     "tr-1",
			Title:  "Digital Love",
			Artist: "Daft Punk",
			Album:  "Discovery",
		},
	}
}

func TestFormatWaybarPayload_StoppedAndNil(t *testing.T) {
	tests := []struct {
		name  string
		state *ipc.State
	}{
		{name: "nil state", state: nil},
		{name: "nil track", state: &ipc.State{Playing: false, Volume: 1.0, Track: nil}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := formatWaybarPayload(tc.state, defaultMaxLen, false)
			want := waybarPayload{
				Text:    "",
				Tooltip: "Kikite is not playing",
				Class:   []string{"stopped"},
				Alt:     "stopped",
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got %#v, want %#v", got, want)
			}
		})
	}
}

func TestFormatWaybarPayload_Playing(t *testing.T) {
	st := samplePlayingState()
	got := formatWaybarPayload(st, defaultMaxLen, false)

	wantText := nerdPlayIcon + " Daft Punk — Digital Love"
	if got.Text != wantText {
		t.Errorf("Text = %q, want %q", got.Text, wantText)
	}
	wantTooltip := "Digital Love\nArtist: Daft Punk\nAlbum: Discovery\nVolume: 75%"
	if got.Tooltip != wantTooltip {
		t.Errorf("Tooltip = %q, want %q", got.Tooltip, wantTooltip)
	}
	if !reflect.DeepEqual(got.Class, []string{"playing"}) {
		t.Errorf("Class = %#v, want %#v", got.Class, []string{"playing"})
	}
	if got.Alt != "playing" {
		t.Errorf("Alt = %q, want %q", got.Alt, "playing")
	}
}

func TestFormatWaybarPayload_PausedAndStarred(t *testing.T) {
	st := samplePlayingState()
	st.Playing = false
	st.Starred = true
	st.Volume = 0.0
	st.Track.Album = ""

	got := formatWaybarPayload(st, defaultMaxLen, false)

	wantText := nerdPauseIcon + " Daft Punk — Digital Love " + nerdStarIcon
	if got.Text != wantText {
		t.Errorf("Text = %q, want %q", got.Text, wantText)
	}
	wantTooltip := "Digital Love\nArtist: Daft Punk\nVolume: 0%"
	if got.Tooltip != wantTooltip {
		t.Errorf("Tooltip = %q, want %q", got.Tooltip, wantTooltip)
	}
	if !reflect.DeepEqual(got.Class, []string{"paused", "starred"}) {
		t.Errorf("Class = %#v, want %#v", got.Class, []string{"paused", "starred"})
	}
	if got.Alt != "paused" {
		t.Errorf("Alt = %q, want %q", got.Alt, "paused")
	}
}

func TestFormatWaybarPayload_ListenAlongTooltip(t *testing.T) {
	t.Run("listeners > 1 shown in tooltip", func(t *testing.T) {
		st := samplePlayingState()
		st.Session = &ipc.Session{ID: "s-1", Listeners: 3, Federated: true}
		got := formatWaybarPayload(st, defaultMaxLen, false)
		if !strings.Contains(got.Tooltip, "Listen-Along: 3 devices") {
			t.Errorf("Tooltip = %q, expected Listen-Along line", got.Tooltip)
		}
	})

	t.Run("listeners == 1 omitted from tooltip", func(t *testing.T) {
		st := samplePlayingState()
		st.Session = &ipc.Session{ID: "s-1", Listeners: 1}
		got := formatWaybarPayload(st, defaultMaxLen, false)
		if strings.Contains(got.Tooltip, "Listen-Along") {
			t.Errorf("Tooltip = %q, did not expect Listen-Along line for 1 listener", got.Tooltip)
		}
	})
}

func TestFormatWaybarPayload_PangoEscaping(t *testing.T) {
	st := &ipc.State{
		Playing: true,
		Volume:  1.0,
		Track: &ipc.Track{
			Title:  "<3 R&B > Pop",
			Artist: "Simon & Garfunkel",
			Album:  "Hits <2000 & Beyond>",
		},
	}

	got := formatWaybarPayload(st, 0, true)

	wantText := "▶ Simon &amp; Garfunkel — &lt;3 R&amp;B &gt; Pop"
	if got.Text != wantText {
		t.Errorf("Text = %q, want %q", got.Text, wantText)
	}

	wantTooltip := "&lt;3 R&amp;B &gt; Pop\nArtist: Simon &amp; Garfunkel\nAlbum: Hits &lt;2000 &amp; Beyond&gt;\nVolume: 100%"
	if got.Tooltip != wantTooltip {
		t.Errorf("Tooltip = %q, want %q", got.Tooltip, wantTooltip)
	}

	rawJSON, err := marshalPayload(got)
	if err != nil {
		t.Fatalf("marshalPayload: %v", err)
	}
	if strings.Contains(rawJSON, `\u0026`) || strings.Contains(rawJSON, `\u003c`) || strings.Contains(rawJSON, `\u003e`) {
		t.Errorf("JSON output should not HTML-escape Pango entities: %s", rawJSON)
	}
	if !strings.Contains(rawJSON, "&amp;") || !strings.Contains(rawJSON, "&lt;") || !strings.Contains(rawJSON, "&gt;") {
		t.Errorf("JSON output missing Pango entities: %s", rawJSON)
	}
}

func TestFormatWaybarPayload_TruncationBeforePangoEscape(t *testing.T) {
	// Label: "R&B — <3 Forever" (16 runes). Truncating to 10 runes yields "R&B — <3…"
	// and escaping AFTER truncation must not split "&amp;" or "&lt;".
	st := &ipc.State{
		Playing: true,
		Volume:  0.5,
		Track: &ipc.Track{
			Artist: "R&B",
			Title:  "<3 Forever",
		},
	}

	got := formatWaybarPayload(st, 10, true)
	// runes[:9] of "R&B — <3 Forever" is "R&B — <3 " -> TrimRight(" ") -> "R&B — <3" + "…"
	wantText := "▶ R&amp;B — &lt;3…"
	if got.Text != wantText {
		t.Errorf("Text = %q, want %q", got.Text, wantText)
	}
}

func TestFormatWaybarPayload_ASCIIIcons(t *testing.T) {
	st := samplePlayingState()
	st.Starred = true

	playing := formatWaybarPayload(st, defaultMaxLen, true)
	wantPlaying := "▶ Daft Punk — Digital Love ★"
	if playing.Text != wantPlaying {
		t.Errorf("playing ASCII Text = %q, want %q", playing.Text, wantPlaying)
	}

	st.Playing = false
	paused := formatWaybarPayload(st, defaultMaxLen, true)
	wantPaused := "⏸ Daft Punk — Digital Love ★"
	if paused.Text != wantPaused {
		t.Errorf("paused ASCII Text = %q, want %q", paused.Text, wantPaused)
	}
}

func TestFormatWaybarPayload_Fallbacks(t *testing.T) {
	st := &ipc.State{
		Playing: true,
		Volume:  1.2, // clamped to 100%
		Track:   &ipc.Track{},
	}
	got := formatWaybarPayload(st, defaultMaxLen, true)
	if got.Text != "▶ Unknown Artist — Unknown Track" {
		t.Errorf("Text = %q, want fallback artist/title", got.Text)
	}
	if !strings.Contains(got.Tooltip, "Volume: 100%") {
		t.Errorf("Tooltip = %q, want clamped Volume: 100%%", got.Tooltip)
	}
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
	for _, line := range strings.Split(strings.TrimSuffix(string(p), "\n"), "\n") {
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
	raw := strings.TrimSuffix(b.buf.String(), "\n")
	if raw == "" {
		return nil
	}
	return strings.Split(raw, "\n")
}

func TestStream_DeduplicatesAndEmitsStoppedOnDisconnect(t *testing.T) {
	st1 := samplePlayingState()
	st2 := samplePlayingState()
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
			// Emit st1 twice (duplicate should be suppressed), then st2, then close to trigger disconnect.
			fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw1)
			fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw1)
			fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw2)
			if flusher != nil {
				flusher.Flush()
			}
			return
		}
		// Hold open on subsequent reconnect until context cancels.
		<-r.Context().Done()
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	out := newSyncBuffer()
	client := ipc.NewClient(ipc.WithURL(srv.URL))

	done := make(chan error, 1)
	go func() {
		done <- stream(ctx, client, out, defaultMaxLen, true)
	}()

	// Expect 3 distinct lines: st1, st2, stopped (on disconnect).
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

	var p1, p2, p3 waybarPayload
	if err := json.Unmarshal([]byte(gotLines[0]), &p1); err != nil {
		t.Fatalf("unmarshal line 0: %v", err)
	}
	if err := json.Unmarshal([]byte(gotLines[1]), &p2); err != nil {
		t.Fatalf("unmarshal line 1: %v", err)
	}
	if err := json.Unmarshal([]byte(gotLines[2]), &p3); err != nil {
		t.Fatalf("unmarshal line 2: %v", err)
	}

	if p1.Alt != "playing" {
		t.Errorf("line 0 alt = %q, want playing", p1.Alt)
	}
	if p2.Alt != "paused" || !reflect.DeepEqual(p2.Class, []string{"paused", "starred"}) {
		t.Errorf("line 1 = %#v, want paused+starred", p2)
	}
	if p3.Alt != "stopped" || p3.Text != "" {
		t.Errorf("line 2 = %#v, want stopped", p3)
	}
}

func TestRun_Flags(t *testing.T) {
	t.Run("version", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"--version"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
		}
		if !strings.HasPrefix(stdout.String(), "kikite-waybar ") {
			t.Errorf("stdout = %q, want prefix 'kikite-waybar '", stdout.String())
		}
	})

	t.Run("negative max-len", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"--max-len", "-5"}, &stdout, &stderr)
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
