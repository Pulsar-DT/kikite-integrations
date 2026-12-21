package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

var version = "dev"

const (
	defaultOutDir    = "./kikite-obs"
	defaultCoverName = "cover.jpg"
	defaultFormat    = "{artist} — {title}"

	fileNowPlaying = "now-playing.txt"
	fileTitle      = "title.txt"
	fileArtist     = "artist.txt"
	fileAlbum      = "album.txt"
	fileStatus     = "status.txt"
)

type config struct {
	outDir          string
	clearWhenPaused bool
	coverName       string
	format          string
	ipcURL          string
	ipcSocket       string
	showVersion     bool
}

type coverFetcher interface {
	Cover(ctx context.Context, trackID string) ([]byte, string, error)
}

type syncer struct {
	outDir          string
	clearWhenPaused bool
	coverName       string
	format          string
	fetcher         coverFetcher
	stderr          io.Writer
	writeFile       func(path string, data []byte) error

	dirEnsured       bool
	lastText         map[string]string
	lastCoverTrackID string
	coverKnownAbsent bool
}

func newSyncer(cfg config, fetcher coverFetcher, stderr io.Writer) *syncer {
	if stderr == nil {
		stderr = io.Discard
	}
	return &syncer{
		outDir:          cfg.outDir,
		clearWhenPaused: cfg.clearWhenPaused,
		coverName:       cfg.coverName,
		format:          cfg.format,
		fetcher:         fetcher,
		stderr:          stderr,
		writeFile:       writeFileAtomic,
		lastText:        make(map[string]string, 5),
	}
}

func parseFlags(args []string, stderr io.Writer) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("kikite-obs", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "Usage: kikite-obs [flags]\n\n")
		fmt.Fprintf(stderr, "Stream Kikite Desktop now-playing metadata and album art to files for OBS Studio.\n\n")
		fmt.Fprintf(stderr, "Flags:\n")
		fs.PrintDefaults()
	}

	fs.StringVar(&cfg.outDir, "out-dir", defaultOutDir, "Output directory for text files and cover artwork")
	fs.BoolVar(&cfg.clearWhenPaused, "clear-when-paused", false, "Blank metadata text files and remove cover image whenever playback is paused")
	fs.StringVar(&cfg.coverName, "cover-name", defaultCoverName, "Filename for the cover artwork inside --out-dir")
	fs.StringVar(&cfg.format, "format", defaultFormat, "Template for now-playing.txt (supports {artist}, {title}, {album})")
	fs.StringVar(&cfg.ipcURL, "url", "", "Override Kikite IPC HTTP base URL")
	fs.StringVar(&cfg.ipcSocket, "socket", "", "Override Kikite IPC Unix domain socket path")
	fs.BoolVar(&cfg.showVersion, "version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if fs.NArg() > 0 {
		return config{}, fmt.Errorf("unexpected positional arguments: %s", strings.Join(fs.Args(), " "))
	}
	if cfg.showVersion {
		return cfg, nil
	}

	cfg.outDir = strings.TrimSpace(cfg.outDir)
	if cfg.outDir == "" {
		return config{}, errors.New("--out-dir cannot be empty")
	}

	cfg.coverName = strings.TrimSpace(cfg.coverName)
	if cfg.coverName == "" || cfg.coverName == "." || cfg.coverName == ".." || strings.ContainsAny(cfg.coverName, `/\:`) {
		return config{}, fmt.Errorf("invalid --cover-name %q: must be a filename without path separators", cfg.coverName)
	}

	cfg.ipcURL = strings.TrimSpace(cfg.ipcURL)
	cfg.ipcSocket = strings.TrimSpace(cfg.ipcSocket)
	if cfg.ipcURL != "" && cfg.ipcSocket != "" {
		return config{}, errors.New("--url and --socket cannot be used together")
	}

	return cfg, nil
}

func (s *syncer) ensureDir() error {
	if s.dirEnsured {
		return nil
	}
	if err := os.MkdirAll(s.outDir, 0o755); err != nil {
		return fmt.Errorf("create output directory %q: %w", s.outDir, err)
	}
	s.dirEnsured = true
	return nil
}

func (s *syncer) writeTextIfChanged(filename, content string) error {
	if prev, ok := s.lastText[filename]; ok && prev == content {
		return nil
	}
	if err := s.writeFile(filepath.Join(s.outDir, filename), []byte(content)); err != nil {
		return err
	}
	s.lastText[filename] = content
	return nil
}

func (s *syncer) removeCover() error {
	s.lastCoverTrackID = ""
	if s.coverKnownAbsent {
		return nil
	}
	coverPath := filepath.Join(s.outDir, s.coverName)
	attempts := 1
	if runtime.GOOS == "windows" {
		attempts = 4
	}
	var err error
	for i := 0; i < attempts; i++ {
		err = os.Remove(coverPath)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			s.coverKnownAbsent = true
			return nil
		}
		if i+1 < attempts {
			time.Sleep(25 * time.Millisecond)
		}
	}
	return fmt.Errorf("remove cover %s: %w", s.coverName, err)
}

func sanitizeMetadata(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

func (s *syncer) formatNowPlaying(title, artist, album string) string {
	if s.format == defaultFormat {
		switch {
		case artist != "" && title != "":
			return artist + " — " + title
		case title != "":
			return title
		default:
			return artist
		}
	}
	replacer := strings.NewReplacer(
		"{artist}", artist,
		"{title}", title,
		"{album}", album,
	)
	return replacer.Replace(s.format)
}

func trackCoverKey(t *ipc.Track) string {
	if id := strings.TrimSpace(t.ID); id != "" {
		return "id:" + id
	}
	return "meta:" + t.Artist + "\x00" + t.Title + "\x00" + t.Album
}

// Sync updates all output files for the given playback state snapshot.
// A nil state indicates Kikite is disconnected.
func (s *syncer) Sync(ctx context.Context, state *ipc.State) error {
	if err := s.ensureDir(); err != nil {
		return err
	}

	if state == nil || state.Track == nil {
		return s.writeCleared("stopped")
	}

	status := "paused"
	if state.Playing {
		status = "playing"
	}

	if !state.Playing && s.clearWhenPaused {
		return s.writeCleared(status)
	}

	title := sanitizeMetadata(state.Track.Title)
	artist := sanitizeMetadata(state.Track.DisplayArtist())
	album := sanitizeMetadata(state.Track.Album)
	nowPlaying := s.formatNowPlaying(title, artist, album)

	var firstErr error
	recordErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	recordErr(s.writeTextIfChanged(fileNowPlaying, nowPlaying))
	recordErr(s.writeTextIfChanged(fileTitle, title))
	recordErr(s.writeTextIfChanged(fileArtist, artist))
	recordErr(s.writeTextIfChanged(fileAlbum, album))
	recordErr(s.writeTextIfChanged(fileStatus, status))

	key := trackCoverKey(state.Track)
	if key != s.lastCoverTrackID && s.fetcher != nil {
		data, _, err := s.fetcher.Cover(ctx, state.Track.ID)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			var apiErr *ipc.APIError
			if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
				// Track has no cover art; remove any stale cover and remember so we
				// do not repeatedly request /cover on every state tick.
				recordErr(s.removeCover())
				s.lastCoverTrackID = key
			} else {
				fmt.Fprintf(s.stderr, "kikite-obs: fetch cover: %v\n", err)
				recordErr(s.removeCover())
			}
		} else if len(data) == 0 {
			recordErr(s.removeCover())
			s.lastCoverTrackID = key
		} else {
			if werr := s.writeFile(filepath.Join(s.outDir, s.coverName), data); werr != nil {
				recordErr(werr)
			} else {
				s.lastCoverTrackID = key
				s.coverKnownAbsent = false
			}
		}
	}

	return firstErr
}

func (s *syncer) writeCleared(status string) error {
	var firstErr error
	recordErr := func(err error) {
		if err != nil && firstErr == nil {
			firstErr = err
		}
	}

	recordErr(s.writeTextIfChanged(fileNowPlaying, ""))
	recordErr(s.writeTextIfChanged(fileTitle, ""))
	recordErr(s.writeTextIfChanged(fileArtist, ""))
	recordErr(s.writeTextIfChanged(fileAlbum, ""))
	recordErr(s.writeTextIfChanged(fileStatus, status))
	recordErr(s.removeCover())
	return firstErr
}

// writeFileAtomic writes data to a temporary .tmp file in the same directory
// and atomically renames it into place. On Windows (Go 1.23+), os.Rename uses
// MoveFileEx with MOVEFILE_REPLACE_EXISTING and a brief retry handles transient
// sharing locks while OBS Studio reloads the file.
func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	base := filepath.Base(path)

	tmp, err := os.CreateTemp(dir, "."+base+".*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", base, err)
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file for %s: %w", base, err)
	}
	if runtime.GOOS != "windows" {
		if err := tmp.Chmod(0o644); err != nil {
			_ = tmp.Close()
			return fmt.Errorf("chmod temp file for %s: %w", base, err)
		}
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file for %s: %w", base, err)
	}

	var renameErr error
	attempts := 1
	if runtime.GOOS == "windows" {
		attempts = 4
	}
	for i := 0; i < attempts; i++ {
		renameErr = os.Rename(tmpPath, path)
		if renameErr == nil {
			cleanup = false
			return nil
		}
		if i+1 < attempts {
			time.Sleep(25 * time.Millisecond)
		}
	}
	return fmt.Errorf("rename temp file to %s: %w", base, renameErr)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	cfg, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		// flag.FlagSet already prints parse errors and usage; only print our own validation errors.
		if !strings.HasPrefix(err.Error(), "flag ") && !strings.HasPrefix(err.Error(), "invalid value ") {
			fmt.Fprintf(stderr, "kikite-obs: %v\n", err)
		}
		return 2
	}
	if cfg.showVersion {
		fmt.Fprintf(stdout, "kikite-obs %s\n", version)
		return 0
	}

	if err := os.MkdirAll(cfg.outDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "kikite-obs: create output directory %q: %v\n", cfg.outDir, err)
		return 1
	}

	var opts []ipc.Option
	if cfg.ipcURL != "" {
		opts = append(opts, ipc.WithURL(cfg.ipcURL))
	}
	if cfg.ipcSocket != "" {
		opts = append(opts, ipc.WithSocket(cfg.ipcSocket))
	}
	client := ipc.NewClient(opts...)
	s := newSyncer(cfg, client, stderr)
	s.dirEnsured = true

	_ = client.WatchLoop(ctx, func(st *ipc.State) {
		if err := s.Sync(ctx, st); err != nil && ctx.Err() == nil {
			fmt.Fprintf(stderr, "kikite-obs: %v\n", err)
		}
	})
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
