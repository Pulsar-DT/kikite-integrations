package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/Pulsar-DT/kikite-integrations/pkg/ipc"
)

var version = "dev"

const (
	exitOK    = 0
	exitError = 1
	exitUsage = 2
)

type cliApp struct {
	stdout io.Writer
	stderr io.Writer
	now    func() time.Time
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := &cliApp{
		stdout: os.Stdout,
		stderr: os.Stderr,
		now:    time.Now,
	}
	os.Exit(app.run(ctx, os.Args[1:]))
}

type globalFlags struct {
	rawURL      string
	socketPath  string
	jsonOutput  bool
	showVersion bool
}

// extractGlobalFlags pulls global flags (--url, --socket, --json, --version)
// from anywhere in args (before or after the subcommand), stopping at "--" and
// leaving subcommand flags, negative numbers (e.g. -5000, -5%), and positional
// arguments intact in order.
func extractGlobalFlags(args []string) (globalFlags, []string, error) {
	var gf globalFlags
	rest := make([]string, 0, len(args))

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		// Preserve subcommand flags that consume the next argument verbatim.
		if arg == "-o" || arg == "--output" || arg == "--track-id" {
			rest = append(rest, arg)
			if i+1 < len(args) {
				i++
				rest = append(rest, args[i])
			}
			continue
		}

		name, val, hasEq := splitFlagToken(arg)
		switch name {
		case "url":
			if !hasEq {
				if i+1 >= len(args) {
					return gf, nil, fmt.Errorf("flag needs an argument: %s", arg)
				}
				i++
				val = args[i]
			}
			gf.rawURL = val
		case "socket":
			if !hasEq {
				if i+1 >= len(args) {
					return gf, nil, fmt.Errorf("flag needs an argument: %s", arg)
				}
				i++
				val = args[i]
			}
			gf.socketPath = val
		case "json":
			if !hasEq {
				gf.jsonOutput = true
			} else {
				b, err := strconv.ParseBool(val)
				if err != nil {
					return gf, nil, fmt.Errorf("invalid boolean value %q for %s", val, arg)
				}
				gf.jsonOutput = b
			}
		case "version":
			if !hasEq {
				gf.showVersion = true
			} else {
				b, err := strconv.ParseBool(val)
				if err != nil {
					return gf, nil, fmt.Errorf("invalid boolean value %q for %s", val, arg)
				}
				gf.showVersion = b
			}
		default:
			rest = append(rest, arg)
		}
	}

	return gf, rest, nil
}

func splitFlagToken(arg string) (name, value string, hasEq bool) {
	if len(arg) < 2 || arg[0] != '-' {
		return "", "", false
	}
	trimmed := arg[1:]
	if strings.HasPrefix(trimmed, "-") {
		trimmed = trimmed[1:]
	}
	if trimmed == "" {
		return "", "", false
	}
	if idx := strings.IndexByte(trimmed, '='); idx >= 0 {
		return trimmed[:idx], trimmed[idx+1:], true
	}
	return trimmed, "", false
}

func stripLeadingDoubleDash(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}
	return args
}

func (a *cliApp) run(ctx context.Context, args []string) int {
	gf, rest, err := extractGlobalFlags(args)
	if err != nil {
		fmt.Fprintf(a.stderr, "kikite-ctl: %v\n\n", err)
		a.printUsage(a.stderr)
		return exitUsage
	}

	if gf.showVersion {
		fmt.Fprintf(a.stdout, "kikite-ctl %s\n", version)
		return exitOK
	}

	if len(rest) == 0 {
		a.printUsage(a.stderr)
		return exitUsage
	}

	if rest[0] == "-h" || rest[0] == "--help" || rest[0] == "-help" || rest[0] == "help" {
		a.printUsage(a.stdout)
		return exitOK
	}

	if strings.HasPrefix(rest[0], "-") {
		fmt.Fprintf(a.stderr, "kikite-ctl: unknown flag %q\n\n", rest[0])
		a.printUsage(a.stderr)
		return exitUsage
	}

	if strings.TrimSpace(gf.rawURL) != "" && strings.TrimSpace(gf.socketPath) != "" {
		fmt.Fprintln(a.stderr, "kikite-ctl: cannot specify both --url and --socket")
		return exitUsage
	}

	cmd := rest[0]
	cmdArgs := rest[1:]
	jsonOutput := gf.jsonOutput

	var opts []ipc.Option
	if strings.TrimSpace(gf.rawURL) != "" {
		opts = append(opts, ipc.WithURL(gf.rawURL))
	}
	if strings.TrimSpace(gf.socketPath) != "" {
		opts = append(opts, ipc.WithSocket(gf.socketPath))
	}
	client := ipc.NewClient(opts...)

	switch cmd {
	case "health":
		return a.cmdHealth(ctx, client, cmdArgs, jsonOutput)
	case "status":
		return a.cmdStatus(ctx, client, cmdArgs, jsonOutput)
	case "watch":
		return a.cmdWatch(ctx, client, cmdArgs, jsonOutput)
	case "cover":
		return a.cmdCover(ctx, client, cmdArgs)
	case "lyrics":
		return a.cmdLyrics(ctx, client, cmdArgs, jsonOutput)
	case "endpoint":
		return a.cmdEndpoint(client, cmdArgs, jsonOutput)
	case "play":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.Play)
	case "pause":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.Pause)
	case "play-pause":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.TogglePlayPause)
	case "stop":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.Stop)
	case "next":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.Next)
	case "prev", "previous":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.Previous)
	case "seek":
		return a.cmdSeek(ctx, client, cmdArgs, jsonOutput)
	case "seek-by":
		return a.cmdSeekBy(ctx, client, cmdArgs, jsonOutput)
	case "volume":
		return a.cmdVolume(ctx, client, cmdArgs, jsonOutput)
	case "shuffle":
		return a.cmdShuffle(ctx, client, cmdArgs, jsonOutput)
	case "repeat":
		return a.cmdRepeat(ctx, client, cmdArgs, jsonOutput)
	case "speed":
		return a.cmdSpeed(ctx, client, cmdArgs, jsonOutput)
	case "star":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.ToggleStar)
	case "raise":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.RaiseWindow)
	case "toggle-window":
		return a.cmdSimpleControl(ctx, cmd, cmdArgs, jsonOutput, client.ToggleWindow)
	default:
		fmt.Fprintf(a.stderr, "kikite-ctl: unknown command %q\n\n", cmd)
		a.printUsage(a.stderr)
		return exitUsage
	}
}

func (a *cliApp) cmdHealth(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if handled, code := a.checkNoArgs("health", args); handled {
		return code
	}
	h, err := client.Health(ctx)
	if err != nil {
		return a.failRuntime(err)
	}
	if jsonOutput {
		if err := writeJSON(a.stdout, h); err != nil {
			return a.failRuntime(err)
		}
	} else {
		status := "ok"
		if !h.OK {
			status = "unhealthy"
		}
		if h.AppVersion != "" {
			fmt.Fprintf(a.stdout, "%s (protocol v%d, app %s)\n", status, h.ProtocolVersion, h.AppVersion)
		} else {
			fmt.Fprintf(a.stdout, "%s (protocol v%d)\n", status, h.ProtocolVersion)
		}
	}
	if !h.OK {
		return exitError
	}
	return exitOK
}

func (a *cliApp) cmdStatus(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if handled, code := a.checkNoArgs("status", args); handled {
		return code
	}
	st, err := client.State(ctx)
	if err != nil {
		return a.failRuntime(err)
	}
	if jsonOutput {
		if err := writeJSON(a.stdout, st); err != nil {
			return a.failRuntime(err)
		}
		return exitOK
	}
	fmt.Fprintln(a.stdout, formatHumanStatus(st, a.currentTime()))
	return exitOK
}

func (a *cliApp) cmdWatch(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if handled, code := a.checkNoArgs("watch", args); handled {
		return code
	}
	watchCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var writeErr error
	err := client.Watch(watchCtx, func(st ipc.State) {
		var werr error
		if jsonOutput {
			werr = writeJSON(a.stdout, st)
		} else {
			_, werr = fmt.Fprintln(a.stdout, formatHumanStatus(st, a.currentTime()))
		}
		if werr != nil {
			writeErr = werr
			cancel()
		}
	})

	if writeErr != nil {
		if errors.Is(writeErr, syscall.EPIPE) {
			return exitOK
		}
		return a.failRuntime(writeErr)
	}
	if err == nil || errors.Is(err, io.EOF) || errors.Is(err, context.Canceled) || ctx.Err() != nil {
		return exitOK
	}
	return a.failRuntime(err)
}

func (a *cliApp) cmdCover(ctx context.Context, client *ipc.Client, args []string) int {
	fs := flag.NewFlagSet("cover", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		outputPath string
		trackID    string
	)
	fs.StringVar(&outputPath, "o", "", "Output file path (writes raw bytes to stdout if omitted)")
	fs.StringVar(&outputPath, "output", "", "Output file path (writes raw bytes to stdout if omitted)")
	fs.StringVar(&trackID, "track-id", "", "Optional track ID (defaults to current track)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(a.stdout, "Usage: kikite-ctl cover [-o <path>] [--track-id <id>]")
			return exitOK
		}
		return a.failUsage("cover: %v", err)
	}
	if fs.NArg() > 0 {
		return a.failUsage("cover: unexpected argument %q", fs.Arg(0))
	}

	data, _, err := client.Cover(ctx, trackID)
	if err != nil {
		return a.failRuntime(err)
	}

	if outputPath != "" {
		if err := writeFileAtomic(outputPath, data); err != nil {
			return a.failRuntime(err)
		}
		return exitOK
	}
	if _, err := a.stdout.Write(data); err != nil {
		return a.failRuntime(err)
	}
	return exitOK
}

func (a *cliApp) cmdLyrics(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	fs := flag.NewFlagSet("lyrics", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var (
		trackID string
		plain   bool
	)
	fs.StringVar(&trackID, "track-id", "", "Optional track ID (defaults to current track)")
	fs.BoolVar(&plain, "plain", false, "Print plain lyric lines instead of raw JSON")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(a.stdout, "Usage: kikite-ctl lyrics [--track-id <id>] [--plain]")
			return exitOK
		}
		return a.failUsage("lyrics: %v", err)
	}
	if fs.NArg() > 0 {
		return a.failUsage("lyrics: unexpected argument %q", fs.Arg(0))
	}

	if plain && !jsonOutput {
		entries, err := client.Lyrics(ctx, trackID)
		if err != nil {
			return a.failRuntime(err)
		}
		for i, entry := range entries {
			if i > 0 {
				fmt.Fprintln(a.stdout)
			}
			for _, line := range entry.Line {
				fmt.Fprintln(a.stdout, line.Value)
			}
		}
		return exitOK
	}

	raw, err := client.LyricsRaw(ctx, trackID)
	if err != nil {
		return a.failRuntime(err)
	}
	if _, err := a.stdout.Write(raw); err != nil {
		return a.failRuntime(err)
	}
	if _, err := io.WriteString(a.stdout, "\n"); err != nil {
		return a.failRuntime(err)
	}
	return exitOK
}

func (a *cliApp) cmdEndpoint(client *ipc.Client, args []string, jsonOutput bool) int {
	if handled, code := a.checkNoArgs("endpoint", args); handled {
		return code
	}
	ep := client.Endpoint()
	if jsonOutput {
		out := struct {
			Endpoint    string `json:"endpoint"`
			URL         string `json:"url"`
			SocketPath  string `json:"socketPath,omitempty"`
			FallbackURL string `json:"fallbackUrl,omitempty"`
		}{
			Endpoint:    ep.String(),
			URL:         ep.URL,
			SocketPath:  ep.SocketPath,
			FallbackURL: ep.FallbackURL,
		}
		if err := writeJSON(a.stdout, out); err != nil {
			return a.failRuntime(err)
		}
		return exitOK
	}
	fmt.Fprintln(a.stdout, ep.String())
	return exitOK
}

func (a *cliApp) cmdSimpleControl(ctx context.Context, name string, args []string, jsonOutput bool, fn func(context.Context) error) int {
	if handled, code := a.checkNoArgs(name, args); handled {
		return code
	}
	if err := fn(ctx); err != nil {
		return a.failRuntime(err)
	}
	return a.finishControl(jsonOutput)
}

func (a *cliApp) cmdSeek(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if isHelpArg(args) {
		fmt.Fprintln(a.stdout, "Usage: kikite-ctl seek <ms>")
		return exitOK
	}
	args = stripLeadingDoubleDash(args)
	if len(args) != 1 {
		return a.failUsage("seek requires <ms>")
	}
	ms, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil || ms < 0 {
		return a.failUsage("seek: invalid position %q (expected non-negative integer milliseconds)", args[0])
	}
	if err := client.Seek(ctx, ms); err != nil {
		return a.failRuntime(err)
	}
	return a.finishControl(jsonOutput)
}

func (a *cliApp) cmdSeekBy(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if isHelpArg(args) {
		fmt.Fprintln(a.stdout, "Usage: kikite-ctl seek-by <delta-ms>")
		return exitOK
	}
	args = stripLeadingDoubleDash(args)
	if len(args) != 1 {
		return a.failUsage("seek-by requires <delta-ms>")
	}
	deltaMs, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		return a.failUsage("seek-by: invalid delta %q (expected signed integer milliseconds)", args[0])
	}
	if err := client.SeekRelative(ctx, deltaMs); err != nil {
		return a.failRuntime(err)
	}
	return a.finishControl(jsonOutput)
}

func (a *cliApp) cmdVolume(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if isHelpArg(args) {
		fmt.Fprintln(a.stdout, "Usage: kikite-ctl volume <0.0-1.0 | 0-100% | +5% | -5%>")
		return exitOK
	}
	args = stripLeadingDoubleDash(args)
	if len(args) != 1 {
		return a.failUsage("volume requires <0.0-1.0 | 0-100%% | +5%% | -5%%>")
	}
	val, relative, err := parseVolumeSpec(args[0])
	if err != nil {
		return a.failUsage("volume: %v", err)
	}

	target := val
	if relative {
		st, err := client.State(ctx)
		if err != nil {
			return a.failRuntime(err)
		}
		target = clampFloat(roundFloat6(st.Volume+val), 0.0, 1.0)
	} else {
		target = clampFloat(roundFloat6(val), 0.0, 1.0)
	}

	if err := client.SetVolume(ctx, target); err != nil {
		return a.failRuntime(err)
	}
	return a.finishControl(jsonOutput)
}

func (a *cliApp) cmdShuffle(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if isHelpArg(args) {
		fmt.Fprintln(a.stdout, "Usage: kikite-ctl shuffle [on|off]")
		return exitOK
	}
	switch len(args) {
	case 0:
		if err := client.ToggleShuffle(ctx); err != nil {
			return a.failRuntime(err)
		}
		return a.finishControl(jsonOutput)
	case 1:
		switch strings.ToLower(strings.TrimSpace(args[0])) {
		case "on":
			if err := client.SetShuffle(ctx, true); err != nil {
				return a.failRuntime(err)
			}
		case "off":
			if err := client.SetShuffle(ctx, false); err != nil {
				return a.failRuntime(err)
			}
		default:
			return a.failUsage("shuffle: invalid mode %q (expected on or off)", args[0])
		}
		return a.finishControl(jsonOutput)
	default:
		return a.failUsage("shuffle accepts at most one argument [on|off]")
	}
}

func (a *cliApp) cmdRepeat(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if isHelpArg(args) {
		fmt.Fprintln(a.stdout, "Usage: kikite-ctl repeat [off|all|one]")
		return exitOK
	}
	switch len(args) {
	case 0:
		if err := client.CycleRepeat(ctx); err != nil {
			return a.failRuntime(err)
		}
		return a.finishControl(jsonOutput)
	case 1:
		var mode ipc.RepeatMode
		switch strings.ToLower(strings.TrimSpace(args[0])) {
		case "off":
			mode = ipc.RepeatOff
		case "all":
			mode = ipc.RepeatAll
		case "one":
			mode = ipc.RepeatOne
		default:
			return a.failUsage("repeat: invalid mode %q (expected off, all, or one)", args[0])
		}
		if err := client.SetRepeat(ctx, mode); err != nil {
			return a.failRuntime(err)
		}
		return a.finishControl(jsonOutput)
	default:
		return a.failUsage("repeat accepts at most one argument [off|all|one]")
	}
}

func (a *cliApp) cmdSpeed(ctx context.Context, client *ipc.Client, args []string, jsonOutput bool) int {
	if isHelpArg(args) {
		fmt.Fprintln(a.stdout, "Usage: kikite-ctl speed <rate>")
		return exitOK
	}
	if len(args) != 1 {
		return a.failUsage("speed requires <rate>")
	}
	rate, err := strconv.ParseFloat(args[0], 64)
	if err != nil || math.IsNaN(rate) || math.IsInf(rate, 0) || rate <= 0 {
		return a.failUsage("speed: invalid rate %q (expected positive number, e.g. 0.5–2.0)", args[0])
	}
	if err := client.SetSpeed(ctx, rate); err != nil {
		return a.failRuntime(err)
	}
	return a.finishControl(jsonOutput)
}

func (a *cliApp) finishControl(jsonOutput bool) int {
	if jsonOutput {
		if err := writeJSON(a.stdout, ipc.ControlResponse{OK: true}); err != nil {
			return a.failRuntime(err)
		}
	}
	return exitOK
}

func (a *cliApp) checkNoArgs(name string, args []string) (bool, int) {
	if isHelpArg(args) {
		fmt.Fprintf(a.stdout, "Usage: kikite-ctl %s\n", name)
		return true, exitOK
	}
	if len(args) > 0 {
		return true, a.failUsage("%s: unexpected argument %q", name, args[0])
	}
	return false, exitOK
}

func (a *cliApp) failUsage(format string, args ...any) int {
	fmt.Fprintf(a.stderr, "kikite-ctl: "+format+"\n", args...)
	return exitUsage
}

func (a *cliApp) failRuntime(err error) int {
	fmt.Fprintf(a.stderr, "kikite-ctl: %v\n", err)
	return exitError
}

func (a *cliApp) currentTime() time.Time {
	if a.now != nil {
		return a.now()
	}
	return time.Now()
}

func (a *cliApp) printUsage(w io.Writer) {
	fmt.Fprint(w, `Usage: kikite-ctl [global flags] <command> [args]

Control and inspect a running Kikite Desktop instance via IPC Protocol v1.

Global flags (may appear before or after the command):
  --url <url>        Override Kikite IPC HTTP base URL
  --socket <path>    Override Kikite IPC Unix domain socket path
  --json             Output raw JSON where applicable
  --version          Print version and exit
  -h, --help         Show this help message

Inspection commands:
  health             Check IPC server liveness
  status             Show current playback state
  watch              Stream live state updates over SSE
  cover              Download cover art (-o <path>, --track-id <id>)
  lyrics             Fetch structured lyrics JSON (--track-id <id>, --plain)
  endpoint           Print resolved IPC endpoint

Playback & window commands:
  play               Resume playback
  pause              Pause playback
  play-pause         Toggle play/pause
  stop               Pause and seek to 0:00
  next               Next track
  prev               Previous track
  seek <ms>          Seek to absolute position in milliseconds
  seek-by <delta>    Seek relative offset in milliseconds (+/-)
  volume <level>     Set volume (0.0-1.0, 0-100%, +5%, or -5%)
  shuffle [on|off]   Toggle or set shuffle mode
  repeat [off|all|one]  Cycle or set repeat mode
  speed <rate>       Set playback speed multiplier (0.5-2.0)
  star               Toggle favorite on current track
  raise              Raise the Kikite window
  toggle-window      Toggle Kikite window visibility
`)
}

func formatHumanStatus(st ipc.State, now time.Time) string {
	if st.Track == nil {
		return "Stopped (no track loaded)"
	}

	icon := "⏸"
	if st.Playing {
		icon = "▶"
	}

	star := ""
	if st.Starred || st.Track.Starred {
		star = " ★"
	}

	artist := st.Track.DisplayArtist()
	if artist == "" {
		artist = "Unknown Artist"
	}
	title := strings.TrimSpace(st.Track.Title)
	if title == "" {
		title = "Unknown Track"
	}

	posMs := st.LivePositionMs(now)
	durMs := st.DurationMs
	if durMs <= 0 && st.Track.DurationMs > 0 {
		durMs = st.Track.DurationMs
	}
	vol := int(math.Round(clampFloat(st.Volume, 0.0, 1.0) * 100))

	return fmt.Sprintf("%s %s — %s%s  [%s / %s]  vol %d%%",
		icon,
		artist,
		title,
		star,
		ipc.FormatDuration(posMs),
		ipc.FormatDuration(durMs),
		vol,
	)
}

func parseVolumeSpec(raw string) (value float64, relative bool, err error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false, fmt.Errorf("empty volume value")
	}

	if strings.HasPrefix(s, "+") || strings.HasPrefix(s, "-") {
		relative = true
	}

	isPercent := strings.HasSuffix(s, "%")
	numStr := s
	if isPercent {
		numStr = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	}

	v, err := strconv.ParseFloat(numStr, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false, fmt.Errorf("invalid volume %q", raw)
	}

	if isPercent {
		v /= 100.0
	} else if !relative && v > 1.0 {
		v /= 100.0
	} else if relative && math.Abs(v) > 1.0 {
		v /= 100.0
	}

	if !relative {
		v = clampFloat(v, 0.0, 1.0)
	}
	return v, relative, nil
}

func clampFloat(v, minVal, maxVal float64) float64 {
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func roundFloat6(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

func isHelpArg(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "-help")
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

func writeFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".kikite-cover-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file for %s: %w", path, err)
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
		return fmt.Errorf("write temp file for %s: %w", path, err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file for %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file for %s: %w", path, err)
	}
	_ = os.Chmod(tmpPath, 0o644)

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("rename temp file to %s: %w", path, err)
	}
	cleanup = false
	return nil
}
