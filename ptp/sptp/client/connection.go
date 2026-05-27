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
	"net"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/facebook/time/timestamp"
)

// UDPConnNoTS describes the functionality we expect from a UDP connection
type UDPConnNoTS interface {
	WriteTo(b []byte, addr unix.Sockaddr) (int, error)
	ReadPacketBuf(buf []byte) (int, netip.Addr, error)
	Close() error
}

// UDPConnWithTS describes the functionality we expect from a UDP connection that will allow us to read TX timestamps
type UDPConnWithTS interface {
	WriteToWithTS(b []byte, addr unix.Sockaddr, seq uint16) (time.Time, error)
	ReadPacketWithRXTimestampBuf(buf, oob []byte) (int, unix.Sockaddr, time.Time, error)
	Close() error
	ConnFd() int
}

// UDPConn is a wrapper around udp connection and a corresponding fd
type UDPConn struct {
	connFd int
}

// NewUDPConn initialises a new struct UDPConn
func NewUDPConn(address net.IP, port int) (*UDPConn, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// WriteTo writes bytes to addr via underlying UDPConn
func (c *UDPConn) WriteTo(b []byte, addr unix.Sockaddr) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// ReadPacketBuf reads bytes from underlying fd
func (c *UDPConn) ReadPacketBuf(buf []byte) (int, netip.Addr, error) {
	_ = "STUB: not implemented"
	return 0, *new(netip.Addr), nil
}

// Close closes underlying fd
func (c *UDPConn) Close() error { _ = "STUB: not implemented"; return nil }

// UDPConnTS is a wrapper around udp connection and a corresponding fd
type UDPConnTS struct {
	UDPConn

	l           sync.Mutex
	newerKernel bool
}

// NewUDPConnTS initialises a new struct UDPConnTS
func NewUDPConnTS(address net.IP, port int, ts timestamp.Timestamp, iface *net.Interface, dscpValue int) (*UDPConnTS, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// we need to enable HW or SW timestamps on event port

// assume kernel is recent enough to support SCM_TS_OPT_ID

// ConnFd returns the underlying file descriptor for the connection.
// This is useful for operations like joining multicast groups.
func (c *UDPConnTS) ConnFd() int {
	_ = "STUB: not implemented"

	// WriteToWithTS writes bytes to addr via underlying UDPConn. Uses the Sequence ID for
	// reliable matching of HW TX timestamps with socket control messages returned in the
	// socket error queue by the kernel (if supported by kernel)
	return 0
}

func (c *UDPConnTS) WriteToWithTS(b []byte, addr unix.Sockaddr, seq uint16) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

func (c *UDPConnTS) sendMsgSeqIDTS(b []byte, addr unix.Sockaddr, seq uint16) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

func (c *UDPConnTS) sendMsgTS(b []byte, addr unix.Sockaddr) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// ReadPacketWithRXTimestampBuf reads bytes and a timestamp from underlying fd
func (c *UDPConnTS) ReadPacketWithRXTimestampBuf(buf, oob []byte) (int, unix.Sockaddr, time.Time, error) {
	_ = "STUB: not implemented"
	return 0, *new(unix.Sockaddr), *new(time.Time), nil
}

func listenUDP(address net.IP, port int) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// create a UDP socket

// set the connection to blocking mode, otherwise recvmsg will just return with nothing most of the time

// bind the socket to the address + port
