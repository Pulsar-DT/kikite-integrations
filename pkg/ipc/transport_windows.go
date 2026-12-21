//go:build windows

package ipc

import (
	"errors"
	"net/http"
)

const supportsUnixSockets = false

func newUnixTransport(socketPath string) (*http.Transport, error) {
	return nil, errors.New("kikite ipc: unix domain sockets are not supported on windows")
}
