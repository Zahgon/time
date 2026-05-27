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

package linearizability

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
	"github.com/facebook/time/timestamp"

	log "github.com/sirupsen/logrus"
	"golang.org/x/sys/unix"
)

// ErrGrantDenied is used when GM denied us new grant (server is drained),
// hence we can't proceed with the test
var ErrGrantDenied = errors.New("server denied us grant")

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

// reqUnicast is a helper to build ptp.RequestUnicastTransmission
func reqUnicast(clockID ptp.ClockIdentity, port uint16, duration time.Duration, what ptp.MessageType) *ptp.Signaling {
	_ = "STUB: not implemented"
	return nil
}

// will be populated on sending

// seconds

// reqDelay is a helper to build ptp.SyncDelayReq
func reqDelay(clockID ptp.ClockIdentity, port uint16, proto PTPImplementation) *ptp.SyncDelayReq {
	_ = "STUB: not implemented"
	return nil
}

// will be populated on sending
//#nosec G115

type state int

const (
	stateInit = iota
	stateInProgress
	stateDone
)

type PTPImplementation int

const (
	IEEE1588 = iota
	SPTP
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

// PTPTestResult is what we get after the test run
type PTPTestResult struct {
	Server      string
	RXTimestamp time.Time
	TXTimestamp time.Time
	Error       error
}

// Target returns value of server
func (tr PTPTestResult) Target() string {
	_ = "STUB: not implemented"

	// Delta is a difference between receiver's RX timestamp and our TX timestamp
	return ""
}

func (tr PTPTestResult) Delta() time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// Good check if the test passed
func (tr PTPTestResult) Good() (bool, error) { _ = "STUB: not implemented"; return false, nil }

// compare stored TX and RX from DelayResp, RX should be after TX

// Explain provides plain text explanation of linearizability test result
func (tr PTPTestResult) Explain() string { _ = "STUB: not implemented"; return "" }

// Err returns an error value of the PTPTestResult
func (tr PTPTestResult) Err() error {
	_ = "STUB: not implemented"

	// PTPTestConfig is a configuration for Tester
	return nil
}

type PTPTestConfig struct {
	Timeout   time.Duration
	Server    string
	Interface string
}

// Target sets the server to test
func (p *PTPTestConfig) Target(server string) {
	_ = "STUB: not implemented"

	// PTPTester is basically a half of PTP unicast client
	return
}

type PTPTester struct {
	clockID         ptp.ClockIdentity
	cfg             *PTPTestConfig
	sequence        uint16
	eConn           UDPConnWithTS
	gConn           UDPConn
	eventAddr       *net.UDPAddr
	generalAddr     *net.UDPAddr
	listenerRunning bool

	// port we send/receive event msgs on
	localEventPort uint16
	// chan for received packets regardless of port
	inChan chan *inPacket
	// measurement result
	result *PTPTestResult
	// state enum
	state state
	// per sequence
	sendTS map[uint16]time.Time
	// Implementation of the PTP protocol to use (IEEE1588 or SPTP)
	proto PTPImplementation
}

// NewPTPTester initializes a Tester
func NewPTPTester(server string, iface string, protocol PTPImplementation) (*PTPTester, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Close the connection
func (lt *PTPTester) Close() error { _ = "STUB: not implemented"; return nil }

// dedicated function just for logging state changes
func (lt *PTPTester) setState(s state) { _ = "STUB: not implemented"; return }

func (lt *PTPTester) init(ifaceStr, destination string) error {
	// get iface data and clock ID
	iface, err := net.InterfaceByName(ifaceStr)
	if err != nil {
		return err
	}

	cid, err := ptp.NewClockIdentity(iface.HardwareAddr)
	if err != nil {
		return err
	}
	lt.clockID = cid

	// addresses
	// where to send to
	eventAddr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(destination, fmt.Sprintf("%d", ptp.PortEvent)))
	if err != nil {
		return err
	}
	lt.eventAddr = eventAddr
	generalAddr, err := net.ResolveUDPAddr("udp", net.JoinHostPort(destination, fmt.Sprintf("%d", ptp.PortGeneral)))
	if err != nil {
		return err
	}
	lt.generalAddr = generalAddr
	// bind
	gConn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("::"), Port: 0})
	if err != nil {
		return err
	}
	lt.gConn = gConn
	eConn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("::"), Port: 0})
	if err != nil {
		return err
	}
	lt.eConn = &udpConnTS{eConn}
	local := eConn.LocalAddr()
	lt.localEventPort = uint16(local.(*net.UDPAddr).Port)
	log.Debugf("listening on %v", local)

	// get FD of the connection. Can be optimized by doing this when connection is created
	connFd, err := timestamp.ConnFd(eConn)
	if err != nil {
		return err
	}

	// we need to enable HW or SW timestamps on event port
	if err := timestamp.EnableHWTimestamps(connFd, iface); err != nil {
		return fmt.Errorf("failed to enable hardware timestamps on port %d: %w", lt.localEventPort, err)
	}

	// set it to blocking mode, otherwise recvmsg will just return with nothing most of the time
	if err := unix.SetNonblock(connFd, false); err != nil {
		return fmt.Errorf("failed to set event socket to blocking: %w", err)
	}
	return nil
}

func (lt *PTPTester) sendEventMsg(p ptp.Packet) (uint16, time.Time, error) {
	_ = "STUB: not implemented"
	return 0, *new(time.Time), nil
}

// send packet

func (lt *PTPTester) sendGeneralMsg(p ptp.Packet) (uint16, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// send packet

func (lt *PTPTester) sendDelay() error {
	_ = "STUB: not implemented"
	// form DelayReq, set OriginTimestamp to PHC time
	return nil
}

// send DelayReq, store TX ts

func (lt *PTPTester) handleMsg(msg *inPacket) error { _ = "STUB: not implemented"; return nil }

// runListener starts incoming packet listener.
// It's meant to be run in a goroutine before issuing calls to RunTest.
func (lt *PTPTester) runListener(ctx context.Context) { _ = "STUB: not implemented"; return }

// it's done in non-blocking way, so if context is cancelled we exit correctly

// runSingleTest performs one Tester run and will exit on completion.
// The run consists of:
// * sending the Unicast DelayResponse subscription on the receiver if using IEEE 1588 and not already subscribed
// * sending one DelayRequest
// * receiving one DelayResponse
// The result of the test will be stored in the lt.result variable, unless error was returned.
func (lt *PTPTester) runSingleTest(ctx context.Context, subDuration time.Duration) error {
	_ = "STUB: not implemented"
	return nil
}

// reset the result

// request subscription for IEEE 1588

// we will send delay req on receipt of the grant

// just send the delay req assuming we have a subscription

func simplifyIPv6(ipStr string) string { _ = "STUB: not implemented"; return "" }

// RunTest performs one Tester run and will exit on completion.
// The result of the test will be returned, including any error arising during the test.
func (lt *PTPTester) RunTest(ctx context.Context) TestResult {
	_ = "STUB: not implemented"
	return *new(TestResult)
}

// re-run with subscription request for IEEE 1588

func (lt *PTPTester) processTimestamp(sequenceID uint16, rxTimestamp time.Time) error {
	_ = "STUB: not implemented"
	return nil
}
