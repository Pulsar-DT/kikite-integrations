package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

type invocation struct {
	bin  string
	args []string
}

type mockRunner struct {
	mu      sync.Mutex
	calls   []invocation
	errNext error
	notify  chan invocation
}

func newMockRunner() *mockRunner {
	return &mockRunner{
		notify: make(chan invocation, 32),
	}
}

func (m *mockRunner) run(_ context.Context, bin string, args []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.errNext != nil {
		err := m.errNext
		m.errNext = nil
		return err
	}
	inv := invocation{
		bin:  bin,
		args: slices.Clone(args),
	}
	m.calls = append(m.calls, inv)
	select {
	case m.notify <- inv:
	default:
	}
	return nil
}

func (m *mockRunner) snapshot() []invocation {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]invocation, len(m.calls))
	copy(out, m.calls)
	return out
}

func TestFormatLabelPlaying(t *testing.T) {
	st := &ipc.State{
		Playing: true,
		Track: &ipc.Track{
			ID:     "tr-1",
			Artist: "Daft Punk",
			Title:  "Digital Love",
		},
	}

	drawing, icon, label := formatLabel(st, 44)
	if !drawing {
		t.Fatalf("expected drawing=true")
	}
	if icon != iconPlaying {
		t.Fatalf("expected play icon %q, got %q", iconPlaying, icon)
	}
	if label != "Daft Punk — Digital Love" {
		t.Fatalf("unexpected label %q", label)
	}
}

func TestFormatLabelPausedAndStarred(t *testing.T) {
	t.Run("state starred", func(t *testing.T) {
		st := &ipc.State{
			Playing: false,
			Starred: true,
			Track: &ipc.Track{
				ID:     "tr-2",
				Artist: "Nujabes",
				Title:  "Feather",
			},
		}

		drawing, icon, label := formatLabel(st, 44)
		if !drawing {
			t.Fatalf("expected drawing=true")
		}
		if icon != iconPaused {
			t.Fatalf("expected pause icon %q, got %q", iconPaused, icon)
		}
		if label != "Nujabes — Feather ★" {
			t.Fatalf("unexpected label %q", label)
		}
	})

	t.Run("track starred fallback and missing metadata", func(t *testing.T) {
		st := &ipc.State{
			Playing: false,
			Track: &ipc.Track{
				ID:      "tr-3",
				Artists: []string{"A", "B"},
				Starred: true,
			},
		}

		drawing, icon, label := formatLabel(st, 44)
		if !drawing || icon != iconPaused {
			t.Fatalf("unexpected drawing=%v icon=%q", drawing, icon)
		}
		if label != "A, B — Unknown Track ★" {
			t.Fatalf("unexpected label %q", label)
		}
	})

	t.Run("unknown artist and track", func(t *testing.T) {
		st := &ipc.State{
			Playing: true,
			Track:   &ipc.Track{ID: "tr-4"},
		}
		_, _, label := formatLabel(st, 44)
		if label != "Unknown Artist — Unknown Track" {
			t.Fatalf("unexpected label %q", label)
		}
	})
}

func TestFormatLabelTruncation(t *testing.T) {
	t.Run("ascii truncation", func(t *testing.T) {
		st := &ipc.State{
			Playing: true,
			Track: &ipc.Track{
				ID:     "tr-long",
				Artist: "The Smashing Pumpkins",
				Title:  "Tonight, Tonight (Remastered)",
			},
		}

		_, _, label := formatLabel(st, 20)
		if n := utf8.RuneCountInString(label); n > 20 {
			t.Fatalf("expected <= 20 runes, got %d (%q)", n, label)
		}
		if !strings.HasSuffix(label, "…") {
			t.Fatalf("expected ellipsis suffix, got %q", label)
		}
	})

	t.Run("multibyte utf8 rune truncation", func(t *testing.T) {
		st := &ipc.State{
			Playing: true,
			Track: &ipc.Track{
				ID:     "tr-jp",
				Artist: "宇多田ヒカル",
				Title:  "桜流し〜とても長い曲のタイトル〜",
			},
		}

		_, _, label := formatLabel(st, 12)
		if !utf8.ValidString(label) {
			t.Fatalf("invalid utf-8 label: %q", label)
		}
		if n := utf8.RuneCountInString(label); n > 12 {
			t.Fatalf("expected <= 12 runes, got %d (%q)", n, label)
		}
		if !strings.HasSuffix(label, "…") {
			t.Fatalf("expected ellipsis suffix, got %q", label)
		}
	})

	t.Run("long starred preserves star within max-len", func(t *testing.T) {
		st := &ipc.State{
			Playing: false,
			Starred: true,
			Track: &ipc.Track{
				ID:     "tr-long-star",
				Artist: "King Gizzard & The Lizard Wizard",
				Title:  "Nonagon Infinity Opens The Door",
			},
		}

		_, _, label := formatLabel(st, 24)
		if n := utf8.RuneCountInString(label); n > 24 {
			t.Fatalf("expected <= 24 runes, got %d (%q)", n, label)
		}
		if !strings.HasSuffix(label, "… ★") {
			t.Fatalf("expected truncated starred suffix '… ★', got %q", label)
		}
	})
}

func TestUpdaterStoppedAndNilDrawingOff(t *testing.T) {
	mr := newMockRunner()
	u := newUpdater(config{
		item:       "kikite",
		maxLen:     44,
		sketchybar: "/opt/homebrew/bin/sketchybar",
	}, nil, mr.run, &bytes.Buffer{})

	ctx := context.Background()

	// Nil state (disconnected) -> drawing=off
	if err := u.handleState(ctx, nil); err != nil {
		t.Fatalf("handleState(nil): %v", err)
	}
	// Stopped state (no track) -> identical drawing=off, deduplicated
	if err := u.handleState(ctx, &ipc.State{Playing: false, Track: nil}); err != nil {
		t.Fatalf("handleState(stopped): %v", err)
	}

	calls := mr.snapshot()
	if len(calls) != 1 {
		t.Fatalf("expected 1 deduplicated call, got %d: %#v", len(calls), calls)
	}
	if calls[0].bin != "/opt/homebrew/bin/sketchybar" {
		t.Fatalf("unexpected bin %q", calls[0].bin)
	}
	want := []string{"--set", "kikite", "drawing=off"}
	if !slices.Equal(calls[0].args, want) {
		t.Fatalf("got args %v, want %v", calls[0].args, want)
	}
}

func TestUpdaterDeduplicationAndErrorRetry(t *testing.T) {
	mr := newMockRunner()
	u := newUpdater(config{
		item:       "kikite",
		maxLen:     44,
		sketchybar: "sketchybar",
	}, nil, mr.run, &bytes.Buffer{})

	ctx := context.Background()
	playing := &ipc.State{
		Playing: true,
		Volume:  0.8,
		Track: &ipc.Track{
			ID:     "tr-1",
			Artist: "Daft Punk",
			Title:  "Digital Love",
		},
	}

	// First call fails -> should NOT be cached as last applied.
	mr.errNext = errors.New("sketchybar not running")
	if err := u.handleState(ctx, playing); err == nil {
		t.Fatalf("expected runner error")
	}

	// Retry with same state -> succeeds.
	if err := u.handleState(ctx, playing); err != nil {
		t.Fatalf("unexpected error on retry: %v", err)
	}

	// Identical display state (only volume changed) -> deduplicated.
	playing2 := *playing
	playing2.Volume = 0.5
	if err := u.handleState(ctx, &playing2); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Paused + starred -> new call.
	pausedStarred := *playing
	pausedStarred.Playing = false
	pausedStarred.Starred = true
	if err := u.handleState(ctx, &pausedStarred); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Stopped -> drawing=off.
	if err := u.handleState(ctx, &ipc.State{}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	calls := mr.snapshot()
	if len(calls) != 3 {
		t.Fatalf("expected 3 calls, got %d: %#v", len(calls), calls)
	}

	want0 := []string{"--set", "kikite", "drawing=on", "icon=" + iconPlaying, "label=Daft Punk — Digital Love"}
	want1 := []string{"--set", "kikite", "drawing=on", "icon=" + iconPaused, "label=Daft Punk — Digital Love ★"}
	want2 := []string{"--set", "kikite", "drawing=off"}

	if !slices.Equal(calls[0].args, want0) {
		t.Fatalf("call[0] = %v, want %v", calls[0].args, want0)
	}
	if !slices.Equal(calls[1].args, want1) {
		t.Fatalf("call[1] = %v, want %v", calls[1].args, want1)
	}
	if !slices.Equal(calls[2].args, want2) {
		t.Fatalf("call[2] = %v, want %v", calls[2].args, want2)
	}
}

func TestUpdaterCoverDownloadCachingAndCleanup(t *testing.T) {
	coverA := []byte("\xff\xd8\xff\xe0COVER-A-DATA")
	coverB := []byte("\x89PNG\r\n\x1a\nCOVER-B-DATA")

	var mu sync.Mutex
	coverFetches := map[string]int{}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cover" {
			http.NotFound(w, r)
			return
		}
		tid := r.URL.Query().Get("trackId")
		mu.Lock()
		coverFetches[tid]++
		mu.Unlock()

		switch tid {
		case "t1":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(coverA)
		case "t2":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(coverB)
		default:
			http.Error(w, `{"error":"no cover"}`, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	coverDir := t.TempDir()
	coverJPG := filepath.Join(coverDir, "cover.jpg")
	coverPNG := filepath.Join(coverDir, "cover.png")
	mr := newMockRunner()
	client := ipc.NewClient(ipc.WithURL(srv.URL))
	u := newUpdater(config{
		item:       "kikite",
		maxLen:     44,
		cover:      true,
		coverDir:   coverDir,
		sketchybar: "sketchybar",
	}, client, mr.run, &bytes.Buffer{})

	ctx := context.Background()

	// 1. Track t1 playing (image/jpeg): downloads coverA to cover.jpg, passes background.image.
	st1 := &ipc.State{
		Playing: true,
		Track:   &ipc.Track{ID: "t1", Artist: "Artist", Title: "Song"},
	}
	if err := u.handleState(ctx, st1); err != nil {
		t.Fatalf("handleState(t1): %v", err)
	}
	gotBytes, err := os.ReadFile(coverJPG)
	if err != nil {
		t.Fatalf("read cover.jpg: %v", err)
	}
	if !bytes.Equal(gotBytes, coverA) {
		t.Fatalf("cover.jpg = %q, want %q", gotBytes, coverA)
	}

	// Ensure no leftover temp files remain in coverDir.
	entries, err := os.ReadDir(coverDir)
	if err != nil {
		t.Fatalf("readdir coverDir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "cover.jpg" {
		t.Fatalf("unexpected files in coverDir: %v", entries)
	}

	// 2. Track t1 paused: reuses cached cover without another /cover request.
	st1Paused := &ipc.State{
		Playing: false,
		Track:   &ipc.Track{ID: "t1", Artist: "Artist", Title: "Song"},
	}
	if err := u.handleState(ctx, st1Paused); err != nil {
		t.Fatalf("handleState(t1 paused): %v", err)
	}

	// 3. Track t2 (image/png) with IDENTICAL artist/title/playing state: downloads coverB
	// to cover.png, removes old cover.jpg, and still invokes sketchybar so it reloads.
	st2 := &ipc.State{
		Playing: false,
		Track:   &ipc.Track{ID: "t2", Artist: "Artist", Title: "Song"},
	}
	if err := u.handleState(ctx, st2); err != nil {
		t.Fatalf("handleState(t2): %v", err)
	}
	gotBytes, err = os.ReadFile(coverPNG)
	if err != nil {
		t.Fatalf("read cover.png after t2: %v", err)
	}
	if !bytes.Equal(gotBytes, coverB) {
		t.Fatalf("cover.png = %q, want %q", gotBytes, coverB)
	}
	if _, err := os.Stat(coverJPG); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected old cover.jpg removed when switching to cover.png, stat err=%v", err)
	}

	// 4. Track t3 (404 no cover): removes stale cover.png and sets background.image.drawing=off.
	st3 := &ipc.State{
		Playing: true,
		Track:   &ipc.Track{ID: "t3", Artist: "No Cover", Title: "Track"},
	}
	if err := u.handleState(ctx, st3); err != nil {
		t.Fatalf("handleState(t3): %v", err)
	}
	if _, err := os.Stat(coverPNG); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected cover.png removed on 404, stat err=%v", err)
	}
	// Second event for t3 should NOT re-fetch /cover.
	if err := u.handleState(ctx, st3); err != nil {
		t.Fatalf("handleState(t3 repeat): %v", err)
	}

	// 5. Switch back to t1 (downloads cover.jpg again), then stop (nil track): removes cover.jpg and omits background.image.
	if err := u.handleState(ctx, st1); err != nil {
		t.Fatalf("handleState(t1 again): %v", err)
	}
	if _, err := os.Stat(coverJPG); err != nil {
		t.Fatalf("expected cover.jpg recreated: %v", err)
	}
	if err := u.handleState(ctx, nil); err != nil {
		t.Fatalf("handleState(nil): %v", err)
	}
	if _, err := os.Stat(coverJPG); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected cover.jpg removed when no track loaded, stat err=%v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if coverFetches["t1"] != 2 {
		t.Fatalf("expected 2 fetches for t1 (initial + after track change), got %d", coverFetches["t1"])
	}
	if coverFetches["t2"] != 1 {
		t.Fatalf("expected 1 fetch for t2, got %d", coverFetches["t2"])
	}
	if coverFetches["t3"] != 1 {
		t.Fatalf("expected 1 fetch for t3 (404 cached), got %d", coverFetches["t3"])
	}

	calls := mr.snapshot()
	if len(calls) != 6 {
		t.Fatalf("expected 6 sketchybar invocations, got %d: %#v", len(calls), calls)
	}

	// Verify call[0] (t1 playing with cover.jpg)
	want0 := []string{
		"--set", "kikite", "drawing=on",
		"icon=" + iconPlaying, "label=Artist — Song",
		"background.image=" + coverJPG, "background.image.drawing=on",
	}
	if !slices.Equal(calls[0].args, want0) {
		t.Fatalf("call[0] = %v, want %v", calls[0].args, want0)
	}

	// Verify call[2] (t2 with identical label still triggered reload with cover.png)
	want2 := []string{
		"--set", "kikite", "drawing=on",
		"icon=" + iconPaused, "label=Artist — Song",
		"background.image=" + coverPNG, "background.image.drawing=on",
	}
	if !slices.Equal(calls[2].args, want2) {
		t.Fatalf("call[2] = %v, want %v", calls[2].args, want2)
	}

	// Verify call[3] (t3 missing cover omits background.image and turns drawing off)
	want3 := []string{
		"--set", "kikite", "drawing=on",
		"icon=" + iconPlaying, "label=No Cover — Track",
		"background.image.drawing=off",
	}
	if !slices.Equal(calls[3].args, want3) {
		t.Fatalf("call[3] = %v, want %v", calls[3].args, want3)
	}

	// Verify call[5] (stopped / nil omits background.image)
	want5 := []string{"--set", "kikite", "drawing=off"}
	if !slices.Equal(calls[5].args, want5) {
		t.Fatalf("call[5] = %v, want %v", calls[5].args, want5)
	}
}

func TestRunSSEEndToEnd(t *testing.T) {
	coverBytes := []byte("FAKEJPEG")
	var coverHits atomic.Int32

	eventsCh := make(chan ipc.State, 4)
	eventsCh <- ipc.State{
		Playing: true,
		Track:   &ipc.Track{ID: "sse-1", Artist: "Daft Punk", Title: "Digital Love"},
	}
	eventsCh <- ipc.State{
		Playing: false,
		Starred: true,
		Track:   &ipc.Track{ID: "sse-1", Artist: "Daft Punk", Title: "Digital Love"},
	}
	eventsCh <- ipc.State{
		Playing: false,
		Track:   nil,
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cover":
			coverHits.Add(1)
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(coverBytes)
		case "/events":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			for {
				select {
				case <-r.Context().Done():
					return
				case st := <-eventsCh:
					raw, _ := json.Marshal(st)
					fmt.Fprintf(w, "event: state\ndata: %s\n\n", raw)
					if flusher != nil {
						flusher.Flush()
					}
				}
			}
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	coverDir := t.TempDir()
	coverPath := filepath.Join(coverDir, "cover.jpg")
	mr := newMockRunner()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var stdout, stderr bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- run(ctx, []string{
			"--url", srv.URL,
			"--item", "music",
			"--max-len", "30",
			"--cover",
			"--cover-dir", coverDir,
			"--sketchybar", "/usr/local/bin/sketchybar",
		}, &stdout, &stderr, mr.run)
	}()

	// Wait for all 3 SSE-driven sketchybar invocations.
	var received []invocation
	deadline := time.After(5 * time.Second)
	for len(received) < 3 {
		select {
		case inv := <-mr.notify:
			received = append(received, inv)
		case <-deadline:
			cancel()
			t.Fatalf("timed out waiting for 3 invocations, got %d (stderr=%q)", len(received), stderr.String())
		}
	}

	cancel()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("expected exit code 0, got %d (stderr=%q)", code, stderr.String())
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("run() did not exit after context cancellation")
	}

	if coverHits.Load() != 1 {
		t.Fatalf("expected /cover called once for sse-1, got %d", coverHits.Load())
	}

	// After the 3rd event (stopped), cover.img must be removed.
	if _, err := os.Stat(coverPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected cover.img removed after stop, stat err=%v", err)
	}

	want0 := []string{
		"--set", "music", "drawing=on",
		"icon=" + iconPlaying, "label=Daft Punk — Digital Love",
		"background.image=" + coverPath, "background.image.drawing=on",
	}
	want1 := []string{
		"--set", "music", "drawing=on",
		"icon=" + iconPaused, "label=Daft Punk — Digital Love ★",
		"background.image=" + coverPath, "background.image.drawing=on",
	}
	want2 := []string{"--set", "music", "drawing=off"}

	if !slices.Equal(received[0].args, want0) {
		t.Fatalf("event[0] = %v, want %v", received[0].args, want0)
	}
	if !slices.Equal(received[1].args, want1) {
		t.Fatalf("event[1] = %v, want %v", received[1].args, want1)
	}
	if !slices.Equal(received[2].args, want2) {
		t.Fatalf("event[2] = %v, want %v", received[2].args, want2)
	}
}

func TestVersionAndInvalidFlags(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), []string{"--version"}, &stdout, &stderr, nil)
	if code != 0 {
		t.Fatalf("expected exit 0 for --version, got %d", code)
	}
	if got := strings.TrimSpace(stdout.String()); got != "kikite-sketchybar "+version {
		t.Fatalf("unexpected --version output %q", got)
	}

	for _, badArgs := range [][]string{
		{"--max-len", "0"},
		{"--item", "   "},
		{"--sketchybar", ""},
		{"--url", "http://127.0.0.1:47823", "--socket", "/tmp/k.sock"},
		{"unexpected-arg"},
	} {
		stdout.Reset()
		stderr.Reset()
		code := run(context.Background(), badArgs, &stdout, &stderr, nil)
		if code == 0 {
			t.Fatalf("expected non-zero exit for %v", badArgs)
		}
	}
}
