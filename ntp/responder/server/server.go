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

/*
Package server implements simple UDP server to work with NTP packets.
In addition, it run checker, announce and stats implementations
*/
package server

import (
	"context"
	"net"
	"time"

	ntp "github.com/facebook/time/ntp/protocol"
	"golang.org/x/sys/unix"
)

// task is a data structure with everything needed to work independently on NTP packet.
type task struct {
	connFd   int
	addr     unix.Sockaddr
	received time.Time
	request  *ntp.Packet
	stats    Stats
}

// Server is a type for UDP server which handles connections.
type Server struct {
	Config   Config
	Announce Announce
	Stats    Stats
	Checker  Checker
	tasks    chan task
}

// Start UDP server.
func (s *Server) Start(ctx context.Context, cancelFunc context.CancelFunc) {
	_ = "STUB: not implemented"
	return
}

// Pre-create workers

// Need to be sure IP is on interface:

// Run checker periodically

// Run PHC-SYS offset periodically

// First run will be 30 seconds delayed

// Stop will stop announcement, delete IPs from interfaces
func (s *Server) Stop() { _ = "STUB: not implemented"; return }

func (s *Server) startListener(conn *net.UDPConn) { _ = "STUB: not implemented"; return }

// get connection file descriptor

// Dup the fd to get a copy not managed by Go's netpoller

// Enable RX timestamps

// read kernel timestamp from incoming packet

// our connection was closed

func (s *Server) startWorker() { _ = "STUB: not implemented"; return }

// Pre-allocating response buffer

// serve checks the request format
// gets time from local and respond.
func (t *task) serve(response *ntp.Packet, extraoffset time.Duration) {
	_ = "STUB: not implemented"
	return
}

// fillStaticHeaders pre-sets all the headers per worker which will never change
// numbers are taken from tcpdump.
func (s *Server) fillStaticHeaders(response *ntp.Packet) { _ = "STUB: not implemented"; return }

// Root delay. We pretend to be stratum 1

// Root dispersion, big-endian 0.000015

// Reference ID ATOM. Only for stratum 1

// generateResponse generates response NTP packet
// See more in protocol/ntp/packet.go.
func generateResponse(now time.Time, received time.Time, request, response *ntp.Packet) {
	_ = "STUB: not implemented"
	return
}

// Poll

// Reference Timestamp
// RFC: "Local time at which the local clock was last set or corrected."
// Because we don't have this info (no access to chronyd/ntpd) we need to
// come up with something. Just returning "now" will not fly and chronyd/ntpd
// will exclude "inconsistent host". So once per 1000s sounds "consistent" enough

// Originate Timestamp
// RFC: "Local time at which the request departed the client host for the service host."

// Receive Timestamp
// RFC: "Local time at which the request arrived at the service host."

// Transmit Timestamp
// RFC: "Local time at which the reply departed the service host for the client host."
