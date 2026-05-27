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

package client

import (
	"context"
	"net/netip"
	"time"

	"golang.org/x/sys/unix"

	ptp "github.com/facebook/time/ptp/protocol"
)

// ReqDelay is a helper to build ptp.SyncDelayReq
func ReqDelay(clockID ptp.ClockIdentity, portID uint16) *ptp.SyncDelayReq {
	_ = "STUB: not implemented"
	return nil
}

// will be populated on sending
//#nosec G115

//#nosec G115

// ReqAnnounce is a helper to build ptp.Announce
// Used for ptping not sptp (sptp sends DELAY_REQ packets only)
func ReqAnnounce(clockID ptp.ClockIdentity, portID uint16, ts time.Time) *ptp.Announce {
	_ = "STUB: not implemented"
	return nil
}

// will be populated on sending

// RunResult is what we return from single client-server interaction
type RunResult struct {
	Server      netip.Addr
	Measurement *MeasurementResult
	Error       error
}

// Client contains attributes associated with SPTP client communication to a single server
type Client struct {
	// server address
	server netip.Addr
	// packet sequence counter
	eventSequence uint16
	// mask for sequence ID value
	sequenceIDMask uint16
	// const value for sequence ID
	sequenceIDValue uint16
	// chan for received packets event regardless of port
	inChan chan bool
	// listening connection on port 319
	eventConn UDPConnWithTS
	// outgoing DELAY_REQ packet
	delayRequest *ptp.SyncDelayReq
	// outgoing packet bytes buffer
	delayReqBytes []byte
	// socket address
	eventAddr unix.Sockaddr
	// where we store timestamps
	m *measurements
	// where we store our metrics
	stats StatsServer
	// Whether the client is assumed to be using an asymmetric path
	asymmetric bool
	// Running counter of consecutive asymmetric results received
	asymmetryCounter int
}

func (c *Client) incrementSequence() { _ = "STUB: not implemented"; return }

// SendDelayReq sends an DELAY_REQ packet via event socket
func (c *Client) SendDelayReq(p *ptp.SyncDelayReq) (uint16, time.Time, error) {
	_ = "STUB: not implemented"
	return 0, *new(time.Time), nil
}

// send packet

// SendAnnounce sends an ANNOUNCE packet via event socket
// NOTE: this is used by ptping and is not required for sptp
func (c *Client) SendAnnounce(p *ptp.Announce) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// send packet
// since client only has the event conn we have to read the TS

// NewClient initializes sptp client
func NewClient(target netip.Addr, targetPort int, clockID ptp.ClockIdentity, eventConn UDPConnWithTS, cfg *Config, stats StatsServer) (*Client, error) {
	_ = "STUB: not implemented"
	// where to send to
	return nil, nil
}

// handleAnnounce handles ANNOUNCE packet
func (c *Client) handleAnnounce(b *ptp.Announce) { _ = "STUB: not implemented"; return }

// announce carries T1 and CF2

// handleSync handles SYNC packet and adds send timestamp to measurements
func (c *Client) handleSync(b *ptp.SyncDelayReq, ts time.Time) { _ = "STUB: not implemented"; return }

// T2 and CF1

// SYNC includes T4 as well

// handleDelayReq handles DELAY_REQ packet and responds with SYNC
// NOTE: this is used by ptping and is not required for sptp
func (c *Client) handleDelayReq(clockID ptp.ClockIdentity, ts time.Time) error {
	_ = "STUB: not implemented"
	return nil
}

// RunOnce produces one client-server exchange
func (c *Client) RunOnce(ctx context.Context, config *Config) *RunResult {
	_ = "STUB: not implemented"
	return nil
}
