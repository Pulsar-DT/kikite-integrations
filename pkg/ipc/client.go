package ipc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultRequestTimeout = 10 * time.Second
	defaultBackoffMin     = 1 * time.Second
	defaultBackoffMax     = 5 * time.Second
	maxJSONBodyBytes      = 4 << 20  // 4 MiB
	maxCoverBodyBytes     = 16 << 20 // 16 MiB
	maxErrorBodyBytes     = 64 << 10 // 64 KiB
)

// Option configures a Client created by NewClient.
type Option func(*Client)

// WithURL configures the client to connect to an explicit HTTP base URL,
// overriding environment variables, ipc.json discovery, and any prior WithSocket option.
func WithURL(rawURL string) Option {
	return func(c *Client) {
		c.explicitURL = strings.TrimSpace(rawURL)
		if c.explicitURL != "" {
			c.explicitSocket = ""
		}
	}
}

// WithSocket configures the client to connect to an explicit Unix domain socket
// path, overriding environment variables, ipc.json discovery, and any prior WithURL option.
func WithSocket(socketPath string) Option {
	return func(c *Client) {
		c.explicitSocket = strings.TrimSpace(socketPath)
		if c.explicitSocket != "" {
			c.explicitURL = ""
		}
	}
}

// WithHTTPClient supplies a custom *http.Client for requests. For SSE streaming
// (Watch / WatchLoop), a shallow copy with Timeout disabled is used so the
// stream is not aborted by a request-level timeout.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		c.customHTTPClient = hc
	}
}

// Client talks to a local Kikite Desktop IPC Protocol v1 server over loopback
// HTTP or a Unix domain socket. A Client is safe for concurrent use by multiple
// goroutines.
type Client struct {
	explicitURL      string
	explicitSocket   string
	customHTTPClient *http.Client

	watchBackoffMin time.Duration
	watchBackoffMax time.Duration

	mu             sync.Mutex
	tcpTransport   *http.Transport
	unixSocketPath string
	unixTransport  *http.Transport
}

// NewClient constructs a new Kikite IPC client with the given options.
// With no options, the client automatically resolves the endpoint from
// environment variables, ipc.json, or the default loopback URL.
func NewClient(opts ...Option) *Client {
	c := &Client{
		watchBackoffMin: defaultBackoffMin,
		watchBackoffMax: defaultBackoffMax,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(c)
		}
	}
	return c
}

// Endpoint resolves the active IPC endpoint using the client's options,
// environment variables, ipc.json discovery file, or default fallback.
func (c *Client) Endpoint() Endpoint {
	return ResolveEndpoint(c.explicitURL, c.explicitSocket)
}

func (c *Client) httpClientFor(ep Endpoint, streaming bool) (*http.Client, error) {
	if c.customHTTPClient != nil {
		if streaming && c.customHTTPClient.Timeout != 0 {
			clone := *c.customHTTPClient
			clone.Timeout = 0
			return &clone, nil
		}
		return c.customHTTPClient, nil
	}

	tr, err := c.transportFor(ep)
	if err != nil {
		return nil, err
	}

	timeout := defaultRequestTimeout
	if streaming {
		timeout = 0
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
	}, nil
}

func (c *Client) transportFor(ep Endpoint) (*http.Transport, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if ep.SocketPath != "" {
		if c.unixTransport != nil && c.unixSocketPath == ep.SocketPath {
			return c.unixTransport, nil
		}
		tr, err := newUnixTransport(ep.SocketPath)
		if err != nil {
			return nil, err
		}
		if c.unixTransport != nil {
			c.unixTransport.CloseIdleConnections()
		}
		c.unixSocketPath = ep.SocketPath
		c.unixTransport = tr
		return tr, nil
	}

	if c.tcpTransport == nil {
		dialer := &net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}
		c.tcpTransport = &http.Transport{
			Proxy:               nil, // Never proxy local loopback IPC traffic.
			DialContext:         dialer.DialContext,
			MaxIdleConns:        8,
			MaxIdleConnsPerHost: 8,
			IdleConnTimeout:     30 * time.Second,
			ForceAttemptHTTP2:   false,
		}
	}
	return c.tcpTransport, nil
}

func (c *Client) doOnce(ctx context.Context, ep Endpoint, method, reqPath string, body []byte, contentType, accept string, streaming bool) (*http.Response, error) {
	hc, err := c.httpClientFor(ep, streaming)
	if err != nil {
		return nil, err
	}

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, ep.URL+reqPath, bodyReader)
	if err != nil {
		return nil, err
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if accept != "" {
		req.Header.Set("Accept", accept)
	}
	if streaming {
		req.Header.Set("Cache-Control", "no-cache")
	}

	return hc.Do(req)
}

func (c *Client) do(ctx context.Context, ep Endpoint, method, reqPath string, body []byte, contentType, accept string, streaming bool) (*http.Response, error) {
	resp, err := c.doOnce(ctx, ep, method, reqPath, body, contentType, accept, streaming)
	if err == nil {
		return resp, nil
	}
	if ctx.Err() == nil && c.customHTTPClient == nil && ep.SocketPath != "" && ep.FallbackURL != "" {
		fallbackEp := Endpoint{URL: ep.FallbackURL}
		fbResp, fbErr := c.doOnce(ctx, fallbackEp, method, reqPath, body, contentType, accept, streaming)
		if fbErr == nil {
			return fbResp, nil
		}
		return nil, fmt.Errorf("unix socket %s failed (%v); fallback %s: %w", ep.SocketPath, err, ep.FallbackURL, fbErr)
	}
	return nil, err
}

// Health calls GET /health and returns the server's liveness and version metadata.
func (c *Client) Health(ctx context.Context) (Health, error) {
	var h Health
	if err := c.getJSON(ctx, "/health", &h); err != nil {
		return Health{}, err
	}
	return h, nil
}

// State calls GET /state and returns the current playback state snapshot.
func (c *Client) State(ctx context.Context) (State, error) {
	var s State
	if err := c.getJSON(ctx, "/state", &s); err != nil {
		return State{}, err
	}
	return s, nil
}

// Cover calls GET /cover (or GET /cover?trackId=<id> when trackID is non-empty)
// and returns the raw artwork image bytes and HTTP Content-Type header.
func (c *Client) Cover(ctx context.Context, trackID string) (data []byte, contentType string, err error) {
	reqPath := "/cover"
	if tid := strings.TrimSpace(trackID); tid != "" {
		reqPath += "?trackId=" + url.QueryEscape(tid)
	}

	resp, err := c.do(ctx, c.Endpoint(), http.MethodGet, reqPath, nil, "", "image/*", false)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", parseAPIError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxCoverBodyBytes))
	if err != nil {
		return nil, "", fmt.Errorf("read cover response: %w", err)
	}
	return raw, resp.Header.Get("Content-Type"), nil
}

// LyricsRaw calls GET /lyrics (or GET /lyrics?trackId=<id> when trackID is
// non-empty) and returns the raw JSON array payload.
func (c *Client) LyricsRaw(ctx context.Context, trackID string) (json.RawMessage, error) {
	reqPath := "/lyrics"
	if tid := strings.TrimSpace(trackID); tid != "" {
		reqPath += "?trackId=" + url.QueryEscape(tid)
	}

	resp, err := c.do(ctx, c.Endpoint(), http.MethodGet, reqPath, nil, "", "application/json", false)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, parseAPIError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxJSONBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("read lyrics response: %w", err)
	}
	trimmed := bytes.TrimSpace(raw)
	if !json.Valid(trimmed) {
		return nil, fmt.Errorf("kikite ipc: invalid JSON in /lyrics response")
	}
	return json.RawMessage(trimmed), nil
}

// Lyrics calls GET /lyrics (or GET /lyrics?trackId=<id> when trackID is
// non-empty) and decodes the OpenSubsonic StructuredLyrics array.
func (c *Client) Lyrics(ctx context.Context, trackID string) ([]StructuredLyrics, error) {
	raw, err := c.LyricsRaw(ctx, trackID)
	if err != nil {
		return nil, err
	}
	var out []StructuredLyrics
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("decode lyrics response: %w", err)
	}
	if out == nil {
		out = []StructuredLyrics{}
	}
	return out, nil
}

// Search calls GET /search?q=<query> and returns up to 20 matching tracks from
// Kikite's active OpenSubsonic server.
func (c *Client) Search(ctx context.Context, query string) ([]SearchResult, error) {
	q := strings.TrimSpace(query)
	reqPath := "/search?q=" + url.QueryEscape(q)
	var out []SearchResult
	if err := c.getJSON(ctx, reqPath, &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = []SearchResult{}
	}
	return out, nil
}

// Control sends a playback or window control command via POST /control with
// Content-Type: application/json. Pass nil for value when the action takes no
// argument (or uses its default toggle/cycle behavior).
func (c *Client) Control(ctx context.Context, action string, value any) error {
	payload, err := json.Marshal(ControlRequest{
		Action: action,
		Value:  value,
	})
	if err != nil {
		return fmt.Errorf("encode control request: %w", err)
	}
	return c.postControl(ctx, payload)
}

func (c *Client) postControl(ctx context.Context, payload []byte) error {
	resp, err := c.do(
		ctx,
		c.Endpoint(),
		http.MethodPost,
		"/control",
		payload,
		"application/json",
		"application/json",
		false,
	)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	if err != nil {
		return fmt.Errorf("read control response: %w", err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	var cr ControlResponse
	if err := json.Unmarshal(raw, &cr); err == nil {
		if cr.Error != "" {
			return &APIError{StatusCode: resp.StatusCode, Message: cr.Error}
		}
	}
	return nil
}

// Play resumes playback if paused with a track loaded.
func (c *Client) Play(ctx context.Context) error {
	return c.Control(ctx, "play", nil)
}

// Pause pauses playback if playing.
func (c *Client) Pause(ctx context.Context) error {
	return c.Control(ctx, "pause", nil)
}

// TogglePlayPause toggles play/pause state.
func (c *Client) TogglePlayPause(ctx context.Context) error {
	return c.Control(ctx, "togglePlayPause", nil)
}

// Stop pauses playback and seeks back to 0 ms.
func (c *Client) Stop(ctx context.Context) error {
	return c.Control(ctx, "stop", nil)
}

// Next skips to the next track.
func (c *Client) Next(ctx context.Context) error {
	return c.Control(ctx, "next", nil)
}

// Previous restarts the current track or skips to the previous track.
func (c *Client) Previous(ctx context.Context) error {
	return c.Control(ctx, "previous", nil)
}

// Seek seeks to an absolute position in milliseconds (>= 0).
func (c *Client) Seek(ctx context.Context, ms int64) error {
	return c.Control(ctx, "seek", ms)
}

// SeekRelative seeks relative to the current position in milliseconds (+/-).
func (c *Client) SeekRelative(ctx context.Context, deltaMs int64) error {
	return c.Control(ctx, "seekRelative", deltaMs)
}

// SetVolume sets playback volume in the range [0.0, 1.0].
func (c *Client) SetVolume(ctx context.Context, vol float64) error {
	return c.Control(ctx, "volume", vol)
}

// ToggleShuffle toggles shuffle mode on or off.
func (c *Client) ToggleShuffle(ctx context.Context) error {
	return c.Control(ctx, "shuffle", nil)
}

// SetShuffle explicitly enables or disables shuffle mode.
func (c *Client) SetShuffle(ctx context.Context, enabled bool) error {
	return c.Control(ctx, "shuffle", enabled)
}

// CycleRepeat cycles through Kikite's repeat modes.
func (c *Client) CycleRepeat(ctx context.Context) error {
	return c.Control(ctx, "repeat", nil)
}

// SetRepeat sets an explicit repeat mode (RepeatOff, RepeatAll, or RepeatOne).
func (c *Client) SetRepeat(ctx context.Context, mode RepeatMode) error {
	return c.Control(ctx, "repeat", string(mode))
}

// SetSpeed sets the playback speed multiplier (0.5–2.0).
func (c *Client) SetSpeed(ctx context.Context, speed float64) error {
	return c.Control(ctx, "speed", speed)
}

// ToggleStar stars or unstars the currently playing track.
func (c *Client) ToggleStar(ctx context.Context) error {
	return c.Control(ctx, "toggleStar", nil)
}

// PlayTrack plays a track from the current queue by its track ID.
func (c *Client) PlayTrack(ctx context.Context, trackID string) error {
	payload, err := json.Marshal(struct {
		Action  string `json:"action"`
		TrackID string `json:"trackId"`
	}{
		Action:  "playTrack",
		TrackID: strings.TrimSpace(trackID),
	})
	if err != nil {
		return fmt.Errorf("encode playTrack request: %w", err)
	}
	return c.postControl(ctx, payload)
}

// RaiseWindow brings the Kikite window to the foreground.
func (c *Client) RaiseWindow(ctx context.Context) error {
	return c.Control(ctx, "raiseWindow", nil)
}

// ToggleWindow shows or hides the Kikite window.
func (c *Client) ToggleWindow(ctx context.Context) error {
	return c.Control(ctx, "toggleWindow", nil)
}

func (c *Client) getJSON(ctx context.Context, reqPath string, out any) error {
	resp, err := c.do(ctx, c.Endpoint(), http.MethodGet, reqPath, nil, "", "application/json", false)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return parseAPIError(resp)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxJSONBodyBytes))
	if err != nil {
		return fmt.Errorf("read %s response: %w", reqPath, err)
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode %s response: %w", reqPath, err)
	}
	return nil
}

func parseAPIError(resp *http.Response) error {
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	var cr ControlResponse
	if len(raw) > 0 && json.Unmarshal(raw, &cr) == nil && cr.Error != "" {
		return &APIError{
			StatusCode: resp.StatusCode,
			Message:    cr.Error,
		}
	}
	msg := strings.TrimSpace(string(raw))
	if msg == "" {
		msg = http.StatusText(resp.StatusCode)
	}
	return &APIError{
		StatusCode: resp.StatusCode,
		Message:    msg,
	}
}
