package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

var version = "dev"

const (
	iconPlaying = "􀊄"
	iconPaused  = "􀊆"
	starSuffix  = " ★"

	defaultItem       = "kikite"
	defaultMaxLen     = 44
	defaultSketchyBar = "sketchybar"

	coverFetchTimeout = 5 * time.Second
	runCmdTimeout     = 5 * time.Second
)

// commandRunner executes a sketchybar CLI command.
type commandRunner func(ctx context.Context, bin string, args []string) error

// config holds parsed CLI options for kikite-sketchybar.
type config struct {
	item       string
	maxLen     int
	cover      bool
	coverDir   string
	sketchybar string
	url        string
	socket     string
	version    bool
}

func defaultCoverDir() string {
	return filepath.Join(os.TempDir(), "kikite-sketchybar")
}

func parseFlags(args []string, stderr io.Writer) (config, error) {
	cfg := config{
		item:       defaultItem,
		maxLen:     defaultMaxLen,
		coverDir:   defaultCoverDir(),
		sketchybar: defaultSketchyBar,
	}

	fs := flag.NewFlagSet("kikite-sketchybar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&cfg.item, "item", cfg.item, "SketchyBar item name")
	fs.IntVar(&cfg.maxLen, "max-len", cfg.maxLen, "Max label length in Unicode runes")
	fs.BoolVar(&cfg.cover, "cover", false, "Sync /cover artwork to background.image")
	fs.StringVar(&cfg.coverDir, "cover-dir", cfg.coverDir, "Directory for cached cover artwork (cover.jpg, cover.png, ...)")
	fs.StringVar(&cfg.sketchybar, "sketchybar", cfg.sketchybar, "Path to sketchybar binary")
	fs.StringVar(&cfg.url, "url", "", "Override Kikite IPC HTTP base URL")
	fs.StringVar(&cfg.socket, "socket", "", "Override Kikite IPC Unix domain socket path")
	fs.BoolVar(&cfg.version, "version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if fs.NArg() > 0 {
		return config{}, fmt.Errorf("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}
	if cfg.version {
		return cfg, nil
	}

	cfg.item = strings.TrimSpace(cfg.item)
	if cfg.item == "" {
		return config{}, errors.New("--item must not be empty")
	}
	if cfg.maxLen <= 0 {
		return config{}, errors.New("--max-len must be greater than 0")
	}
	cfg.sketchybar = strings.TrimSpace(cfg.sketchybar)
	if cfg.sketchybar == "" {
		return config{}, errors.New("--sketchybar must not be empty")
	}
	cfg.coverDir = strings.TrimSpace(cfg.coverDir)
	if cfg.cover && cfg.coverDir == "" {
		return config{}, errors.New("--cover-dir must not be empty when --cover is enabled")
	}
	cfg.url = strings.TrimSpace(cfg.url)
	cfg.socket = strings.TrimSpace(cfg.socket)
	if cfg.url != "" && cfg.socket != "" {
		return config{}, errors.New("--url and --socket cannot be used together")
	}

	return cfg, nil
}

func sanitizeSingleLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

func coverExtFor(contentType string, data []byte) string {
	if ct := strings.TrimSpace(contentType); ct != "" {
		if mediaType, _, err := mime.ParseMediaType(ct); err == nil {
			switch strings.ToLower(mediaType) {
			case "image/png":
				return ".png"
			case "image/jpeg", "image/jpg":
				return ".jpg"
			case "image/webp":
				return ".webp"
			case "image/gif":
				return ".gif"
			}
		}
	}
	switch {
	case len(data) >= 8 && bytes.Equal(data[:4], []byte{0x89, 'P', 'N', 'G'}):
		return ".png"
	case len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF:
		return ".jpg"
	case len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")):
		return ".webp"
	case len(data) >= 6 && (bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a"))):
		return ".gif"
	default:
		return ".jpg"
	}
}

// formatLabel formats the SketchyBar visibility, SF Symbols play/pause icon,
// and rune-truncated "Artist — Title" label (with " ★" when starred).
func formatLabel(state *ipc.State, maxLen int) (drawing bool, icon, label string) {
	if state == nil || state.Track == nil {
		return false, "", ""
	}

	artist := sanitizeSingleLine(state.Track.DisplayArtist())
	if artist == "" {
		artist = "Unknown Artist"
	}

	title := sanitizeSingleLine(state.Track.Title)
	if title == "" {
		title = "Unknown Track"
	}

	base := artist + " — " + title
	starred := state.Starred || state.Track.Starred

	if maxLen > 0 {
		if starred {
			starRunes := len([]rune(starSuffix))
			if maxLen > starRunes {
				label = ipc.TruncateRunes(base, maxLen-starRunes) + starSuffix
			} else {
				label = ipc.TruncateRunes(base+starSuffix, maxLen)
			}
		} else {
			label = ipc.TruncateRunes(base, maxLen)
		}
	} else {
		label = base
		if starred {
			label += starSuffix
		}
	}

	if state.Playing {
		icon = iconPlaying
	} else {
		icon = iconPaused
	}
	return true, icon, label
}

func defaultRunner(ctx context.Context, bin string, args []string) error {
	runCtx, cancel := context.WithTimeout(ctx, runCmdTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, bin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%s %s: %w (%s)", bin, strings.Join(args, " "), err, msg)
		}
		return fmt.Errorf("%s %s: %w", bin, strings.Join(args, " "), err)
	}
	return nil
}

func writeFileAtomic(dir, dstPath string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create cover dir: %w", err)
	}

	tmp, err := os.CreateTemp(dir, ".cover-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp cover file: %w", err)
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
		return fmt.Errorf("write temp cover file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp cover file: %w", err)
	}
	if err := os.Rename(tmpPath, dstPath); err != nil {
		return fmt.Errorf("rename temp cover file: %w", err)
	}
	cleanup = false
	return nil
}

func removeIfExists(path string) error {
	err := os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func isNotFoundError(err error) bool {
	var apiErr *ipc.APIError
	return errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound
}

// updater tracks cover caching and deduplicates SketchyBar invocations across
// incoming IPC state snapshots.
type updater struct {
	item       string
	maxLen     int
	cover      bool
	coverDir   string
	sketchybar string

	client *ipc.Client
	runner func(ctx context.Context, bin string, args []string) error
	stderr io.Writer

	lastTrackID   string
	activeCovPath string
	coverReady    bool
	coverGen      uint64

	hasLast    bool
	lastArgs   []string
	lastCovGen uint64
}

func newUpdater(cfg config, client *ipc.Client, runner func(ctx context.Context, bin string, args []string) error, stderr io.Writer) *updater {
	if runner == nil {
		runner = defaultRunner
	}
	if stderr == nil {
		stderr = io.Discard
	}
	return &updater{
		item:       cfg.item,
		maxLen:     cfg.maxLen,
		cover:      cfg.cover,
		coverDir:   cfg.coverDir,
		sketchybar: cfg.sketchybar,
		client:     client,
		runner:     runner,
		stderr:     stderr,
	}
}

func (u *updater) removeActiveCover(label string) {
	if u.activeCovPath == "" {
		return
	}
	if err := removeIfExists(u.activeCovPath); err != nil {
		fmt.Fprintf(u.stderr, "kikite-sketchybar: %s: %v\n", label, err)
	}
	u.activeCovPath = ""
}

func (u *updater) syncCover(ctx context.Context, state *ipc.State) {
	if !u.cover {
		return
	}

	if state == nil || state.Track == nil {
		u.lastTrackID = ""
		u.coverReady = false
		u.removeActiveCover("remove cover")
		return
	}

	trackID := strings.TrimSpace(state.Track.ID)
	if trackID == "" {
		u.lastTrackID = ""
		u.coverReady = false
		u.removeActiveCover("remove cover")
		return
	}

	if trackID == u.lastTrackID {
		return
	}

	if u.client == nil {
		u.coverReady = false
		return
	}

	fetchCtx, cancel := context.WithTimeout(ctx, coverFetchTimeout)
	defer cancel()

	data, contentType, err := u.client.Cover(fetchCtx, trackID)
	if err != nil {
		if ctx.Err() != nil {
			return
		}
		u.coverReady = false
		u.removeActiveCover("remove stale cover")
		if isNotFoundError(err) {
			u.lastTrackID = trackID
			return
		}
		u.lastTrackID = ""
		fmt.Fprintf(u.stderr, "kikite-sketchybar: fetch cover for %s: %v\n", trackID, err)
		return
	}

	if len(data) == 0 {
		u.coverReady = false
		u.lastTrackID = trackID
		u.removeActiveCover("remove stale cover")
		return
	}

	coverPath := filepath.Join(u.coverDir, "cover"+coverExtFor(contentType, data))
	if err := writeFileAtomic(u.coverDir, coverPath, data); err != nil {
		u.coverReady = false
		u.lastTrackID = ""
		u.removeActiveCover("remove stale cover")
		_ = removeIfExists(coverPath)
		fmt.Fprintf(u.stderr, "kikite-sketchybar: write cover: %v\n", err)
		return
	}

	// Remove previous cover file if the image format/extension changed (e.g. .jpg -> .png).
	if u.activeCovPath != "" && u.activeCovPath != coverPath {
		_ = removeIfExists(u.activeCovPath)
	}
	u.activeCovPath = coverPath
	u.lastTrackID = trackID
	u.coverReady = true
	u.coverGen++
}

func (u *updater) buildArgs(state *ipc.State) []string {
	drawing, icon, label := formatLabel(state, u.maxLen)
	if !drawing {
		return []string{"--set", u.item, "drawing=off"}
	}

	args := []string{
		"--set", u.item,
		"drawing=on",
		"icon=" + icon,
		"label=" + label,
	}
	if u.cover {
		if u.coverReady && u.activeCovPath != "" {
			args = append(args,
				"background.image="+u.activeCovPath,
				"background.image.drawing=on",
			)
		} else {
			args = append(args, "background.image.drawing=off")
		}
	}
	return args
}

func (u *updater) handleState(ctx context.Context, state *ipc.State) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	u.syncCover(ctx, state)
	if ctx.Err() != nil {
		return ctx.Err()
	}

	args := u.buildArgs(state)
	if u.hasLast && u.lastCovGen == u.coverGen && slices.Equal(u.lastArgs, args) {
		return nil
	}

	if err := u.runner(ctx, u.sketchybar, args); err != nil {
		return err
	}

	u.hasLast = true
	u.lastArgs = slices.Clone(args)
	u.lastCovGen = u.coverGen
	return nil
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer, runner func(ctx context.Context, bin string, args []string) error) int {
	cfg, err := parseFlags(args, stderr)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		// flag.FlagSet already writes parse errors; only print our own validation errors.
		if !strings.HasPrefix(err.Error(), "flag ") && !strings.HasPrefix(err.Error(), "invalid ") {
			fmt.Fprintf(stderr, "kikite-sketchybar: %v\n", err)
		}
		return 2
	}

	if cfg.version {
		fmt.Fprintf(stdout, "kikite-sketchybar %s\n", version)
		return 0
	}

	var opts []ipc.Option
	if cfg.socket != "" {
		opts = append(opts, ipc.WithSocket(cfg.socket))
	}
	if cfg.url != "" {
		opts = append(opts, ipc.WithURL(cfg.url))
	}
	client := ipc.NewClient(opts...)
	u := newUpdater(cfg, client, runner, stderr)

	if err := client.WatchLoop(ctx, func(st *ipc.State) {
		if err := u.handleState(ctx, st); err != nil && ctx.Err() == nil {
			fmt.Fprintf(stderr, "kikite-sketchybar: %v\n", err)
		}
	}); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintf(stderr, "kikite-sketchybar: %v\n", err)
		return 1
	}

	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr, defaultRunner))
}
