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

package unix

import (
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// Type aliases bridging to golang.org/x/sys/unix
type Cmsghdr = unix.Cmsghdr
type Errno = syscall.Errno
type Msghdr = unix.Msghdr
type PollFd = unix.PollFd
type Sockaddr = unix.Sockaddr
type SockaddrInet4 = unix.SockaddrInet4
type SockaddrInet6 = unix.SockaddrInet6
type Timespec = unix.Timespec
type Timeval = unix.Timeval
type Utsname = unix.Utsname

// PTP types

type PtpClockTime struct {
	Sec      int64
	Nsec     uint32
	Reserved uint32
}

type PtpClockCaps struct {
	Max_adj            int32 //nolint:revive
	N_alarm            int32 //nolint:revive
	N_ext_ts           int32 //nolint:revive
	N_per_out          int32 //nolint:revive
	Pps                int32
	N_pins             int32 //nolint:revive
	Cross_timestamping int32 //nolint:revive
	Adjust_phase       int32 //nolint:revive
	Max_phase_adj      int32 //nolint:revive
	Rsv                [11]int32
}

type PtpPinDesc struct {
	Name  [64]byte
	Index uint32
	Func  uint32
	Chan  uint32
	Rsv   [5]uint32
}

type PtpSysOffsetPrecise struct {
	Device   PtpClockTime
	Realtime PtpClockTime
	Monoraw  PtpClockTime
	Rsv      [4]uint32
}

type PtpSysOffsetExtended struct {
	Samples uint32
	ClockID uint32
	Rsv     [2]uint32
	Ts      [PTP_MAX_SAMPLES][3]PtpClockTime
}

type PtpPeroutRequest struct {
	StartOrPhase PtpClockTime
	Period       PtpClockTime
	Index        uint32
	Flags        uint32
	On           PtpClockTime
}

type PtpExttsEvent struct {
	T     PtpClockTime
	Index uint32
	Flags uint32
	Rsv   [2]uint32
}

type PtpExttsRequest struct {
	Index uint32
	Flags uint32
	Rsv   [2]uint32
}

// HwTstampConfig is used in SIOCGHWTSTAMP and SIOCSHWTSTAMP ioctls
type HwTstampConfig struct {
	Flags     int32 //nolint:revive
	Tx_type   int32 //nolint:revive
	Rx_filter int32 //nolint:revive
}

// EthtoolTsInfo is returned by ETHTOOL_GET_TS_INFO function of SIOCETHTOOL ioctl
type EthtoolTsInfo struct {
	Cmd             uint32
	So_timestamping uint32    //nolint:revive
	Phc_index       int32     //nolint:revive
	Tx_types        uint32    //nolint:revive
	Tx_reserved     [3]uint32 //nolint:revive
	Rx_filters      uint32    //nolint:revive
	Rx_reserved     [3]uint32 //nolint:revive
}

// Constants available on all platforms

//nolint:revive
const (
	PTP_PF_NONE = iota
	PTP_PF_EXTTS
	PTP_PF_PEROUT
	PTP_PF_PHYSYNC
)

//nolint:revive
const (
	PTP_MAX_SAMPLES    = 25
	PTP_ENABLE_FEATURE = 0x1
	PTP_RISING_EDGE    = 0x2
)

// Function wrappers bridging to golang.org/x/sys/unix

func ByteSliceToString(b []byte) string                 { _ = "STUB: not implemented"; return "" }
func ClockGettime(c int32, t *Timespec) error           { _ = "STUB: not implemented"; return nil }
func Close(fd int) (err error)                          { _ = "STUB: not implemented"; return nil }
func ErrnoName(e syscall.Errno) string                  { _ = "STUB: not implemented"; return "" }
func Poll(f []PollFd, t int) (int, error)               { _ = "STUB: not implemented"; return 0, nil }
func SetsockoptInt(a, b, c, d int) error                { _ = "STUB: not implemented"; return nil }
func Socket(domain, typ, proto int) (fd int, err error) { _ = "STUB: not implemented"; return 0, nil }
func Syscall(a, b, c, d uintptr) (uintptr, uintptr, Errno) {
	_ = "STUB: not implemented"
	return 0, 0, *new(Errno)
}
func TimeToTimespec(t time.Time) (Timespec, error) {
	_ = "STUB: not implemented"
	return *new(Timespec), nil
}
func Uname(s *Utsname) error           { _ = "STUB: not implemented"; return nil }
func NsecToTimeval(nsec int64) Timeval { _ = "STUB: not implemented"; return *new(Timeval) }
func SetsockoptTimeval(fd, level, opt int, tv *Timeval) error {
	_ = "STUB: not implemented"
	return nil
}

func Recvmsg(a int, b, c []byte, d int) (int, int, int, Sockaddr, error) {
	_ = "STUB: not implemented"
	return 0, 0, 0, *new(Sockaddr), nil
}

// Cross-platform constants from golang.org/x/sys/unix

const (
	AF_INET             = unix.AF_INET //nolint:revive
	EAGAIN              = unix.EAGAIN
	EINVAL              = unix.EINVAL
	ENOENT              = unix.ENOENT
	ENOTSUP             = unix.ENOTSUP
	IFNAMSIZ            = unix.IFNAMSIZ
	POLLERR             = unix.POLLERR
	POLLIN              = unix.POLLIN
	POLLPRI             = unix.POLLPRI
	SizeofPtr           = unix.SizeofPtr
	SizeofSockaddrInet4 = unix.SizeofSockaddrInet4
	SOCK_DGRAM          = unix.SOCK_DGRAM     //nolint:revive
	SOL_SOCKET          = unix.SOL_SOCKET     //nolint:revive
	SO_RCVTIMEO         = unix.SO_RCVTIMEO    //nolint:revive
	SO_TIMESTAMP        = unix.SO_TIMESTAMP   //nolint:revive
	CLOCK_REALTIME      = unix.CLOCK_REALTIME //nolint:revive
)
