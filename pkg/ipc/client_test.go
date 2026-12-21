package ipc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func sampleState() State {
	return State{
		ProtocolVersion:     ProtocolVersion,
		Playing:             true,
		PositionMs:          42150,
		PositionUpdatedAtMs: 1766270400000,
		DurationMs:          214000,
		Volume:              0.85,
		Speed:               1.0,
		Shuffled:            false,
		RepeatMode:          RepeatOff,
		Starred:             true,
		Track: &Track{
			ID:         "tr-101",
			Title:      "Night Drive",
			Artist:     "Synthwave",
			Artists:    []string{"Synthwave"},
			Album:      "Neon",
			AlbumID:    "al-42",
			DurationMs: 214000,
			CoverArt:   "al-42",
			CoverPath:  "/tmp/cover.jpg",
			HasCover:   true,
			Starred:    true,
		},
		Session: &Session{
			ID:        "sess-1",
			Listeners: 2,
			Federated: false,
		},
	}
}

func TestLivePositionMs(t *testing.T) {
	base := time.UnixMilli(1766270400000)

	t.Run("interpolates while playing", func(t *testing.T) {
		st := sampleState()
		st.Speed = 1.5
		got := st.LivePositionMs(base.Add(10 * time.Second))
		want := int64(42150 + 15000)
		if got != want {
			t.Fatalf("LivePositionMs = %d, want %d", got, want)
		}
	})

	t.Run("clamps to durationMs", func(t *testing.T) {
		st := sampleState()
		got := st.LivePositionMs(base.Add(10 * time.Minute))
		if got != st.DurationMs {
			t.Fatalf("LivePositionMs = %d, want %d", got, st.DurationMs)
		}
	})

	t.Run("does not advance when paused", func(t *testing.T) {
		st := sampleState()
		st.Playing = false
		got := st.LivePositionMs(base.Add(30 * time.Second))
		if got != st.PositionMs {
			t.Fatalf("LivePositionMs = %d, want %d", got, st.PositionMs)
		}
	})

	t.Run("does not advance when positionUpdatedAtMs is zero", func(t *testing.T) {
		st := sampleState()
		st.PositionUpdatedAtMs = 0
		got := st.LivePositionMs(base.Add(30 * time.Second))
		if got != st.PositionMs {
			t.Fatalf("LivePositionMs = %d, want %d", got, st.PositionMs)
		}
	})

	t.Run("clamps negative position to zero", func(t *testing.T) {
		st := State{Playing: false, PositionMs: -500, DurationMs: 10000}
		if got := st.LivePositionMs(base); got != 0 {
			t.Fatalf("LivePositionMs = %d, want 0", got)
		}
	})

	t.Run("defaults speed to 1.0 when zero", func(t *testing.T) {
		st := sampleState()
		st.Speed = 0
		got := st.LivePositionMs(base.Add(2 * time.Second))
		if got != 44150 {
			t.Fatalf("LivePositionMs = %d, want 44150", got)
		}
	})
}

func TestFormatHelpers(t *testing.T) {
	durCases := []struct {
		ms   int64
		want string
	}{
		{-1000, "0:00"},
		{0, "0:00"},
		{999, "0:00"},
		{1000, "0:01"},
		{65_000, "1:05"},
		{214_000, "3:34"},
		{3_600_000, "1:00:00"},
		{3_725_000, "1:02:05"},
	}
	for _, tc := range durCases {
		if got := FormatDuration(tc.ms); got != tc.want {
			t.Errorf("FormatDuration(%d) = %q, want %q", tc.ms, got, tc.want)
		}
	}

	truncCases := []struct {
		in   string
		max  int
		want string
	}{
		{"hello", 0, ""},
		{"hello", -2, ""},
		{"hello", 1, "…"},
		{"hello", 5, "hello"},
		{"hello world", 6, "hello…"},
		{"hello world", 7, "hello…"},
		{"日本語のタイトル", 5, "日本語の…"},
		{"🎵🎶🎸🎹🥁", 3, "🎵🎶…"},
	}
	for _, tc := range truncCases {
		if got := TruncateRunes(tc.in, tc.max); got != tc.want {
			t.Errorf("TruncateRunes(%q, %d) = %q, want %q", tc.in, tc.max, got, tc.want)
		}
	}
}

func TestDiscoveryFilePathForOS(t *testing.T) {
	env := func(m map[string]string) func(string) string {
		return func(k string) string { return m[k] }
	}

	gotLinuxXDG := discoveryFilePathForOS("linux", env(map[string]string{
		"XDG_RUNTIME_DIR": "/run/user/1000",
		"HOME":            "/home/alice",
	}))
	if want := filepath.Join("/run/user/1000", "kikite", "ipc.json"); gotLinuxXDG != want {
		t.Fatalf("linux XDG = %q, want %q", gotLinuxXDG, want)
	}

	gotLinuxHome := discoveryFilePathForOS("linux", env(map[string]string{
		"HOME": "/home/alice",
	}))
	if want := filepath.Join("/home/alice", ".cache", "kikite", "ipc.json"); gotLinuxHome != want {
		t.Fatalf("linux home = %q, want %q", gotLinuxHome, want)
	}

	gotDarwin := discoveryFilePathForOS("darwin", env(map[string]string{
		"HOME": "/Users/alice",
	}))
	if want := filepath.Join("/Users/alice", "Library", "Application Support", "kikite", "ipc.json"); gotDarwin != want {
		t.Fatalf("darwin = %q, want %q", gotDarwin, want)
	}

	gotWin := discoveryFilePathForOS("windows", env(map[string]string{
		"LOCALAPPDATA": `C:\Users\alice\AppData\Local`,
	}))
	if want := filepath.Join(`C:\Users\alice\AppData\Local`, "kikite", "ipc.json"); gotWin != want {
		t.Fatalf("windows = %q, want %q", gotWin, want)
	}
}

func setDiscoveryEnv(t *testing.T, baseDir string) string {
	t.Helper()
	switch runtime.GOOS {
	case "darwin":
		t.Setenv("HOME", baseDir)
	case "windows":
		t.Setenv("LOCALAPPDATA", baseDir)
		t.Setenv("APPDATA", "")
	default:
		t.Setenv("XDG_RUNTIME_DIR", baseDir)
		t.Setenv("HOME", baseDir)
	}
	return DiscoveryFilePath()
}

func writeDiscoveryJSON(t *testing.T, path string, d Discovery) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("mkdir discovery dir: %v", err)
	}
	raw, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("marshal discovery: %v", err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write discovery: %v", err)
	}
}

func TestResolveEndpointPriority(t *testing.T) {
	tmp := t.TempDir()
	discPath := setDiscoveryEnv(t, tmp)
	t.Setenv(EnvURL, "")
	t.Setenv(EnvSocket, "")

	// 1. Default fallback when nothing exists.
	if ep := ResolveEndpoint("", ""); ep.URL != DefaultURL || ep.SocketPath != "" {
		t.Fatalf("default endpoint = %+v, want %s", ep, DefaultURL)
	}

	// 2. Discovery file with URL only (socketPath missing on disk -> falls back to URL).
	writeDiscoveryJSON(t, discPath, Discovery{
		ProtocolVersion: 1,
		AppVersion:      "0.0.84",
		PID:             1234,
		Host:            "127.0.0.1",
		Port:            49999,
		URL:             "http://127.0.0.1:49999",
		SocketPath:      filepath.Join(tmp, "nonexistent.sock"),
	})

	disc, err := ReadDiscovery()
	if err != nil {
		t.Fatalf("ReadDiscovery() error: %v", err)
	}
	if disc.Port != 49999 || disc.AppVersion != "0.0.84" {
		t.Fatalf("unexpected discovery: %+v", disc)
	}

	if ep := ResolveEndpoint("", ""); ep.URL != "http://127.0.0.1:49999" || ep.SocketPath != "" {
		t.Fatalf("discovery url endpoint = %+v", ep)
	}

	// 3. Discovery file with existing socketPath on Unix -> prefers socketPath.
	if runtime.GOOS != "windows" {
		sockPath := filepath.Join(tmp, "ipc.sock")
		if err := os.WriteFile(sockPath, nil, 0o600); err != nil {
			t.Fatalf("create dummy socket file: %v", err)
		}
		writeDiscoveryJSON(t, discPath, Discovery{
			ProtocolVersion: 1,
			URL:             "http://127.0.0.1:49999",
			SocketPath:      sockPath,
		})
		ep := ResolveEndpoint("", "")
		if ep.SocketPath != sockPath || ep.URL != "http://localhost" || ep.FallbackURL != "http://127.0.0.1:49999" {
			t.Fatalf("unix discovery endpoint = %+v, want socket %q with fallback http://127.0.0.1:49999", ep, sockPath)
		}
	}

	// 4. Env vars override discovery (explicit socket does not carry fallback URL).
	t.Setenv(EnvSocket, "/tmp/env.sock")
	if ep := ResolveEndpoint("", ""); ep.SocketPath != "/tmp/env.sock" || ep.FallbackURL != "" {
		t.Fatalf("env socket endpoint = %+v", ep)
	}
	t.Setenv(EnvURL, "http://127.0.0.1:48000/")
	if ep := ResolveEndpoint("", ""); ep.URL != "http://127.0.0.1:48000" || ep.SocketPath != "" {
		t.Fatalf("env url endpoint = %+v", ep)
	}

	// 5. Explicit args override env vars.
	if ep := ResolveEndpoint("http://127.0.0.1:48123/", ""); ep.URL != "http://127.0.0.1:48123" || ep.SocketPath != "" {
		t.Fatalf("explicit url endpoint = %+v", ep)
	}
	if ep := ResolveEndpoint("", "/tmp/explicit.sock"); ep.SocketPath != "/tmp/explicit.sock" || ep.URL != "http://localhost" {
		t.Fatalf("explicit socket endpoint = %+v", ep)
	}
}

func TestClientHTTPLoopback(t *testing.T) {
	st := sampleState()
	start0 := int64(1200)
	start1 := int64(5400)
	sampleLyrics := []StructuredLyrics{
		{
			DisplayArtist: "Synthwave",
			DisplayTitle:  "Night Drive",
			Lang:          "en",
			Synced:        true,
			Offset:        -100,
			Kind:          "lyrics",
			Agents:        []LyricAgent{{ID: "v1", Name: "Lead", Role: "main"}},
			Source:        "lrclib",
			Timing:        "line",
			Instrumental:  false,
			Line: []LyricLine{
				{Start: &start0, Type: "lyric", Value: "First line"},
				{Start: &start1, Value: "Second line"},
			},
			CueLine: json.RawMessage(`[{"index":0,"start":1200,"value":"First line"}]`),
		},
	}

	var mu sync.Mutex
	var controls []map[string]any

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "" {
			http.Error(w, `{"error":"cross-origin requests are not allowed"}`, http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Health{OK: true, ProtocolVersion: 1, AppVersion: "0.0.84"})
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(st)
	})
	mux.HandleFunc("/cover", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("trackId") == "missing" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"cover unavailable"}`))
			return
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a})
	})
	mux.HandleFunc("/lyrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("trackId") == "none" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"lyrics unavailable"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(sampleLyrics)
	})
	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		q := strings.TrimSpace(r.URL.Query().Get("q"))
		if q == "" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"search unavailable"}`))
			return
		}
		_ = json.NewEncoder(w).Encode([]SearchResult{
			{ID: "tr-101", Title: "Night Drive", Artist: "Synthwave", Album: "Neon", CoverArt: "al-42"},
		})
	})
	mux.HandleFunc("/control", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(ct), "application/json") {
			w.WriteHeader(http.StatusUnsupportedMediaType)
			_, _ = w.Write([]byte(`{"error":"Content-Type must be application/json"}`))
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var payload map[string]any
		if err := json.Unmarshal(body, &payload); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid JSON"}`))
			return
		}
		if payload["action"] == "badAction" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"unknown or invalid action"}`))
			return
		}
		mu.Lock()
		controls = append(controls, payload)
		mu.Unlock()
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := NewClient(WithURL(srv.URL))
	ctx := context.Background()

	// Health
	h, err := client.Health(ctx)
	if err != nil {
		t.Fatalf("Health: %v", err)
	}
	if !h.OK || h.ProtocolVersion != 1 || h.AppVersion != "0.0.84" {
		t.Fatalf("unexpected Health: %+v", h)
	}

	// State
	gotState, err := client.State(ctx)
	if err != nil {
		t.Fatalf("State: %v", err)
	}
	if gotState.Track == nil || gotState.Track.Title != "Night Drive" || gotState.Session == nil || gotState.Session.Listeners != 2 {
		t.Fatalf("unexpected State: %+v", gotState)
	}

	// Cover (found & not found)
	img, ct, err := client.Cover(ctx, "tr-101")
	if err != nil {
		t.Fatalf("Cover: %v", err)
	}
	if ct != "image/png" || len(img) != 6 {
		t.Fatalf("Cover got ct=%q len=%d", ct, len(img))
	}
	_, _, err = client.Cover(ctx, "missing")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound || apiErr.Message != "cover unavailable" {
		t.Fatalf("Cover missing err = %v, want 404 cover unavailable", err)
	}

	// Lyrics & LyricsRaw
	rawLyrics, err := client.LyricsRaw(ctx, "tr-101")
	if err != nil {
		t.Fatalf("LyricsRaw: %v", err)
	}
	if len(rawLyrics) == 0 || rawLyrics[0] != '[' {
		t.Fatalf("unexpected LyricsRaw: %s", string(rawLyrics))
	}
	lyrics, err := client.Lyrics(ctx, "")
	if err != nil {
		t.Fatalf("Lyrics: %v", err)
	}
	if len(lyrics) != 1 || !lyrics[0].Synced || lyrics[0].DisplayArtist != "Synthwave" || lyrics[0].Kind != "lyrics" || len(lyrics[0].Agents) != 1 || len(lyrics[0].Line) != 2 || lyrics[0].Line[0].Type != "lyric" || lyrics[0].Line[0].Start == nil || *lyrics[0].Line[0].Start != 1200 {
		t.Fatalf("unexpected Lyrics: %+v", lyrics)
	}
	if _, err := client.Lyrics(ctx, "none"); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("Lyrics none err = %v, want 404", err)
	}

	// Search
	results, err := client.Search(ctx, "night")
	if err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(results) != 1 || results[0].ID != "tr-101" || results[0].Title != "Night Drive" {
		t.Fatalf("unexpected Search results: %+v", results)
	}
	if _, err := client.Search(ctx, ""); !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
		t.Fatalf("Search empty err = %v, want 404", err)
	}

	// Typed Controls (including falsy/zero values like Seek(0), SetVolume(0), SetShuffle(false))
	calls := []func() error{
		func() error { return client.Play(ctx) },
		func() error { return client.Pause(ctx) },
		func() error { return client.TogglePlayPause(ctx) },
		func() error { return client.Stop(ctx) },
		func() error { return client.Next(ctx) },
		func() error { return client.Previous(ctx) },
		func() error { return client.Seek(ctx, 0) },
		func() error { return client.SeekRelative(ctx, -5000) },
		func() error { return client.SetVolume(ctx, 0.0) },
		func() error { return client.ToggleShuffle(ctx) },
		func() error { return client.SetShuffle(ctx, false) },
		func() error { return client.CycleRepeat(ctx) },
		func() error { return client.SetRepeat(ctx, RepeatOne) },
		func() error { return client.SetSpeed(ctx, 1.25) },
		func() error { return client.ToggleStar(ctx) },
		func() error { return client.PlayTrack(ctx, "tr-101") },
		func() error { return client.RaiseWindow(ctx) },
		func() error { return client.ToggleWindow(ctx) },
	}
	for i, fn := range calls {
		if err := fn(); err != nil {
			t.Fatalf("control call %d failed: %v", i, err)
		}
	}

	// Error handling on Control
	err = client.Control(ctx, "badAction", nil)
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusBadRequest || apiErr.Message != "unknown or invalid action" {
		t.Fatalf("Control badAction err = %v, want 400", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(controls) != len(calls) {
		t.Fatalf("recorded %d controls, want %d", len(controls), len(calls))
	}

	// Verify zero/false values were NOT dropped by JSON marshaling, and nil values WERE omitted.
	if _, hasVal := controls[0]["value"]; hasVal {
		t.Errorf("play should omit value, got %+v", controls[0])
	}
	if v, hasVal := controls[6]["value"]; !hasVal || v != float64(0) {
		t.Errorf("seek(0) must include value 0, got %+v", controls[6])
	}
	if v, hasVal := controls[8]["value"]; !hasVal || v != float64(0) {
		t.Errorf("volume(0.0) must include value 0, got %+v", controls[8])
	}
	if _, hasVal := controls[9]["value"]; hasVal {
		t.Errorf("toggleShuffle should omit value, got %+v", controls[9])
	}
	if v, hasVal := controls[10]["value"]; !hasVal || v != false {
		t.Errorf("setShuffle(false) must include value false, got %+v", controls[10])
	}
	if v, hasVal := controls[12]["value"]; !hasVal || v != "one" {
		t.Errorf("setRepeat(RepeatOne) must send \"one\", got %+v", controls[12])
	}
	if tid, hasTID := controls[15]["trackId"]; !hasTID || tid != "tr-101" {
		t.Errorf("playTrack must send trackId \"tr-101\", got %+v", controls[15])
	}
}

func TestClientUnixSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix domain sockets are not used on windows")
	}

	// Keep socket path short (macOS/Linux sun_path limit ~104 chars).
	sockDir, err := os.MkdirTemp("", "kikite-ipc-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sockPath := filepath.Join(sockDir, "ipc.sock")

	ln, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix: %v", err)
	}
	defer ln.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(Health{OK: true, ProtocolVersion: 1, AppVersion: "0.0.84"})
	})
	mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(sampleState())
	})
	mux.HandleFunc("/control", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer srv.Close()

	client := NewClient(WithSocket(sockPath))
	ctx := context.Background()

	h, err := client.Health(ctx)
	if err != nil || !h.OK {
		t.Fatalf("unix Health = %+v, err=%v", h, err)
	}
	st, err := client.State(ctx)
	if err != nil || st.Track == nil || st.Track.ID != "tr-101" {
		t.Fatalf("unix State = %+v, err=%v", st, err)
	}
	if err := client.TogglePlayPause(ctx); err != nil {
		t.Fatalf("unix Control error: %v", err)
	}
}

func TestClientStaleUnixSocketFallback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("unix domain sockets are not used on windows")
	}

	tmp := t.TempDir()
	discPath := setDiscoveryEnv(t, tmp)
	t.Setenv(EnvURL, "")
	t.Setenv(EnvSocket, "")

	// Create a stale Unix domain socket file (bound then closed, leaving socket inode on disk).
	sockDir, err := os.MkdirTemp("", "kikite-stale-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	staleSock := filepath.Join(sockDir, "ipc.sock")

	// Creating a regular file or closed socket triggers ECONNREFUSED/ENOTSOCK on dial.
	if err := os.WriteFile(staleSock, nil, 0o600); err != nil {
		t.Fatalf("create stale socket file: %v", err)
	}

	t.Run("falls back to loopback HTTP for GET, POST, and SSE", func(t *testing.T) {
		var mu sync.Mutex
		var lastAction string
		var lastVol float64

		st := sampleState()
		rawState, _ := json.Marshal(st)

		mux := http.NewServeMux()
		mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(Health{OK: true, ProtocolVersion: 1, AppVersion: "0.0.84"})
		})
		mux.HandleFunc("/state", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(st)
		})
		mux.HandleFunc("/control", func(w http.ResponseWriter, r *http.Request) {
			var payload map[string]any
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
				return
			}
			mu.Lock()
			if a, ok := payload["action"].(string); ok {
				lastAction = a
			}
			if v, ok := payload["value"].(float64); ok {
				lastVol = v
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true}`))
		})
		mux.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
			_, _ = fmt.Fprintf(w, "event: state\ndata: %s\n\n", rawState)
		})

		srv := httptest.NewServer(mux)
		defer srv.Close()

		writeDiscoveryJSON(t, discPath, Discovery{
			ProtocolVersion: 1,
			URL:             srv.URL,
			SocketPath:      staleSock,
		})

		client := NewClient()
		ctx := context.Background()

		ep := client.Endpoint()
		if ep.SocketPath != staleSock || ep.FallbackURL != srv.URL {
			t.Fatalf("unexpected endpoint: %+v", ep)
		}

		h, err := client.Health(ctx)
		if err != nil || !h.OK {
			t.Fatalf("Health fallback failed: h=%+v err=%v", h, err)
		}

		gotState, err := client.State(ctx)
		if err != nil || gotState.Track == nil || gotState.Track.ID != "tr-101" {
			t.Fatalf("State fallback failed: st=%+v err=%v", gotState, err)
		}

		// POST /control must preserve its JSON body across fallback retry.
		if err := client.SetVolume(ctx, 0.42); err != nil {
			t.Fatalf("Control fallback failed: %v", err)
		}
		mu.Lock()
		gotAction, gotVol := lastAction, lastVol
		mu.Unlock()
		if gotAction != "volume" || gotVol != 0.42 {
			t.Fatalf("Control fallback body lost: action=%q vol=%v", gotAction, gotVol)
		}

		// SSE Watch must also fall back cleanly.
		var watched []State
		err = client.Watch(ctx, func(s State) { watched = append(watched, s) })
		if !errors.Is(err, io.EOF) || len(watched) != 1 || watched[0].Track == nil || watched[0].Track.ID != "tr-101" {
			t.Fatalf("Watch fallback failed: watched=%+v err=%v", watched, err)
		}
	})

	t.Run("fails cleanly when neither socket nor loopback URL is reachable", func(t *testing.T) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		deadAddr := ln.Addr().String()
		_ = ln.Close()

		writeDiscoveryJSON(t, discPath, Discovery{
			ProtocolVersion: 1,
			URL:             "http://" + deadAddr,
			SocketPath:      staleSock,
		})

		client := NewClient()
		_, err = client.Health(context.Background())
		if err == nil {
			t.Fatal("expected error when both stale socket and fallback URL are unreachable")
		}
		if !strings.Contains(err.Error(), staleSock) || !strings.Contains(err.Error(), deadAddr) {
			t.Fatalf("expected error to mention both socket and fallback URL, got: %v", err)
		}
	})

	t.Run("explicit WithSocket does not silently fall back to HTTP", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Error("explicit WithSocket should not fall back to HTTP")
		}))
		defer srv.Close()

		writeDiscoveryJSON(t, discPath, Discovery{
			ProtocolVersion: 1,
			URL:             srv.URL,
			SocketPath:      staleSock,
		})

		client := NewClient(WithSocket(staleSock))
		if _, err := client.Health(context.Background()); err == nil {
			t.Fatal("expected error for explicit stale WithSocket")
		}
	})
}

func TestWatchSSE(t *testing.T) {
	st1 := sampleState()
	st2 := sampleState()
	st2.Playing = false
	st2.Track = &Track{ID: "tr-202", Title: "Afterglow", Artist: "Dream"}

	raw1, _ := json.Marshal(st1)
	raw2, _ := json.Marshal(st2)

	// Split raw2 across multiple data: lines to verify SSE multi-line joining.
	mid := len(raw2) / 2
	partA := string(raw2[:mid])
	partB := string(raw2[mid:])

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/events" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		flusher, _ := w.(http.Flusher)

		_, _ = fmt.Fprintf(w, ": keepalive\n\n")
		_, _ = fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw1)
		_, _ = fmt.Fprintf(w, ": keepalive\n\n")
		_, _ = fmt.Fprintf(w, "event: ignored\ndata: {\"hello\":\"world\"}\n\n")
		_, _ = fmt.Fprintf(w, "event: state\r\ndata: %s\r\ndata: %s\r\n\r\n", partA, partB)
		if flusher != nil {
			flusher.Flush()
		}
	}))
	defer srv.Close()

	client := NewClient(WithURL(srv.URL))
	var got []State
	err := client.Watch(context.Background(), func(s State) {
		got = append(got, s)
	})
	if !errors.Is(err, io.EOF) {
		t.Fatalf("Watch err = %v, want io.EOF", err)
	}
	if len(got) != 2 {
		t.Fatalf("received %d states, want 2", len(got))
	}
	if got[0].Track == nil || got[0].Track.ID != "tr-101" || !got[0].Playing {
		t.Fatalf("state[0] = %+v", got[0])
	}
	if got[1].Track == nil || got[1].Track.ID != "tr-202" || got[1].Playing {
		t.Fatalf("state[1] = %+v", got[1])
	}
}

func TestWatchLoopDisconnectAndEndpointRediscovery(t *testing.T) {
	tmp := t.TempDir()
	discPath := setDiscoveryEnv(t, tmp)
	t.Setenv(EnvURL, "")
	t.Setenv(EnvSocket, "")

	// Server 1: emits one state, then closes stream to simulate Kikite shutdown.
	st1 := sampleState()
	st1.Track = &Track{ID: "tr-first", Title: "First Server"}
	raw1, _ := json.Marshal(st1)

	var srv1Hits atomic.Int32
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if srv1Hits.Add(1) > 1 {
			// Refuse subsequent connections before discovery swaps to srv2.
			http.Error(w, `{"error":"shutting down"}`, http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		_, _ = fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw1)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
	}))
	defer srv1.Close()

	// Server 2: simulates Kikite restarted on a brand new port.
	st2 := sampleState()
	st2.Track = &Track{ID: "tr-second", Title: "Second Server"}
	raw2, _ := json.Marshal(st2)

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
		_, _ = fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw2)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		<-r.Context().Done()
	}))
	defer srv2.Close()

	// Point ipc.json initially at Server 1.
	writeDiscoveryJSON(t, discPath, Discovery{
		ProtocolVersion: 1,
		URL:             srv1.URL,
	})

	client := NewClient()
	client.watchBackoffMin = 15 * time.Millisecond
	client.watchBackoffMax = 40 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var mu sync.Mutex
	var events []*State
	nilCount := 0

	done := make(chan error, 1)
	go func() {
		done <- client.WatchLoop(ctx, func(st *State) {
			mu.Lock()
			events = append(events, st)
			if st == nil {
				nilCount++
				// Switch discovery to Server 2 after disconnect so reconnect discovers new port.
				if nilCount == 1 {
					writeDiscoveryJSON(t, discPath, Discovery{
						ProtocolVersion: 1,
						URL:             srv2.URL,
					})
				}
			} else if st.Track != nil && st.Track.ID == "tr-second" {
				cancel()
			}
			mu.Unlock()
		})
	}()

	if err := <-done; err != nil {
		t.Fatalf("WatchLoop returned error: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(events) != 3 {
		t.Fatalf("expected 3 events [state1, nil, state2], got %d: %+v", len(events), events)
	}
	if events[0] == nil || events[0].Track == nil || events[0].Track.ID != "tr-first" {
		t.Fatalf("events[0] = %+v, want tr-first", events[0])
	}
	if events[1] != nil {
		t.Fatalf("events[1] = %+v, want nil disconnect marker", events[1])
	}
	if events[2] == nil || events[2].Track == nil || events[2].Track.ID != "tr-second" {
		t.Fatalf("events[2] = %+v, want tr-second", events[2])
	}
}

func TestWatchLoopEmitsNilOnlyOnceWhileOffline(t *testing.T) {
	// Bind and immediately close a local port so dials fail immediately.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	client := NewClient(WithURL("http://" + addr))
	client.watchBackoffMin = 10 * time.Millisecond
	client.watchBackoffMax = 20 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Millisecond)
	defer cancel()

	var nilCount atomic.Int32
	if err := client.WatchLoop(ctx, func(st *State) {
		if st == nil {
			nilCount.Add(1)
		}
	}); err != nil {
		t.Fatalf("WatchLoop error: %v", err)
	}

	if got := nilCount.Load(); got != 1 {
		t.Fatalf("nil emitted %d times while offline, want 1", got)
	}
}
