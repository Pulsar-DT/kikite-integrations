package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

var version = "dev"

const defaultMaxLen = 48

func sanitizeSingleLine(s string) string {
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.TrimSpace(s)
}

func formatPolybarLine(state *ipc.State, maxLen int) string {
	if state == nil || state.Track == nil {
		return ""
	}

	artist := sanitizeSingleLine(state.Track.DisplayArtist())
	if artist == "" {
		artist = "Unknown Artist"
	}
	title := sanitizeSingleLine(state.Track.Title)
	if title == "" {
		title = "Unknown Track"
	}

	label := artist + " — " + title
	if maxLen > 0 {
		label = ipc.TruncateRunes(label, maxLen)
	}

	icon := "⏸"
	if state.Playing {
		icon = "▶"
	}

	star := ""
	if state.Starred || state.Track.Starred {
		star = " ★"
	}

	return icon + " " + label + star
}

func stream(ctx context.Context, client *ipc.Client, out io.Writer, maxLen int) error {
	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var lastLine string
	var emitted bool
	var writeErr error

	err := client.WatchLoop(streamCtx, func(st *ipc.State) {
		line := formatPolybarLine(st, maxLen)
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
	fs := flag.NewFlagSet("kikite-polybar", flag.ContinueOnError)
	fs.SetOutput(stderr)

	urlFlag := fs.String("url", "", "Kikite IPC HTTP base URL (overrides env and ipc.json)")
	socketFlag := fs.String("socket", "", "Kikite IPC Unix domain socket path (overrides env and ipc.json)")
	maxLen := fs.Int("max-len", defaultMaxLen, "Maximum label length in characters (0 disables truncation)")
	showVersion := fs.Bool("version", false, "Print version and exit")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVersion {
		fmt.Fprintf(stdout, "kikite-polybar %s\n", version)
		return 0
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "kikite-polybar: unexpected positional arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if *maxLen < 0 {
		fmt.Fprintln(stderr, "kikite-polybar: --max-len must be >= 0")
		return 2
	}
	if strings.TrimSpace(*urlFlag) != "" && strings.TrimSpace(*socketFlag) != "" {
		fmt.Fprintln(stderr, "kikite-polybar: cannot specify both --url and --socket")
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
	if err := stream(ctx, client, stdout, *maxLen); err != nil {
		fmt.Fprintf(stderr, "kikite-polybar: %v\n", err)
		return 1
	}
	return 0
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
