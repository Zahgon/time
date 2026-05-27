/*
Copyright (c) Facebook, Inc. and its affiliates.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Package ntrip provides an NTRIP client for pushing RTCM correction data
// to an NTRIP caster. It implements the NTRIP v1 SOURCE protocol and
// supports connecting through an HTTP CONNECT proxy with TLS client
// certificate authentication.
package ntrip

import (
	"bufio"
	"context"
	"log/slog"
	"net"
)

const defaultUserAgent = "NTRIP rtcm/1.0"

// Config holds the NTRIP caster connection parameters.
type Config struct {
	// Caster is the address of the NTRIP caster (host:port).
	Caster string
	// Mountpoint is the caster mountpoint (e.g., "/MOUNT01").
	Mountpoint string
	// Password is the NTRIP v1 SOURCE password.
	Password string
	// Username is an optional username for identification.
	Username string
	// UserAgent is the source agent string sent to the caster.
	// Defaults to "NTRIP rtcm/1.0" if empty.
	UserAgent string
}

// ProxyConfig holds the HTTP CONNECT proxy parameters.
type ProxyConfig struct {
	// Address is the proxy address (host:port).
	Address string
	// CertFile is the path to the PEM-encoded TLS client certificate.
	CertFile string
	// KeyFile is the path to the PEM-encoded TLS client private key.
	KeyFile string
}

// Option configures a Client.
type Option func(*Client)

// WithProxy configures the client to connect through an HTTP CONNECT proxy.
func WithProxy(cfg ProxyConfig) Option { _ = "STUB: not implemented"; return *new(Option) }

// WithLogger sets the logger for the client.
func WithLogger(logger *slog.Logger) Option { _ = "STUB: not implemented"; return *new(Option) }

// Client is an NTRIP v1 SOURCE client that pushes RTCM data to a caster.
// It implements io.WriteCloser.
type Client struct {
	config Config
	proxy  *ProxyConfig
	logger *slog.Logger
	conn   net.Conn
}

// NewClient creates a new NTRIP client with the given configuration.
func NewClient(cfg Config, opts ...Option) *Client { _ = "STUB: not implemented"; return nil }

// Connect establishes a connection to the NTRIP caster. If a proxy is
// configured, it first establishes an HTTP CONNECT tunnel through the proxy
// with TLS client certificate authentication. Then it performs the NTRIP v1
// SOURCE handshake.
func (c *Client) Connect(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// Write sends RTCM data to the caster. The client must be connected.
func (c *Client) Write(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// Close closes the connection to the caster.
func (c *Client) Close() error { _ = "STUB: not implemented"; return nil }

// dial establishes a TCP connection to the caster, optionally through a proxy.
func (c *Client) dial(ctx context.Context) (net.Conn, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil
}

// dialViaProxy establishes a connection through an HTTP CONNECT proxy with
// TLS client certificate authentication.
func (c *Client) dialViaProxy(ctx context.Context) (net.Conn, error) {
	_ = "STUB: not implemented"
	return *new(net.Conn), nil
}

// Send HTTP CONNECT request.

// Read proxy response.

// Consume remaining response headers.

// Return a connection that reads from the buffered reader (which may
// have consumed bytes beyond the CONNECT response) and writes directly.

// sourceHandshake performs the NTRIP v1 SOURCE handshake.
// Protocol:
//
//	Client sends:  SOURCE <password> <mountpoint>\r\n
//	               Source-Agent: <useragent>\r\n
//	               \r\n
//	Server sends:  ICY 200 OK\r\n
//	               \r\n
func (c *Client) sourceHandshake(conn net.Conn) error { _ = "STUB: not implemented"; return nil }

// Consume remaining response headers until empty line.

// bufferedConn wraps a net.Conn to use a bufio.Reader for reads.
// This is needed after proxy CONNECT because the bufio.Reader may have
// buffered data beyond the HTTP response that we need to read.
type bufferedConn struct {
	reader *bufio.Reader
	net.Conn
}

func (c *bufferedConn) Read(p []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
