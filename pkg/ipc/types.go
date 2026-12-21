package ipc

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

const (
	// ProtocolVersion is the Kikite Desktop IPC protocol version implemented by this package.
	ProtocolVersion = 1

	// DefaultHost is the IPv4 loopback address Kikite binds to by default.
	DefaultHost = "127.0.0.1"

	// DefaultPort is the default loopback TCP port Kikite binds to.
	DefaultPort = 47823

	// DefaultURL is the default loopback HTTP base URL.
	DefaultURL = "http://127.0.0.1:47823"

	// EnvURL is the environment variable that overrides the IPC HTTP base URL.
	EnvURL = "KIKITE_IPC_URL"

	// EnvSocket is the environment variable that overrides the IPC Unix domain socket path.
	EnvSocket = "KIKITE_IPC_SOCKET"
)

// RepeatMode represents Kikite's playback repeat mode.
type RepeatMode string

const (
	RepeatOff RepeatMode = "off"
	RepeatAll RepeatMode = "all"
	RepeatOne RepeatMode = "one"
)

// Discovery holds the metadata written by Kikite to ipc.json on startup.
type Discovery struct {
	ProtocolVersion int    `json:"protocolVersion"`
	AppVersion      string `json:"appVersion"`
	PID             int    `json:"pid"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	URL             string `json:"url"`
	SocketPath      string `json:"socketPath,omitempty"`
}

// Health represents the response from GET /health.
type Health struct {
	OK              bool   `json:"ok"`
	ProtocolVersion int    `json:"protocolVersion"`
	AppVersion      string `json:"appVersion"`
}

// Track describes the currently loaded track in a playback State snapshot.
type Track struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Artist     string   `json:"artist"`
	Artists    []string `json:"artists,omitempty"`
	Album      string   `json:"album"`
	AlbumID    string   `json:"albumId,omitempty"`
	DurationMs int64    `json:"durationMs"`
	CoverArt   string   `json:"coverArt,omitempty"`
	CoverPath  string   `json:"coverPath,omitempty"`
	HasCover   bool     `json:"hasCover"`
	Starred    bool     `json:"starred"`
}

// DisplayArtist returns the track's trimmed Artist string, falling back to
// joining non-empty entries in Artists with ", ".
func (t Track) DisplayArtist() string {
	if a := strings.TrimSpace(t.Artist); a != "" {
		return a
	}
	if len(t.Artists) == 0 {
		return ""
	}
	parts := make([]string, 0, len(t.Artists))
	for _, a := range t.Artists {
		if trimmed := strings.TrimSpace(a); trimmed != "" {
			parts = append(parts, trimmed)
		}
	}
	return strings.Join(parts, ", ")
}

// SearchResult describes a track entry returned by GET /search?q=<query>.
type SearchResult struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Artist   string `json:"artist"`
	Album    string `json:"album"`
	CoverArt string `json:"coverArt,omitempty"`
}

// Session describes an active Listen-Along session in a playback State snapshot.
type Session struct {
	ID        string `json:"id"`
	Listeners int    `json:"listeners"`
	Federated bool   `json:"federated"`
}

// State represents the playback snapshot returned by GET /state and pushed over
// GET /events as `event: state`.
type State struct {
	ProtocolVersion     int        `json:"protocolVersion"`
	Playing             bool       `json:"playing"`
	PositionMs          int64      `json:"positionMs"`
	PositionUpdatedAtMs int64      `json:"positionUpdatedAtMs"`
	DurationMs          int64      `json:"durationMs"`
	Volume              float64    `json:"volume"`
	Speed               float64    `json:"speed"`
	Shuffled            bool       `json:"shuffled"`
	RepeatMode          RepeatMode `json:"repeatMode"`
	Starred             bool       `json:"starred"`
	Track               *Track     `json:"track,omitempty"`
	Session             *Session   `json:"session,omitempty"`
}

// LivePositionMs returns the interpolated, clamped playback position in
// milliseconds at now. When Playing is true and PositionUpdatedAtMs > 0, it
// computes positionMs + (nowMs - positionUpdatedAtMs) * speed and clamps the
// result to [0, durationMs] (when durationMs > 0).
//
// If now is zero, time.Now() is used.
func (s State) LivePositionMs(now time.Time) int64 {
	pos := s.PositionMs
	if s.Playing && s.PositionUpdatedAtMs > 0 {
		if now.IsZero() {
			now = time.Now()
		}
		elapsedMs := now.UnixMilli() - s.PositionUpdatedAtMs
		if elapsedMs > 0 {
			speed := s.Speed
			if speed <= 0 {
				speed = 1.0
			}
			pos += int64(math.Round(float64(elapsedMs) * speed))
		}
	}
	if pos < 0 {
		pos = 0
	}
	dur := s.DurationMs
	if dur <= 0 && s.Track != nil && s.Track.DurationMs > 0 {
		dur = s.Track.DurationMs
	}
	if dur > 0 && pos > dur {
		pos = dur
	}
	return pos
}

// LyricAgent identifies a vocal agent in a StructuredLyrics entry.
type LyricAgent struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Role string `json:"role,omitempty"`
}

// LyricLine represents a single line in a StructuredLyrics response.
type LyricLine struct {
	Start *int64 `json:"start,omitempty"`
	End   *int64 `json:"end,omitempty"`
	Type  string `json:"type,omitempty"`
	Value string `json:"value"`
}

// StructuredLyrics represents an OpenSubsonic structured lyrics entry returned
// by GET /lyrics.
type StructuredLyrics struct {
	DisplayArtist string          `json:"displayArtist,omitempty"`
	DisplayTitle  string          `json:"displayTitle,omitempty"`
	Lang          string          `json:"lang"`
	Synced        bool            `json:"synced"`
	Offset        int64           `json:"offset,omitempty"`
	Kind          string          `json:"kind,omitempty"`
	Agents        []LyricAgent    `json:"agents,omitempty"`
	Source        string          `json:"source,omitempty"`
	Timing        string          `json:"timing,omitempty"`
	Instrumental  bool            `json:"instrumental,omitempty"`
	Line          []LyricLine     `json:"line,omitempty"`
	CueLine       json.RawMessage `json:"cueLine,omitempty"`
}

// ControlRequest is the JSON body sent to POST /control.
type ControlRequest struct {
	Action string `json:"action"`
	Value  any    `json:"value,omitempty"`
}

// MarshalJSON encodes ControlRequest while preserving explicit falsy/zero
// values (false, 0, 0.0, "") and omitting "value" only when Value is nil.
func (r ControlRequest) MarshalJSON() ([]byte, error) {
	if r.Value == nil {
		return json.Marshal(struct {
			Action string `json:"action"`
		}{
			Action: r.Action,
		})
	}
	return json.Marshal(struct {
		Action string `json:"action"`
		Value  any    `json:"value"`
	}{
		Action: r.Action,
		Value:  r.Value,
	})
}

// ControlResponse is the JSON body returned by POST /control and error responses.
type ControlResponse struct {
	OK    bool   `json:"ok,omitempty"`
	Error string `json:"error,omitempty"`
}

// APIError represents a non-2xx or error response returned by the Kikite IPC server.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("kikite ipc HTTP %d: %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("kikite ipc HTTP %d", e.StatusCode)
}

// FormatDuration formats a millisecond duration as "m:ss" (or "h:mm:ss" when
// the duration is at least one hour). Negative values are clamped to 0:00.
func FormatDuration(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	totalSec := ms / 1000
	hours := totalSec / 3600
	minutes := (totalSec % 3600) / 60
	seconds := totalSec % 60
	if hours > 0 {
		return fmt.Sprintf("%d:%02d:%02d", hours, minutes, seconds)
	}
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}

// TruncateRunes truncates s to at most max Unicode code points, appending an
// ellipsis ("…") when truncation occurs.
func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	trimmed := strings.TrimRight(string(runes[:max-1]), " ")
	return trimmed + "…"
}
