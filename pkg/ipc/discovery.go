package ipc

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Endpoint identifies how the client connects to Kikite's IPC server.
// When SocketPath is non-empty, HTTP requests are dialed over that Unix domain
// socket using URL (typically "http://localhost") as the request base URL.
// When FallbackURL is also set (for example from ipc.json), transport-level
// errors against a stale Unix socket transparently fall back to FallbackURL.
type Endpoint struct {
	URL         string
	SocketPath  string
	FallbackURL string
}

// IsUnix reports whether the endpoint connects via a Unix domain socket.
func (e Endpoint) IsUnix() bool {
	return e.SocketPath != ""
}

// String returns a human-readable representation of the endpoint.
func (e Endpoint) String() string {
	if e.SocketPath != "" {
		return "unix://" + e.SocketPath
	}
	return e.URL
}

// DiscoveryFilePath returns the default per-user path to Kikite's ipc.json
// discovery file for the current operating system:
//   - Linux:   $XDG_RUNTIME_DIR/kikite/ipc.json (fallback ~/.cache/kikite/ipc.json)
//   - macOS:   ~/Library/Application Support/kikite/ipc.json
//   - Windows: %LOCALAPPDATA%\kikite\ipc.json (fallback %APPDATA%\kikite\ipc.json)
func DiscoveryFilePath() string {
	return discoveryFilePathForOS(runtime.GOOS, os.Getenv)
}

func discoveryFilePathForOS(goos string, getenv func(string) string) string {
	switch goos {
	case "darwin":
		home := strings.TrimSpace(getenv("HOME"))
		if home == "" {
			if h, err := os.UserHomeDir(); err == nil {
				home = strings.TrimSpace(h)
			}
		}
		if home == "" {
			return ""
		}
		return filepath.Join(home, "Library", "Application Support", "kikite", "ipc.json")

	case "windows":
		dir := strings.TrimSpace(getenv("LOCALAPPDATA"))
		if dir == "" {
			dir = strings.TrimSpace(getenv("APPDATA"))
		}
		if dir == "" {
			return ""
		}
		return filepath.Join(dir, "kikite", "ipc.json")

	default: // linux and other unix-like platforms
		if xdg := strings.TrimSpace(getenv("XDG_RUNTIME_DIR")); xdg != "" {
			return filepath.Join(xdg, "kikite", "ipc.json")
		}
		home := strings.TrimSpace(getenv("HOME"))
		if home == "" {
			if h, err := os.UserHomeDir(); err == nil {
				home = strings.TrimSpace(h)
			}
		}
		if home == "" {
			return ""
		}
		return filepath.Join(home, ".cache", "kikite", "ipc.json")
	}
}

// ReadDiscovery reads and parses Kikite's default ipc.json discovery file.
func ReadDiscovery() (*Discovery, error) {
	path := DiscoveryFilePath()
	if path == "" {
		return nil, fmt.Errorf("kikite discovery path unavailable: %w", os.ErrNotExist)
	}
	return readDiscoveryFile(path)
}

func readDiscoveryFile(path string) (*Discovery, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Discovery
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &d, nil
}

// ResolveEndpoint determines the IPC endpoint using the following priority:
//  1. Explicit arguments (explicitURL / explicitSocket)
//  2. Environment variables (KIKITE_IPC_URL / KIKITE_IPC_SOCKET)
//  3. ipc.json discovery file (on Unix, prefers socketPath when it exists on
//     disk and no explicit HTTP URL was requested, falling back to url)
//  4. Default loopback URL (http://127.0.0.1:47823)
func ResolveEndpoint(explicitURL, explicitSocket string) Endpoint {
	explicitURL = strings.TrimSpace(explicitURL)
	explicitSocket = strings.TrimSpace(explicitSocket)

	if explicitURL != "" {
		return Endpoint{URL: normalizeBaseURL(explicitURL)}
	}
	if explicitSocket != "" {
		return Endpoint{URL: "http://localhost", SocketPath: explicitSocket}
	}

	if envURL := strings.TrimSpace(os.Getenv(EnvURL)); envURL != "" {
		return Endpoint{URL: normalizeBaseURL(envURL)}
	}
	if envSocket := strings.TrimSpace(os.Getenv(EnvSocket)); envSocket != "" {
		return Endpoint{URL: "http://localhost", SocketPath: envSocket}
	}

	if disc, err := ReadDiscovery(); err == nil && disc != nil {
		fallbackURL := discoveryHTTPURL(disc)
		if supportsUnixSockets {
			if sock := strings.TrimSpace(disc.SocketPath); sock != "" && socketFileExists(sock) {
				return Endpoint{
					URL:         "http://localhost",
					SocketPath:  sock,
					FallbackURL: fallbackURL,
				}
			}
		}
		if fallbackURL != "" {
			return Endpoint{URL: fallbackURL}
		}
	}

	return Endpoint{URL: DefaultURL}
}

func discoveryHTTPURL(disc *Discovery) string {
	if disc == nil {
		return ""
	}
	if u := strings.TrimSpace(disc.URL); u != "" {
		return normalizeBaseURL(u)
	}
	if disc.Port > 0 {
		host := strings.TrimSpace(disc.Host)
		if host == "" {
			host = DefaultHost
		}
		return fmt.Sprintf("http://%s:%d", host, disc.Port)
	}
	return ""
}

func normalizeBaseURL(raw string) string {
	u := strings.TrimRight(strings.TrimSpace(raw), "/")
	if u == "" {
		return DefaultURL
	}
	if !strings.Contains(u, "://") {
		u = "http://" + u
	}
	return u
}

func socketFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
