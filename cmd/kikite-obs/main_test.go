package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

func readFileStr(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func assertNotExists(t *testing.T, path string) {
	t.Helper()
	_, err := os.Stat(path)
	if !os.IsNotExist(err) {
		t.Fatalf("expected %s not to exist, got err=%v", path, err)
	}
}

func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir %s: %v", dir, err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("unexpected leftover temp file: %s", e.Name())
		}
	}
}

func waitForCondition(t *testing.T, timeout time.Duration, desc string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", desc)
}

func TestParseFlagsAndVersion(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		var stderr bytes.Buffer
		cfg, err := parseFlags(nil, &stderr)
		if err != nil {
			t.Fatalf("parseFlags failed: %v", err)
		}
		if cfg.outDir != "./kikite-obs" {
			t.Errorf("outDir = %q, want ./kikite-obs", cfg.outDir)
		}
		if cfg.coverName != "cover.jpg" {
			t.Errorf("coverName = %q, want cover.jpg", cfg.coverName)
		}
		if cfg.format != "{artist} — {title}" {
			t.Errorf("format = %q, want default format", cfg.format)
		}
		if cfg.clearWhenPaused {
			t.Errorf("clearWhenPaused = true, want false")
		}
	})

	t.Run("version flag", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run(context.Background(), []string{"--version"}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		want := "kikite-obs " + version + "\n"
		if stdout.String() != want {
			t.Errorf("stdout = %q, want %q", stdout.String(), want)
		}
	})

	t.Run("invalid cover-name rejected", func(t *testing.T) {
		var stderr bytes.Buffer
		for _, bad := range []string{"", ".", "..", "sub/cover.jpg", `sub\cover.jpg`, "C:cover.jpg"} {
			if _, err := parseFlags([]string{"--cover-name", bad}, &stderr); err == nil {
				t.Errorf("expected error for --cover-name %q", bad)
			}
		}
	})

	t.Run("url and socket mutually exclusive", func(t *testing.T) {
		var stderr bytes.Buffer
		if _, err := parseFlags([]string{"--url", "http://127.0.0.1:47823", "--socket", "/tmp/k.sock"}, &stderr); err == nil {
			t.Fatalf("expected error when both --url and --socket are provided")
		}
	})
}

func TestSyncFileCreationCoverDedupAndNoRedundantWrites(t *testing.T) {
	var coverCalls atomic.Int32
	coverPayloadA := []byte("\xff\xd8\xff\xe0FAKE-JPEG-TRACK-A")
	coverPayloadB := []byte("\x89PNG\r\n\x1a\nFAKE-PNG-TRACK-B")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cover" {
			http.NotFound(w, r)
			return
		}
		coverCalls.Add(1)
		switch r.URL.Query().Get("trackId") {
		case "track-a":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(coverPayloadA)
		case "track-b":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(coverPayloadB)
		case "track-nocover":
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":"no cover"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	outDir := t.TempDir()
	client := ipc.NewClient(ipc.WithURL(srv.URL))
	cfg := config{
		outDir:    outDir,
		coverName: "artwork.jpg",
		format:    defaultFormat,
	}

	var writeCount atomic.Int32
	s := newSyncer(cfg, client, &bytes.Buffer{})
	s.writeFile = func(path string, data []byte) error {
		writeCount.Add(1)
		return writeFileAtomic(path, data)
	}

	ctx := context.Background()
	stateA := &ipc.State{
		Playing:    true,
		PositionMs: 1000,
		Track: &ipc.Track{
			ID:     "track-a",
			Title:  "Midnight City",
			Artist: "M83",
			Album:  "Hurry Up, We're Dreaming",
		},
	}

	if err := s.Sync(ctx, stateA); err != nil {
		t.Fatalf("first Sync failed: %v", err)
	}

	if got := readFileStr(t, filepath.Join(outDir, "now-playing.txt")); got != "M83 — Midnight City" {
		t.Errorf("now-playing.txt = %q", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "title.txt")); got != "Midnight City" {
		t.Errorf("title.txt = %q", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "artist.txt")); got != "M83" {
		t.Errorf("artist.txt = %q", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "album.txt")); got != "Hurry Up, We're Dreaming" {
		t.Errorf("album.txt = %q", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "status.txt")); got != "playing" {
		t.Errorf("status.txt = %q", got)
	}
	gotCover, err := os.ReadFile(filepath.Join(outDir, "artwork.jpg"))
	if err != nil {
		t.Fatalf("read artwork.jpg: %v", err)
	}
	if !bytes.Equal(gotCover, coverPayloadA) {
		t.Errorf("cover bytes mismatch")
	}
	if coverCalls.Load() != 1 {
		t.Errorf("coverCalls = %d, want 1", coverCalls.Load())
	}
	// 5 text files + 1 cover file = 6 writes
	if writeCount.Load() != 6 {
		t.Errorf("writeCount = %d, want 6", writeCount.Load())
	}
	assertNoTempFiles(t, outDir)

	// Repeated state events for the same track (e.g., seek/position update) must
	// not re-fetch /cover or rewrite any files.
	stateA2 := *stateA
	stateA2.PositionMs = 45000
	for i := 0; i < 3; i++ {
		if err := s.Sync(ctx, &stateA2); err != nil {
			t.Fatalf("repeat Sync %d failed: %v", i, err)
		}
	}
	if coverCalls.Load() != 1 {
		t.Errorf("coverCalls after repeated same-track events = %d, want 1", coverCalls.Load())
	}
	if writeCount.Load() != 6 {
		t.Errorf("writeCount after repeated same-track events = %d, want 6 (no redundant writes)", writeCount.Load())
	}

	// Pausing without --clear-when-paused should ONLY rewrite status.txt and keep cover + text.
	stateAPaused := *stateA
	stateAPaused.Playing = false
	if err := s.Sync(ctx, &stateAPaused); err != nil {
		t.Fatalf("paused Sync failed: %v", err)
	}
	if got := readFileStr(t, filepath.Join(outDir, "status.txt")); got != "paused" {
		t.Errorf("status.txt = %q, want paused", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "now-playing.txt")); got != "M83 — Midnight City" {
		t.Errorf("now-playing.txt should remain populated when clearWhenPaused=false, got %q", got)
	}
	if coverCalls.Load() != 1 {
		t.Errorf("coverCalls after pause = %d, want 1", coverCalls.Load())
	}
	if writeCount.Load() != 7 {
		t.Errorf("writeCount after pause = %d, want 7 (only status.txt updated)", writeCount.Load())
	}

	// Switching to Track B fetches new cover and updates changed files.
	stateB := &ipc.State{
		Playing: true,
		Track: &ipc.Track{
			ID:     "track-b",
			Title:  "Wait",
			Artist: "M83",
			Album:  "Hurry Up, We're Dreaming",
		},
	}
	if err := s.Sync(ctx, stateB); err != nil {
		t.Fatalf("Track B Sync failed: %v", err)
	}
	if coverCalls.Load() != 2 {
		t.Errorf("coverCalls after track change = %d, want 2", coverCalls.Load())
	}
	gotCoverB, err := os.ReadFile(filepath.Join(outDir, "artwork.jpg"))
	if err != nil {
		t.Fatalf("read artwork.jpg for track B: %v", err)
	}
	if !bytes.Equal(gotCoverB, coverPayloadB) {
		t.Errorf("cover B bytes mismatch")
	}
	// Only now-playing.txt, title.txt, status.txt, artwork.jpg changed (artist.txt & album.txt unchanged!).
	if writeCount.Load() != 11 {
		t.Errorf("writeCount after track B = %d, want 11 (artist & album skipped)", writeCount.Load())
	}

	// Switching to a track with 404 cover removes stale cover and deduplicates 404.
	stateNoCover := &ipc.State{
		Playing: true,
		Track: &ipc.Track{
			ID:     "track-nocover",
			Title:  "Untitled",
			Artist: "Unknown",
			Album:  "",
		},
	}
	if err := s.Sync(ctx, stateNoCover); err != nil {
		t.Fatalf("no-cover Sync failed: %v", err)
	}
	assertNotExists(t, filepath.Join(outDir, "artwork.jpg"))
	if coverCalls.Load() != 3 {
		t.Errorf("coverCalls = %d, want 3", coverCalls.Load())
	}
	// Repeating the same 404 track should not hammer /cover again.
	if err := s.Sync(ctx, stateNoCover); err != nil {
		t.Fatalf("repeat no-cover Sync failed: %v", err)
	}
	if coverCalls.Load() != 3 {
		t.Errorf("coverCalls after repeating 404 track = %d, want 3", coverCalls.Load())
	}
	assertNoTempFiles(t, outDir)
}

func TestCustomFormatTemplate(t *testing.T) {
	tests := []struct {
		name   string
		format string
		track  ipc.Track
		want   string
	}{
		{
			name:   "default with artist and title",
			format: defaultFormat,
			track:  ipc.Track{ID: "1", Artist: "Daft Punk", Title: "Voyager", Album: "Discovery"},
			want:   "Daft Punk — Voyager",
		},
		{
			name:   "default with missing artist",
			format: defaultFormat,
			track:  ipc.Track{ID: "2", Artist: "   ", Title: "Untitled Instrumental", Album: "Demo"},
			want:   "Untitled Instrumental",
		},
		{
			name:   "default with artists slice fallback",
			format: defaultFormat,
			track:  ipc.Track{ID: "2b", Artist: "", Artists: []string{"A", "B"}, Title: "Collab"},
			want:   "A, B — Collab",
		},
		{
			name:   "default with missing title",
			format: defaultFormat,
			track:  ipc.Track{ID: "2c", Artist: "Artist Only", Title: "  "},
			want:   "Artist Only",
		},
		{
			name:   "custom template with album",
			format: "♫ {title} by {artist} [{album}]",
			track:  ipc.Track{ID: "3", Artist: "Nujabes", Title: "Feather", Album: "Modal Soul"},
			want:   "♫ Feather by Nujabes [Modal Soul]",
		},
		{
			name:   "custom template single-pass prevents double substitution",
			format: "{artist} - {title}",
			track:  ipc.Track{ID: "4", Artist: "{title}", Title: "Real Title", Album: "A"},
			want:   "{title} - Real Title",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			outDir := t.TempDir()
			s := newSyncer(config{
				outDir:    outDir,
				coverName: defaultCoverName,
				format:    tc.format,
			}, nil, &bytes.Buffer{})

			tr := tc.track
			if err := s.Sync(context.Background(), &ipc.State{Playing: true, Track: &tr}); err != nil {
				t.Fatalf("Sync failed: %v", err)
			}
			if got := readFileStr(t, filepath.Join(outDir, "now-playing.txt")); got != tc.want {
				t.Errorf("now-playing.txt = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClearWhenPausedAndResumeRestoresCover(t *testing.T) {
	var coverCalls atomic.Int32
	coverData := []byte("JPEGDATA")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/cover" {
			coverCalls.Add(1)
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(coverData)
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	outDir := t.TempDir()
	client := ipc.NewClient(ipc.WithURL(srv.URL))
	s := newSyncer(config{
		outDir:          outDir,
		clearWhenPaused: true,
		coverName:       defaultCoverName,
		format:          defaultFormat,
	}, client, &bytes.Buffer{})

	ctx := context.Background()
	tr := &ipc.Track{ID: "t1", Title: "Aruarian Dance", Artist: "Nujabes", Album: "Departure"}

	// Playing -> files populated + cover written
	if err := s.Sync(ctx, &ipc.State{Playing: true, Track: tr}); err != nil {
		t.Fatalf("playing sync failed: %v", err)
	}
	if got := readFileStr(t, filepath.Join(outDir, "now-playing.txt")); got != "Nujabes — Aruarian Dance" {
		t.Errorf("now-playing.txt = %q", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "status.txt")); got != "playing" {
		t.Errorf("status.txt = %q", got)
	}
	if _, err := os.Stat(filepath.Join(outDir, "cover.jpg")); err != nil {
		t.Fatalf("expected cover.jpg to exist: %v", err)
	}
	if coverCalls.Load() != 1 {
		t.Fatalf("coverCalls = %d, want 1", coverCalls.Load())
	}

	// Paused with --clear-when-paused -> text blanked, status is paused, cover removed
	if err := s.Sync(ctx, &ipc.State{Playing: false, Track: tr}); err != nil {
		t.Fatalf("paused sync failed: %v", err)
	}
	for _, f := range []string{"now-playing.txt", "title.txt", "artist.txt", "album.txt"} {
		if got := readFileStr(t, filepath.Join(outDir, f)); got != "" {
			t.Errorf("%s = %q, want empty string", f, got)
		}
	}
	if got := readFileStr(t, filepath.Join(outDir, "status.txt")); got != "paused" {
		t.Errorf("status.txt = %q, want paused", got)
	}
	assertNotExists(t, filepath.Join(outDir, "cover.jpg"))

	// Resuming the same track must restore both text files and cover.jpg
	if err := s.Sync(ctx, &ipc.State{Playing: true, Track: tr}); err != nil {
		t.Fatalf("resume sync failed: %v", err)
	}
	if got := readFileStr(t, filepath.Join(outDir, "now-playing.txt")); got != "Nujabes — Aruarian Dance" {
		t.Errorf("now-playing.txt after resume = %q", got)
	}
	if got := readFileStr(t, filepath.Join(outDir, "status.txt")); got != "playing" {
		t.Errorf("status.txt after resume = %q", got)
	}
	gotCover, err := os.ReadFile(filepath.Join(outDir, "cover.jpg"))
	if err != nil {
		t.Fatalf("expected cover.jpg restored after resume: %v", err)
	}
	if !bytes.Equal(gotCover, coverData) {
		t.Errorf("restored cover data mismatch")
	}
	if coverCalls.Load() != 2 {
		t.Errorf("coverCalls after resume = %d, want 2", coverCalls.Load())
	}
}

func TestEndToEndSSEWatchStopAndDisconnectClearsFiles(t *testing.T) {
	var (
		mu         sync.Mutex
		sseClients = make(chan chan string, 4)
		coverCalls atomic.Int32
	)
	coverBytes := []byte("COVER-SSE-BYTES")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cover":
			coverCalls.Add(1)
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(coverBytes)
		case "/events":
			flusher, ok := w.(http.Flusher)
			if !ok {
				http.Error(w, "no flusher", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusOK)
			flusher.Flush()

			ch := make(chan string, 8)
			mu.Lock()
			sseClients <- ch
			mu.Unlock()

			for {
				select {
				case <-r.Context().Done():
					return
				case frame, open := <-ch:
					if !open {
						return
					}
					_, _ = fmt.Fprint(w, frame)
					flusher.Flush()
				}
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	outDir := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var stdout, stderr bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{
			"--url", srv.URL,
			"--out-dir", outDir,
			"--format", "{title} / {artist} ({album})",
		}, &stdout, &stderr)
	}()

	var stream chan string
	select {
	case stream = <-sseClients:
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for SSE client connection (stderr: %s)", stderr.String())
	}

	sendState := func(st ipc.State) {
		b, err := json.Marshal(st)
		if err != nil {
			t.Fatalf("marshal state: %v", err)
		}
		stream <- fmt.Sprintf("event: state\ndata: %s\n\n", b)
	}

	// 1. Send playing state twice for the same track.
	playingState := ipc.State{
		Playing:    true,
		PositionMs: 1000,
		Track: &ipc.Track{
			ID:     "sse-1",
			Title:  "Resonance",
			Artist: "HOME",
			Album:  "Odyssey",
		},
	}
	sendState(playingState)
	playingState.PositionMs = 5000
	sendState(playingState)

	waitForCondition(t, 3*time.Second, "playing files written", func() bool {
		b, err := os.ReadFile(filepath.Join(outDir, "now-playing.txt"))
		if err != nil || string(b) != "Resonance / HOME (Odyssey)" {
			return false
		}
		c, err := os.ReadFile(filepath.Join(outDir, "cover.jpg"))
		return err == nil && bytes.Equal(c, coverBytes)
	})

	if got := readFileStr(t, filepath.Join(outDir, "status.txt")); got != "playing" {
		t.Errorf("status.txt = %q, want playing", got)
	}
	if coverCalls.Load() != 1 {
		t.Errorf("coverCalls = %d, want 1", coverCalls.Load())
	}

	// 2. Send stopped state (Track == nil) -> clears text files, removes cover, sets status=stopped.
	sendState(ipc.State{Playing: false, Track: nil})
	waitForCondition(t, 3*time.Second, "stopped state cleared", func() bool {
		st, err := os.ReadFile(filepath.Join(outDir, "status.txt"))
		if err != nil || string(st) != "stopped" {
			return false
		}
		_, covErr := os.Stat(filepath.Join(outDir, "cover.jpg"))
		return os.IsNotExist(covErr)
	})
	for _, f := range []string{"now-playing.txt", "title.txt", "artist.txt", "album.txt"} {
		if got := readFileStr(t, filepath.Join(outDir, f)); got != "" {
			t.Errorf("after stop, %s = %q, want empty", f, got)
		}
	}

	// 3. Play again, then drop the SSE stream (disconnect) -> WatchLoop sends nil -> clears files.
	sendState(playingState)
	waitForCondition(t, 3*time.Second, "playing state restored before disconnect", func() bool {
		st, err := os.ReadFile(filepath.Join(outDir, "status.txt"))
		if err != nil || string(st) != "playing" {
			return false
		}
		_, covErr := os.Stat(filepath.Join(outDir, "cover.jpg"))
		return covErr == nil
	})
	if coverCalls.Load() != 2 {
		t.Errorf("coverCalls after stop->play = %d, want 2", coverCalls.Load())
	}

	// Close the SSE stream to simulate Kikite quitting/disconnecting.
	close(stream)

	waitForCondition(t, 3*time.Second, "disconnect state cleared", func() bool {
		st, err := os.ReadFile(filepath.Join(outDir, "status.txt"))
		if err != nil || string(st) != "stopped" {
			return false
		}
		np, err := os.ReadFile(filepath.Join(outDir, "now-playing.txt"))
		if err != nil || string(np) != "" {
			return false
		}
		_, covErr := os.Stat(filepath.Join(outDir, "cover.jpg"))
		return os.IsNotExist(covErr)
	})

	// 4. Graceful shutdown via context cancellation.
	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("run exited with code %d, want 0 (stderr: %s)", code, stderr.String())
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for graceful shutdown")
	}
	assertNoTempFiles(t, outDir)
}
