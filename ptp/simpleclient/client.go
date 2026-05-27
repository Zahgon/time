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

package simpleclient

import (
	"context"
	"net"
	"time"

	"golang.org/x/sync/errgroup"

	ptp "github.com/facebook/time/ptp/protocol"
	"github.com/facebook/time/timestamp"
)

type state int

const (
	stateInit = iota
	stateInProgress
	stateDone
)

var stateToString = map[state]string{
	stateInit:       "INIT",
	stateDone:       "DONE",
	stateInProgress: "IN_PROGRESS",
}

func (s state) String() string { _ = "STUB: not implemented"; return "" }

// inPacket is input packet data + receive timestamp
type inPacket struct {
	data []byte
	ts   time.Time
}

// UDPConn describes what functionality we expect from UDP connection
type UDPConn interface {
	ReadFromUDP(b []byte) (int, *net.UDPAddr, error)
	WriteTo(b []byte, addr net.Addr) (int, error)
	Close() error
}

// UDPConnWithTS describes what functionality we expect from UDP connection that allows us to read TX timestamps
type UDPConnWithTS interface {
	UDPConn
	WriteToWithTS(b []byte, addr net.Addr) (int, time.Time, error)
}

type udpConnTS struct {
	*net.UDPConn
}

func (c *udpConnTS) WriteToWithTS(b []byte, addr net.Addr) (int, time.Time, error) {
	_ = "STUB: not implemented"
	return 0, *new(time.Time), nil
}

// get FD of the connection. Can be optimized by doing this when connection is created

// Config specifies Client run options
type Config struct {
	// address of a server to talk to
	Address string
	// interface name that we'll use to send/receive packets
	Iface string
	// timeout of whole session
	Timeout time.Duration
	// for how long we'll request unicast transmission from server
	Duration time.Duration
	// what type of typestamping to use
	Timestamping timestamp.Timestamp
}

// Client is a very simplified PTPv2 unicast client.
// Whenever it has all the data to calculate offset/delay/etc
// it will call provided callback function with `MeasurementResult`.
type Client struct {
	cfg *Config

	// state management
	// packet sequence counters
	genSequence   uint16
	eventSequence uint16
	// state enum
	state state

	// chan for received packets regardless of port
	inChan chan *inPacket
	// listening connection on port 320
	genConn UDPConn
	// listening connection on port 319
	eventConn UDPConnWithTS
	// addresses of server we'll talk to, for both 319 and 320 port
	genAddr   *net.UDPAddr
	eventAddr *net.UDPAddr
	// our clockID derived from MAC address
	clockID ptp.ClockIdentity
	// where we store timestamps
	m *measurements
	// what to do when we receive latest measurement
	callback func(*MeasurementResult)
}

// New initializes new PTPv2 unicast client
func New(cfg *Config, callback func(*MeasurementResult)) *Client {
	_ = "STUB: not implemented"
	return nil
}

func (c *Client) sendGeneralMsg(p ptp.Packet) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// send packet

func (c *Client) sendEventMsg(p ptp.Packet) (uint16, time.Time, error) {
	_ = "STUB: not implemented"
	return 0, *new(time.Time), nil
}

// send packet

func (c *Client) setup(ctx context.Context, eg *errgroup.Group) error {
	_ = "STUB: not implemented"
	return nil
}

// addresses
// where to send to

// bind to general port

// bind to event port

// get FD of the connection. Can be optimized by doing this when connection is created

// we need to enable HW or SW timestamps on event port

// set it to blocking mode, otherwise recvmsg will just return with nothing most of the time

// get packets from general port

// it's done in non-blocking way, so if context is cancelled we exit correctly

// get packets from event port

// it's done in non-blocking way, so if context is cancelled we exit correctly

// handleGrantUnicast handles SIGNALLING packet that grants parts of unicast transmission
func (c *Client) handleGrantUnicast(tlv *ptp.GrantUnicastTransmissionTLV) error {
	_ = "STUB: not implemented"
	return nil
}

// we received response, no need to request more grants for Announce

// ask for sync messages

// ask for delay_resp messages

// handleCancelUnicast handles SIGNALLING packet that marks end of unicast transmission
func (c *Client) handleCancelUnicast(tlv *ptp.CancelUnicastTransmissionTLV) error {
	_ = "STUB: not implemented"
	return nil
}

// real client should have answered to all CANCEL messages, but we won't

// handleAnnounce handles ANNOUNCE packet and records UTC offset from it's data
func (c *Client) handleAnnounce(b *ptp.Announce) error { _ = "STUB: not implemented"; return nil }

// handleSync handles SYNC packet and adds send timestamp to measurements
func (c *Client) handleSync(b *ptp.SyncDelayReq, ts time.Time) error {
	_ = "STUB: not implemented"
	return nil
}

// handleDelay handles DELAY packet and adds ReceiveTimestamp to measurements
func (c *Client) handleDelay(b *ptp.DelayResp) error { _ = "STUB: not implemented"; return nil }

// store data in measurements

// do whatever needs to be done with current measurements

// handleFollowUp handles FOLLOW_UP packet and sends DELAY_REQ packet
func (c *Client) handleFollowUp(b *ptp.FollowUp) error { _ = "STUB: not implemented"; return nil }

// ask for delay

// dispatch handler based on msg type
func (c *Client) handleMsg(msg *inPacket) error { _ = "STUB: not implemented"; return nil }

// dedicated function just for logging state changes
func (c *Client) setState(s state) { _ = "STUB: not implemented"; return }

// couple of helpers to log nice lines about happening communication
func (c *Client) logSent(t ptp.MessageType, msg string, v ...interface{}) {
	_ = "STUB: not implemented"
	return
}

func (c *Client) logReceive(t ptp.MessageType, msg string, v ...interface{}) {
	_ = "STUB: not implemented"
	return
}

// Run is the main function, it makes client talk to server provided in config
func (c *Client) Run() error { _ = "STUB: not implemented"; return nil }

// runInternal allows us to skip setup for unittests
func (c *Client) runInternal(skipSetup bool) error { _ = "STUB: not implemented"; return nil }

// Close connections
func (c *Client) Close() { _ = "STUB: not implemented"; return }
