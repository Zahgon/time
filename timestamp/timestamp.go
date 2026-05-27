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

package timestamp

// Here we have basic HW and SW timestamping support

import (
	"net"
	"net/netip"
	"time"

	"golang.org/x/sys/unix"
)

const (
	// ControlSizeBytes is a socket control message containing TX/RX timestamp
	// If the read fails we may endup with multiple timestamps in the buffer
	// which is best to read right away
	ControlSizeBytes = 128
	// PayloadSizeBytes is a size of maximum ptp packet which is usually up to 66 bytes
	PayloadSizeBytes = 128
	// look only for X sequential TS
	defaultTXTS = 100
	// SizeofSeqID is the size of the sequence ID field in bytes
	SizeofSeqID = 0x4 // 4 bytes
)

// Timestamp is a type of timestamp
type Timestamp int

const (
	// SW is a software timestamp
	SW Timestamp = iota
	// SWRX is a software RX timestamp
	SWRX
	// HW is a hardware timestamp
	HW
	// HWRX is a hardware RX timestamp
	HWRX
)

// Unsupported is a string for unsupported timestamp
const Unsupported = "Unsupported"

// timestampToString is a map from Timestamp to string
var timestampToString = map[Timestamp]string{
	SW:   "software",
	SWRX: "software_rx",
	HW:   "hardware",
	HWRX: "hardware_rx",
}

// MarshalText timestamp to byte slice
func (t Timestamp) MarshalText() ([]byte, error) { _ = "STUB: not implemented"; return nil, nil }

// String timestamp to string
func (t Timestamp) String() string { _ = "STUB: not implemented"; return "" }

// timestampFromString returns channel from string
func timestampFromString(value string) (*Timestamp, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// UnmarshalText timestamp from byte slice
func (t *Timestamp) UnmarshalText(value []byte) error { _ = "STUB: not implemented"; return nil }

// Set timestamp from string
func (t *Timestamp) Set(value string) error { _ = "STUB: not implemented"; return nil }

// Type is required by the cobra.Value interface
func (t *Timestamp) Type() string {
	_ = "STUB: not implemented"

	// AttemptsTXTS is the configured amount of attempts to read TX timestamp
	return ""
}

var AttemptsTXTS = defaultTXTS

// TimeoutTXTS is the configured timeout to read TX timestamp
var TimeoutTXTS = time.Millisecond

// ConnFd returns file descriptor of a connection
func ConnFd(conn *net.UDPConn) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// ReadPacketWithRXTimestamp returns byte packet and HW RX timestamp
func ReadPacketWithRXTimestamp(connFd int) ([]byte, unix.Sockaddr, time.Time, error) {
	_ = "STUB: not implemented"
	// Accessing hw timestamp
	return nil, *new(unix.Sockaddr), *new(time.Time), nil
}

// ReadPacketWithRXTimestampBuf writes byte packet into provide buffer buf, and returns number of bytes copied to the buffer, client ip and HW RX timestamp.
// oob buffer can be reaused after ReadPacketWithRXTimestampBuf call.
func ReadPacketWithRXTimestampBuf(connFd int, buf, oob []byte) (int, unix.Sockaddr, time.Time, error) {
	_ = "STUB: not implemented"
	return 0, *new(unix.Sockaddr), *new(time.Time), nil
}

// ReadPacketWithCMsgBuf writes byte packet into provided packet and cmsg buffer, and returns number of bytes copied to the buffers
func ReadPacketWithCMsgBuf(connFd int, buf, oob []byte) (int, int, unix.Sockaddr, error) {
	_ = "STUB: not implemented"
	return 0, 0, *new(unix.Sockaddr), nil
}

// ReadRXTimestamp returns HW timestamp from CMSG buffer
func ReadRXTimestamp(oob []byte, boob int) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// ReadSocketDrops returns number of dropped packets from CMSG buffer
func ReadSocketDrops(oob []byte, boob int) uint32 { _ = "STUB: not implemented"; return 0 }

// IPToSockaddr converts IP + port into a socket address
// Somewhat copy from https://github.com/golang/go/blob/16cd770e0668a410a511680b2ac1412e554bd27b/src/net/ipsock_posix.go#L145
func IPToSockaddr(ip net.IP, port int) unix.Sockaddr {
	_ = "STUB: not implemented"
	return *new(unix.Sockaddr)
}

// AddrToSockaddr converts netip.Addr + port into a socket address
func AddrToSockaddr(ip netip.Addr, port int) unix.Sockaddr {
	_ = "STUB: not implemented"
	return *new(unix.Sockaddr)
}

// SockaddrToIP converts socket address to an IP
// Somewhat copy from https://github.com/golang/go/blob/658b5e66ecbc41a49e6fb5aa63c5d9c804cf305f/src/net/udpsock_posix.go#L15
func SockaddrToIP(sa unix.Sockaddr) net.IP { _ = "STUB: not implemented"; return *new(net.IP) }

// SockaddrToAddr converts socket address to a netip.Addr
// Somewhat copy from https://github.com/golang/go/blob/658b5e66ecbc41a49e6fb5aa63c5d9c804cf305f/src/net/udpsock_posix.go#L15
func SockaddrToAddr(sa unix.Sockaddr) netip.Addr {
	_ = "STUB: not implemented"
	return *new(netip.Addr)
}

// SockaddrToPort converts socket address to an IP
// Somewhat copy from https://github.com/golang/go/blob/658b5e66ecbc41a49e6fb5aa63c5d9c804cf305f/src/net/udpsock_posix.go#L15
func SockaddrToPort(sa unix.Sockaddr) int { _ = "STUB: not implemented"; return 0 }

// NewSockaddrWithPort creates a new socket address with the same IP and new port
func NewSockaddrWithPort(sa unix.Sockaddr, port int) unix.Sockaddr {
	_ = "STUB: not implemented"
	return *new(unix.Sockaddr)
}

// JoinMulticast joins a multicast group on the given connection.
// It supports both IPv4 and IPv6 multicast addresses.
func JoinMulticast(connFd int, iface *net.Interface, multicastAddr net.IP) error {
	_ = "STUB: not implemented"
	// linux kernel stores ifindex as int32 and interface index can't be negative
	return nil
}

// IPv4 multicast - use IPMreqn for reliable interface binding

// IPv6 multicast
