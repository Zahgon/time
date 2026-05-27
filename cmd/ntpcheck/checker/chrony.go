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

package checker

import (
	"io"
	"net"

	"github.com/facebook/time/ntp/chrony"
)

type chronyConn struct {
	net.Conn
	local string
}

// dialUnix opens a unixgram connection with chrony
func dialUnix(address string) (*chronyConn, error) { _ = "STUB: not implemented"; return nil, nil }

// Close closes the unixgram connection with chrony
func (c *chronyConn) Close() error { _ = "STUB: not implemented"; return nil }

type chronyClient interface {
	Communicate(packet chrony.RequestPacket) (chrony.ResponsePacket, error)
}

// ChronyCheck gathers NTP stats using chronyc/chronyd protocol client
type ChronyCheck struct {
	Client   chronyClient
	unixConn bool
}

// chrony reports all float measures in seconds, while NTP and this tool operate ms
func secToMS(seconds float64) float64 { _ = "STUB: not implemented"; return 0 }

// Run is the main method of ChronyCheck and it fetches all information to return NTPCheckResult.
// Essentially we request tracking info, num of peers, and then request source_data and ntp_data
// for each peer individually.
func (n *ChronyCheck) Run() (*NTPCheckResult, error) { _ = "STUB: not implemented"; return nil, nil }

// tracking data

// no real events for chrony

// sources list

// per-source data

// get ntpdata when using a unix socket
// Skip sources with unresolved addresses (IPADDR_ID family) as they don't have valid IPs

// get peer sourcename using a unix socket
// Skip sources with unresolved addresses (IPADDR_ID family) as they don't have valid IPs

// if main sync source, update ClockSource info

// ServerStats return server stats
func (n *ChronyCheck) ServerStats() (*ServerStats, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Unix returns true if connected via a unix socket
func (n *ChronyCheck) Unix() bool {
	_ = "STUB: not implemented"

	// NewChronyCheck is a constructor for ChronyCheck
	return false
}

func NewChronyCheck(conn io.ReadWriter) *ChronyCheck { _ = "STUB: not implemented"; return nil }
