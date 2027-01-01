package tools

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"
)

var ErrInvalidScheme = errors.New("unsupported URL scheme")

type HttpClientOption func(*httpClientConfig)

type httpClientConfig struct {
	timeout     time.Duration
	dialTimeout time.Duration
	transport   *http.Transport
}

func WithTimeout(timeout time.Duration) HttpClientOption {
	return func(cfg *httpClientConfig) {
		cfg.timeout = timeout
	}
}

func WithDialTimeout(timeout time.Duration) HttpClientOption {
	return func(cfg *httpClientConfig) {
		cfg.dialTimeout = timeout
	}
}

func WithTransport(transport *http.Transport) HttpClientOption {
	return func(cfg *httpClientConfig) {
		cfg.transport = transport
	}
}

// NewHttpOverSocketClient creates an HTTP client using a Unix socket.
func NewHttpOverSocketClient(socket string, opts ...HttpClientOption) (*http.Client, error) {

	if runtime.GOOS == "windows" {
		return nil, fmt.Errorf("can't run docker client on windows system")
	}

	if socket == "" {
		socket = "/var/run/docker.sock"
	}

	if !HasMode(socket, os.ModeSocket) {
		return nil, fmt.Errorf("docker socket is invalid: %s", socket)
	}

	cfg := httpClientConfig{
		timeout:     10 * time.Second,
		dialTimeout: 5 * time.Second,
	}

	for _, opt := range opts {
		opt(&cfg)
	}

	transport := cfg.transport
	if transport == nil {
		transport = &http.Transport{}
	} else {
		transport = transport.Clone()
	}

	transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{
			Timeout: cfg.dialTimeout,
		}).DialContext(ctx, "unix", socket)
	}

	return &http.Client{
		Transport: transport,
		Timeout:   cfg.timeout,
	}, nil
}

// NormalizeURL normalizes HTTP/HTTPS URL.
func NormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)

	u, err := url.Parse(raw)
	if err != nil {
		return "", err
	}

	u.Scheme = strings.ToLower(u.Scheme)
	u.Host = strings.ToLower(u.Host)

	if u.Scheme != "http" && u.Scheme != "https" {
		return "", ErrInvalidScheme
	}

	if u.Host == "" {
		return "", url.InvalidHostError(u.Host)
	}

	return u.String(), nil
}
