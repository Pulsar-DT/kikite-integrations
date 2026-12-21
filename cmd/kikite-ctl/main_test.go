package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

type recordedControl struct {
	Action string          `json:"action"`
	Value  json.RawMessage `json:"value,omitempty"`
}

type mockIPCServer struct {
	server *httptest.Server

	mu       sync.Mutex
	health   ipc.Health
	state    ipc.State
	cover    []byte
	coverTID string
	lyrics   string
	lyricTID string
	events   []ipc.State
	controls []recordedControl
}

func newMockIPCServer(t *testing.T) *mockIPCServer {
	t.Helper()

	baseTime := time.UnixMilli(1766270400000)
	m := &mockIPCServer{
		health: ipc.Health{
			OK:              true,
			ProtocolVersion: ipc.ProtocolVersion,
			AppVersion:      "0.0.84",
		},
		state: ipc.State{
			ProtocolVersion:     ipc.ProtocolVersion,
			Playing:             true,
			PositionMs:          40000,
			PositionUpdatedAtMs: baseTime.UnixMilli(),
			DurationMs:          215000, // 3:35
			Volume:              0.8,
			Speed:               1.0,
			Shuffled:            false,
			RepeatMode:          ipc.RepeatOff,
			Starred:             true,
			Track: &ipc.Track{
				ID:         "track-42",
				Title:      "Title",
				Artist:     "Artist",
				Album:      "Album",
				DurationMs: 215000,
				HasCover:   true,
				Starred:    true,
			},
		},
		cover:  []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x01, 0x02},
		lyrics: `[{"lang":"en","synced":true,"line":[{"start":1000,"value":"Hello world"}]}]`,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		h := m.health
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(h)
	})

	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		st := m.state
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(st)
	})

	mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		flusher, _ := w.(http.Flusher)

		m.mu.Lock()
		events := append([]ipc.State(nil), m.events...)
		if len(events) == 0 {
			events = []ipc.State{m.state}
		}
		m.mu.Unlock()

		_, _ = fmt.Fprint(w, ": keepalive\n\n")
		for _, ev := range events {
			raw, _ := json.Marshal(ev)
			_, _ = fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw)
			if flusher != nil {
				flusher.Flush()
			}
		}
	})

	mux.HandleFunc("/cover", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.coverTID = r.URL.Query().Get("trackId")
		data := append([]byte(nil), m.cover...)
		m.mu.Unlock()
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(data)
	})

	mux.HandleFunc("/lyrics", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		m.lyricTID = r.URL.Query().Get("trackId")
		body := m.lyrics
		m.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	})

	mux.HandleFunc("/control", func(w http.ResponseWriter, r *http.Request) {
		var req recordedControl
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, `{"ok":false,"error":"bad json"}`, http.StatusBadRequest)
			return
		}
		m.mu.Lock()
		m.controls = append(m.controls, req)
		if req.Action == "volume" {
			var v float64
			if err := json.Unmarshal(req.Value, &v); err == nil {
				m.state.Volume = v
			}
		}
		m.mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	m.server = httptest.NewServer(mux)
	t.Cleanup(m.server.Close)
	return m
}

func (m *mockIPCServer) lastControl(t *testing.T) recordedControl {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.controls) == 0 {
		t.Fatal("expected at least one /control request, got none")
	}
	return m.controls[len(m.controls)-1]
}

func runCLI(ctx context.Context, now time.Time, args ...string) (code int, stdout, stderr string) {
	var outBuf, errBuf bytes.Buffer
	app := &cliApp{
		stdout: &outBuf,
		stderr: &errBuf,
		now:    func() time.Time { return now },
	}
	code = app.run(ctx, args)
	return code, outBuf.String(), errBuf.String()
}

func TestVersionAndHelp(t *testing.T) {
	origVersion := version
	version = "1.2.3-test"
	t.Cleanup(func() { version = origVersion })

	now := time.UnixMilli(1766270400000)

	code, stdout, stderr := runCLI(context.Background(), now, "--version")
	if code != exitOK {
		t.Fatalf("code = %d, want %d (stderr: %s)", code, exitOK, stderr)
	}
	if strings.TrimSpace(stdout) != "kikite-ctl 1.2.3-test" {
		t.Fatalf("stdout = %q, want %q", stdout, "kikite-ctl 1.2.3-test\n")
	}

	code, stdout, stderr = runCLI(context.Background(), now, "--help")
	if code != exitOK {
		t.Fatalf("--help code = %d, want %d (stderr: %s)", code, exitOK, stderr)
	}
	if !strings.Contains(stdout, "Usage: kikite-ctl") {
		t.Fatalf("--help stdout missing usage: %q", stdout)
	}

	code, _, stderr = runCLI(context.Background(), now)
	if code != exitUsage {
		t.Fatalf("no-args code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr, "Usage: kikite-ctl") {
		t.Fatalf("no-args stderr missing usage: %q", stderr)
	}

	code, _, stderr = runCLI(context.Background(), now, "nonexistent")
	if code != exitUsage {
		t.Fatalf("unknown cmd code = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(stderr, `unknown command "nonexistent"`) {
		t.Fatalf("unexpected stderr: %q", stderr)
	}
}

func TestHealth(t *testing.T) {
	mock := newMockIPCServer(t)
	now := time.UnixMilli(1766270400000)

	t.Run("human summary", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "health")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		want := "ok (protocol v1, app 0.0.84)\n"
		if stdout != want {
			t.Fatalf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("json output", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "--json", "health")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		var h ipc.Health
		if err := json.Unmarshal([]byte(stdout), &h); err != nil {
			t.Fatalf("invalid json %q: %v", stdout, err)
		}
		if !h.OK || h.ProtocolVersion != 1 || h.AppVersion != "0.0.84" {
			t.Fatalf("unexpected health: %+v", h)
		}
	})
}

func TestStatus(t *testing.T) {
	mock := newMockIPCServer(t)
	// PositionMs is 40000 at baseTime; 2 seconds later LivePositionMs should be 42000 (0:42).
	now := time.UnixMilli(1766270400000 + 2000)

	t.Run("human format with live position interpolation", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "status")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		want := "▶ Artist — Title ★  [0:42 / 3:35]  vol 80%\n"
		if stdout != want {
			t.Fatalf("stdout = %q, want %q", stdout, want)
		}
	})

	t.Run("json status", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "--json", "status")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		var st ipc.State
		if err := json.Unmarshal([]byte(stdout), &st); err != nil {
			t.Fatalf("invalid json %q: %v", stdout, err)
		}
		if !st.Playing || st.Track == nil || st.Track.Title != "Title" {
			t.Fatalf("unexpected state: %+v", st)
		}
	})

	t.Run("stopped when no track loaded", func(t *testing.T) {
		mock.mu.Lock()
		mock.state.Playing = false
		mock.state.Track = nil
		mock.mu.Unlock()

		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "status")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if stdout != "Stopped (no track loaded)\n" {
			t.Fatalf("stdout = %q, want stopped message", stdout)
		}
	})
}

func TestWatch(t *testing.T) {
	mock := newMockIPCServer(t)
	base := time.UnixMilli(1766270400000)
	now := base.Add(2 * time.Second)

	paused := mock.state
	paused.Playing = false
	paused.Starred = false
	pausedTrack := *mock.state.Track
	pausedTrack.Starred = false
	paused.Track = &pausedTrack
	paused.PositionMs = 90000

	mock.mu.Lock()
	mock.events = []ipc.State{mock.state, paused}
	mock.mu.Unlock()

	t.Run("human stream", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "watch")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		if len(lines) != 2 {
			t.Fatalf("got %d lines, want 2: %q", len(lines), stdout)
		}
		if lines[0] != "▶ Artist — Title ★  [0:42 / 3:35]  vol 80%" {
			t.Fatalf("line[0] = %q", lines[0])
		}
		if lines[1] != "⏸ Artist — Title  [1:30 / 3:35]  vol 80%" {
			t.Fatalf("line[1] = %q", lines[1])
		}
	})

	t.Run("json stream", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "--json", "watch")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		lines := strings.Split(strings.TrimSpace(stdout), "\n")
		if len(lines) != 2 {
			t.Fatalf("got %d lines, want 2: %q", len(lines), stdout)
		}
		for i, line := range lines {
			var st ipc.State
			if err := json.Unmarshal([]byte(line), &st); err != nil {
				t.Fatalf("line[%d] invalid JSON %q: %v", i, line, err)
			}
		}
	})

	t.Run("clean exit on context cancel", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		code, _, stderr := runCLI(ctx, now, "--url", mock.server.URL, "watch")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 on cancel (stderr: %s)", code, stderr)
		}
	})
}

func TestCover(t *testing.T) {
	mock := newMockIPCServer(t)
	now := time.UnixMilli(1766270400000)

	t.Run("write atomic file with -o and --track-id", func(t *testing.T) {
		outPath := filepath.Join(t.TempDir(), "cover.png")
		code, stdout, stderr := runCLI(
			context.Background(),
			now,
			"--url", mock.server.URL,
			"cover", "-o", outPath, "--track-id", "tr-99",
		)
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if stdout != "" {
			t.Fatalf("expected empty stdout, got %q", stdout)
		}
		got, err := os.ReadFile(outPath)
		if err != nil {
			t.Fatalf("read output file: %v", err)
		}
		if !bytes.Equal(got, mock.cover) {
			t.Fatalf("cover bytes = %x, want %x", got, mock.cover)
		}
		mock.mu.Lock()
		gotTID := mock.coverTID
		mock.mu.Unlock()
		if gotTID != "tr-99" {
			t.Fatalf("trackId = %q, want %q", gotTID, "tr-99")
		}
	})

	t.Run("write to stdout when -o omitted", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "cover")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if !bytes.Equal([]byte(stdout), mock.cover) {
			t.Fatalf("stdout cover bytes = %x, want %x", []byte(stdout), mock.cover)
		}
	})
}

func TestLyrics(t *testing.T) {
	mock := newMockIPCServer(t)
	now := time.UnixMilli(1766270400000)

	t.Run("default raw json", func(t *testing.T) {
		code, stdout, stderr := runCLI(
			context.Background(),
			now,
			"--url", mock.server.URL,
			"lyrics", "--track-id", "tr-7",
		)
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if strings.TrimSpace(stdout) != mock.lyrics {
			t.Fatalf("stdout = %q, want %q", strings.TrimSpace(stdout), mock.lyrics)
		}
		mock.mu.Lock()
		gotTID := mock.lyricTID
		mock.mu.Unlock()
		if gotTID != "tr-7" {
			t.Fatalf("trackId = %q, want %q", gotTID, "tr-7")
		}
	})

	t.Run("plain mode", func(t *testing.T) {
		code, stdout, stderr := runCLI(
			context.Background(),
			now,
			"--url", mock.server.URL,
			"lyrics", "--plain",
		)
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if stdout != "Hello world\n" {
			t.Fatalf("stdout = %q, want %q", stdout, "Hello world\n")
		}
	})
}

func TestEndpoint(t *testing.T) {
	now := time.UnixMilli(1766270400000)

	code, stdout, stderr := runCLI(context.Background(), now, "--url", "http://127.0.0.1:49999/", "endpoint")
	if code != exitOK {
		t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if stdout != "http://127.0.0.1:49999\n" {
		t.Fatalf("stdout = %q, want %q", stdout, "http://127.0.0.1:49999\n")
	}

	code, stdout, stderr = runCLI(context.Background(), now, "--socket", "/tmp/kikite-test.sock", "endpoint")
	if code != exitOK {
		t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
	}
	if stdout != "unix:///tmp/kikite-test.sock\n" {
		t.Fatalf("stdout = %q, want %q", stdout, "unix:///tmp/kikite-test.sock\n")
	}

	code, _, _ = runCLI(context.Background(), now, "--url", "http://127.0.0.1:49999", "--socket", "/tmp/a.sock", "endpoint")
	if code != exitUsage {
		t.Fatalf("both --url and --socket code = %d, want %d", code, exitUsage)
	}
}

func TestPlaybackControls(t *testing.T) {
	mock := newMockIPCServer(t)
	now := time.UnixMilli(1766270400000)

	simpleCases := []struct {
		cmd        string
		wantAction string
	}{
		{"play", "play"},
		{"pause", "pause"},
		{"play-pause", "togglePlayPause"},
		{"stop", "stop"},
		{"next", "next"},
		{"prev", "previous"},
		{"star", "toggleStar"},
		{"raise", "raiseWindow"},
		{"toggle-window", "toggleWindow"},
	}

	for _, tc := range simpleCases {
		t.Run(tc.cmd, func(t *testing.T) {
			code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, tc.cmd)
			if code != exitOK {
				t.Fatalf("%s code = %d, want 0 (stderr: %s)", tc.cmd, code, stderr)
			}
			if stdout != "" {
				t.Fatalf("%s unexpected stdout: %q", tc.cmd, stdout)
			}
			got := mock.lastControl(t)
			if got.Action != tc.wantAction {
				t.Fatalf("%s action = %q, want %q", tc.cmd, got.Action, tc.wantAction)
			}
			if len(got.Value) != 0 {
				t.Fatalf("%s value = %s, want omitted", tc.cmd, string(got.Value))
			}
		})
	}

	t.Run("seek", func(t *testing.T) {
		code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "seek", "30000")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		if got.Action != "seek" || string(got.Value) != "30000" {
			t.Fatalf("got %+v, want seek 30000", got)
		}

		code, _, _ = runCLI(context.Background(), now, "--url", mock.server.URL, "seek", "-10")
		if code != exitUsage {
			t.Fatalf("negative seek code = %d, want %d", code, exitUsage)
		}
	})

	t.Run("seek-by", func(t *testing.T) {
		code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "seek-by", "+10000")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		if got.Action != "seekRelative" || string(got.Value) != "10000" {
			t.Fatalf("got %+v, want seekRelative 10000", got)
		}

		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "seek-by", "-5000")
		if code != exitOK {
			t.Fatalf("negative seek-by code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		if got.Action != "seekRelative" || string(got.Value) != "-5000" {
			t.Fatalf("got %+v, want seekRelative -5000", got)
		}
	})

	t.Run("volume absolute and relative", func(t *testing.T) {
		// Set absolute 75% -> 0.75
		code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "75%")
		if code != exitOK {
			t.Fatalf("volume 75%% code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		assertVolumeControl(t, got, 0.75)

		// Relative +5% from 0.75 -> 0.80
		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "+5%")
		if code != exitOK {
			t.Fatalf("volume +5%% code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		assertVolumeControl(t, got, 0.80)

		// Relative -10% from 0.80 -> 0.70
		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "-10%")
		if code != exitOK {
			t.Fatalf("volume -10%% code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		assertVolumeControl(t, got, 0.70)

		// Clamp upper bound (+50% from 0.70 -> 1.0)
		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "+50%")
		if code != exitOK {
			t.Fatalf("volume +50%% code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		assertVolumeControl(t, got, 1.0)

		// Clamp lower bound (-150% from 1.0 -> 0.0)
		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "-150%")
		if code != exitOK {
			t.Fatalf("volume -150%% code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		assertVolumeControl(t, got, 0.0)

		// Decimal 0.35
		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "0.35")
		if code != exitOK {
			t.Fatalf("volume 0.35 code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		assertVolumeControl(t, got, 0.35)

		// Invalid volume
		code, _, _ = runCLI(context.Background(), now, "--url", mock.server.URL, "volume", "loud")
		if code != exitUsage {
			t.Fatalf("invalid volume code = %d, want %d", code, exitUsage)
		}
	})

	t.Run("shuffle", func(t *testing.T) {
		code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "shuffle", "on")
		if code != exitOK {
			t.Fatalf("shuffle on code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		if got.Action != "shuffle" || string(got.Value) != "true" {
			t.Fatalf("got %+v, want shuffle true", got)
		}

		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "shuffle", "off")
		if code != exitOK {
			t.Fatalf("shuffle off code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		if got.Action != "shuffle" || string(got.Value) != "false" {
			t.Fatalf("got %+v, want shuffle false", got)
		}

		code, _, stderr = runCLI(context.Background(), now, "--url", mock.server.URL, "shuffle")
		if code != exitOK {
			t.Fatalf("shuffle toggle code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got = mock.lastControl(t)
		if got.Action != "shuffle" || len(got.Value) != 0 {
			t.Fatalf("got %+v, want shuffle toggle", got)
		}

		code, _, _ = runCLI(context.Background(), now, "--url", mock.server.URL, "shuffle", "maybe")
		if code != exitUsage {
			t.Fatalf("invalid shuffle code = %d, want %d", code, exitUsage)
		}
	})

	t.Run("repeat", func(t *testing.T) {
		for _, mode := range []string{"off", "all", "one"} {
			code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "repeat", mode)
			if code != exitOK {
				t.Fatalf("repeat %s code = %d, want 0 (stderr: %s)", mode, code, stderr)
			}
			got := mock.lastControl(t)
			if got.Action != "repeat" || string(got.Value) != fmt.Sprintf("%q", mode) {
				t.Fatalf("got %+v, want repeat %q", got, mode)
			}
		}

		code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "repeat")
		if code != exitOK {
			t.Fatalf("repeat cycle code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		if got.Action != "repeat" || len(got.Value) != 0 {
			t.Fatalf("got %+v, want repeat cycle", got)
		}

		code, _, _ = runCLI(context.Background(), now, "--url", mock.server.URL, "repeat", "forever")
		if code != exitUsage {
			t.Fatalf("invalid repeat code = %d, want %d", code, exitUsage)
		}
	})

	t.Run("speed", func(t *testing.T) {
		code, _, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "speed", "1.25")
		if code != exitOK {
			t.Fatalf("speed code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		if got.Action != "speed" || string(got.Value) != "1.25" {
			t.Fatalf("got %+v, want speed 1.25", got)
		}

		code, _, _ = runCLI(context.Background(), now, "--url", mock.server.URL, "speed", "0")
		if code != exitUsage {
			t.Fatalf("speed 0 code = %d, want %d", code, exitUsage)
		}
	})

	t.Run("json control output", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "--url", mock.server.URL, "--json", "play-pause")
		if code != exitOK {
			t.Fatalf("code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if strings.TrimSpace(stdout) != `{"ok":true}` {
			t.Fatalf("stdout = %q, want %q", stdout, `{"ok":true}`)
		}
	})

	t.Run("global flags after subcommand", func(t *testing.T) {
		code, stdout, stderr := runCLI(context.Background(), now, "status", "--json", "--url", mock.server.URL)
		if code != exitOK {
			t.Fatalf("status --json code = %d, want 0 (stderr: %s)", code, stderr)
		}
		var st ipc.State
		if err := json.Unmarshal([]byte(stdout), &st); err != nil {
			t.Fatalf("status --json invalid json %q: %v", stdout, err)
		}
		if st.Track == nil || st.Track.Title != "Title" {
			t.Fatalf("unexpected state: %+v", st)
		}

		// Negative volume delta + trailing --json & --url= form
		code, stdout, stderr = runCLI(context.Background(), now, "volume", "-5%", "--json", "--url="+mock.server.URL)
		if code != exitOK {
			t.Fatalf("volume -5%% --json code = %d, want 0 (stderr: %s)", code, stderr)
		}
		if strings.TrimSpace(stdout) != `{"ok":true}` {
			t.Fatalf("stdout = %q, want ok json", stdout)
		}

		// Negative seek-by with double-dash separator and trailing --url
		code, _, stderr = runCLI(context.Background(), now, "seek-by", "--url", mock.server.URL, "--", "-5000")
		if code != exitOK {
			t.Fatalf("seek-by -- -5000 code = %d, want 0 (stderr: %s)", code, stderr)
		}
		got := mock.lastControl(t)
		if got.Action != "seekRelative" || string(got.Value) != "-5000" {
			t.Fatalf("got %+v, want seekRelative -5000", got)
		}

		// Missing value for trailing --url produces usage error
		code, _, stderr = runCLI(context.Background(), now, "status", "--url")
		if code != exitUsage || !strings.Contains(stderr, "flag needs an argument") {
			t.Fatalf("missing --url value: code=%d stderr=%q", code, stderr)
		}
	})
}

func assertVolumeControl(t *testing.T, got recordedControl, want float64) {
	t.Helper()
	if got.Action != "volume" {
		t.Fatalf("action = %q, want %q", got.Action, "volume")
	}
	var v float64
	if err := json.Unmarshal(got.Value, &v); err != nil {
		t.Fatalf("unmarshal volume value %s: %v", string(got.Value), err)
	}
	if math.Abs(v-want) > 1e-6 {
		t.Fatalf("volume = %v, want %v", v, want)
	}
}
