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

package shm

import (
	"time"
)

// SHMKEY is a key of the first NTPD SHM segment
// http://doc.ntp.org/current-stable/drivers/driver28.html
const SHMKEY = 0x4e545030

// IPCCREAT create if key is nonexistent
// https://man7.org/linux/man-pages/man0/sys_ipc.h.0p.html
const IPCCREAT = 00001000

// NTPSHMSize is a size of NTPSHM struct
const NTPSHMSize = 96

// NTPSHM Declaration of the SHM segment from ntp (ntpd/refclock_shm.c)
type NTPSHM struct {
	Mode                 int32
	Count                int32
	ClockTimeStampSec    int64
	ClockTimeStampUSec   int32
	ReceiveTimeStampSec  int64
	ReceiveTimeStampUSec int32
	Leap                 int32
	Precision            int32
	Nsamples             int32
	Valid                int32
	ClockTimeStampNSec   int32
	ReceiveTimeStampNSec int32
	Dummy                [8]int32
}

// Create a segment in SHM and return the ID
func Create() (uintptr, error) { _ = "STUB: not implemented"; return 0, nil }

//nolint:staticcheck

func ptrToBytes(shmptr uintptr) []byte {
	_ = "STUB: not implemented"
	// Runtime representation of a slice in Go
	return nil
}

func ptrToNTPSHM(shmptr uintptr) (*NTPSHM, error) { _ = "STUB: not implemented"; return nil, nil }

// ReadID reads SHM segment by ID
func ReadID(id uintptr) (*NTPSHM, error) { _ = "STUB: not implemented"; return nil, nil }

//nolint:staticcheck

// Read SHM segment
func Read() (*NTPSHM, error) { _ = "STUB: not implemented"; return nil, nil }

//nolint:staticcheck

// Time returns time from SHM
func Time() (time.Time, error) { _ = "STUB: not implemented"; return *new(time.Time), nil }

// ClockTimeStamp returns the clock time
func (n *NTPSHM) ClockTimeStamp() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// ReceiveTimeStamp returns the receive time
func (n *NTPSHM) ReceiveTimeStamp() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }
