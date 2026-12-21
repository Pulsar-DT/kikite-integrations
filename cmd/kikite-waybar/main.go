package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

var version = "dev"

const (
	defaultMaxLen = 48

	nerdPlayIcon  = "󰐊"
	nerdPauseIcon = "󰏤"
	nerdStarIcon  = "󰓎"

	asciiPlayIcon  = "▶"
	asciiPauseIcon = "⏸"
	asciiStarIcon  = "★"
)

var pangoEscaper = strings.NewReplacer(
	"&", "&amp;",
	"<", "&lt;",
	">", "&gt;",
)

type waybarPayload struct {
	Text    string   `json:"text"`
	Tooltip string   `json:"tooltip"`
	Class   []string `json:"class"`
	Alt     string   `json:"alt"`
}

func escapePango(s string) string {
	return pangoEscaper.Replace(s)
}

func sanitizeSingleLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

func volumePercent(v float64) int {
	pct := int(math.Round(v * 100))
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

func formatWaybarPayload(state *ipc.State, maxLen int, ascii bool) waybarPayload {
	if state == nil || state.Track == nil {
		return waybarPayload{
			Text:    "",
			Tooltip: "Kikite is not playing",
			Class:   []string{"stopped"},
			Alt:     "stopped",
		}
	}

	artist := sanitizeSingleLine(state.Track.DisplayArtist())
	if artist == "" {
		artist = "Unknown Artist"
	}
	title := sanitizeSingleLine(state.Track.Title)
	if title == "" {
		title = "Unknown Track"
	}
	album := sanitizeSingleLine(state.Track.Album)

	label := artist + " — " + title
	if maxLen > 0 {
		label = ipc.TruncateRunes(label, maxLen)
	}

	playing := state.Playing
	starred := state.Starred || state.Track.Starred

	playIcon, pauseIcon, starIcon := nerdPlayIcon, nerdPauseIcon, nerdStarIcon
	if ascii {
		playIcon, pauseIcon, starIcon = asciiPlayIcon, asciiPauseIcon, asciiStarIcon
	}

	icon := pauseIcon
	alt := "paused"
	if playing {
		icon = playIcon
		alt = "playing"
	}

	star := ""
	classes := []string{alt}
	if starred {
		star = " " + starIcon
		classes = append(classes, "starred")
	}

	tooltipLines := []string{
		escapePango(title),
		"Artist: " + escapePango(artist),
	}
	if album != "" {
		tooltipLines = append(tooltipLines, "Album: "+escapePango(album))
	}
	tooltipLines = append(tooltipLines, fmt.Sprintf("Volume: %d%%", volumePercent(state.Volume)))
	if state.Session != nil && state.Session.Listeners > 1 {
		tooltipLines = append(tooltipLines, fmt.Sprintf("Listen-Along: %d devices", state.Session.Listeners))
	}

	return waybarPayload{
		Text:    icon + " " + escapePango(label) + star,
		Tooltip: strings.Join(tooltipLines, "\n"),
		Class:   classes,
		Alt:     alt,
	}
}

func marshalPayload(p waybarPayload) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return "", err
	}
	return strings.TrimSuffix(buf.String(), "\n"), nil
}

func stream(ctx context.Context, client *ipc.Client, out io.Writer, maxLen int, ascii bool) error {
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var lastLine string
	var emitted bool
	var writeErr error

	err := client.WatchLoop(streamCtx, func(st *ipc.State) {
		line, merr := marshalPayload(formatWaybarPayload(st, maxLen, ascii))
		if merr != nil {
			return
		}
		if emitted && line == lastLine {
			return
		}
		if _, werr := fmt.Fprintln(out, line); werr != nil {
			writeErr = werr
			cancel()
			return
		}
		lastLine = line
		emitted = true
	})
	if writeErr != nil && !errors.Is(writeErr, syscall.EPIPE) {
		return writeErr
	}
	return err
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("kikite-waybar", flag.ContinueOnError)
	fs.SetOutput(stderr)

	urlFlag := fs.String("url", "", "Kikite IPC HTTP base URL (overrides env and ipc.json)")
	socketFlag := fs.String("socket", "", "Kikite IPC Unix domain socket path (overrides env and ipc.json)")
	maxLen := fs.Int("max-len", defaultMaxLen, "Maximum label length in characters (0 disables truncation)")
	ascii := fs.Bool("ascii", false, "Use Unicode/ASCII icons (▶/⏸/★) instead of Nerd Font glyphs")
	showVersion := fs.Bool("version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "kikite-waybar %s\n", version)
		return 0
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "kikite-waybar: unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if *maxLen < 0 {
		fmt.Fprintln(stderr, "kikite-waybar: --max-len must be >= 0")
		return 2
	}
	if strings.TrimSpace(*urlFlag) != "" && strings.TrimSpace(*socketFlag) != "" {
		fmt.Fprintln(stderr, "kikite-waybar: cannot specify both --url and --socket")
		return 2
	}

	var opts []ipc.Option
	if u := strings.TrimSpace(*urlFlag); u != "" {
		opts = append(opts, ipc.WithURL(u))
	}
	if s := strings.TrimSpace(*socketFlag); s != "" {
		opts = append(opts, ipc.WithSocket(s))
	}

	client := ipc.NewClient(opts...)
	if err := stream(ctx, client, stdout, *maxLen, *ascii); err != nil {
		fmt.Fprintf(stderr, "kikite-waybar: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
