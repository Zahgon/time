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

package phc

import (
	"time"

	"github.com/facebook/time/phc/unix" // a temporary shim for "golang.org/x/sys/unix" until v0.27.0 is cut
)

// DefaultMaxClockFreqPPB value came from linuxptp project (clockadj.c)
const DefaultMaxClockFreqPPB = 500000.0

// TimeMethod is method we use to get time
type TimeMethod string

// Methods we support to get time
const (
	MethodSyscallClockGettime                 TimeMethod = "syscall_clock_gettime"
	MethodIoctlSysOffsetExtended              TimeMethod = "ioctl_PTP_SYS_OFFSET_EXTENDED"
	MethodIoctlSysOffsetPrecise               TimeMethod = "ioctl_PTP_SYS_OFFSET_PRECISE"
	MethodIoctlSysOffsetExtendedRealTimeClock TimeMethod = "ioctl_PTP_SYS_OFFSET_EXTENDED_REALTIMECLOCK"
)

type (
	// PtpPeroutRequest is an alias
	PtpPeroutRequest = unix.PtpPeroutRequest
	// PtpExttsRequest is an alias
	PtpExttsRequest = unix.PtpExttsRequest
	// PtpExttsEvent is an alias
	PtpExttsEvent = unix.PtpExttsEvent
	// PtpClockTime is an alias
	PtpClockTime = unix.PtpClockTime
	// PtpClockCaps is an alias
	PtpClockCaps = unix.PtpClockCaps
)

// IfaceToPHCDevice returns path to PHC device associated with given network card iface
func IfaceToPHCDevice(iface string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// Time returns time we got from network card
func Time(iface string, method TimeMethod) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}
