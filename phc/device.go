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
	"os"
	"time"
	// a temporary shim for "golang.org/x/sys/unix" until v0.27.0 is cut
)

// isClockMonoRawSupported is a global variable to keep information whether clockid is supported in PTPSysOffsetExtended
var isClockMonoRawSupported = true

// Device represents a PHC device
type Device os.File

// FromFile returns a *Device corresponding to an *os.File
func FromFile(file *os.File) *Device { _ = "STUB: not implemented"; return nil }

// File returns the underlying *os.File
func (dev *Device) File() *os.File { _ = "STUB: not implemented"; return nil }

// Fd returns the underlying file descriptor
func (dev *Device) Fd() uintptr { _ = "STUB: not implemented"; return 0 }

// ClockID derives the clock ID from the file descriptor number -
// see clock_gettime(3), FD_TO_CLOCKID macros
func (dev *Device) ClockID() int32 { _ = "STUB: not implemented"; return 0 }

// Time returns time from the PTP device using the clock_gettime syscall
func (dev *Device) Time() (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

// ReadSysoffExtended reads the precise time from the PHC along with SYS time to measure the call delay.
// The nsamples parameter is set to ExtendedNumProbes.
func (dev *Device) ReadSysoffExtended() (*PTPSysOffsetExtended, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ReadSysoffExtended1 reads the precise time from the PHC along with MONOTONIC_RAW SYS time to measure the call delay.
// The samples parameter is set to 1.
func (dev *Device) ReadSysoffExtended1() (*PTPSysOffsetExtended, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ReadSysoffExtendedRealTimeClock1 reads the precise time from the PHC along with REAL_TIME_CLOCK SYS time to measure the call delay.
// The samples parameter is set to 1.
func (dev *Device) ReadSysoffExtendedRealTimeClock1() (*PTPSysOffsetExtended, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ReadSysoffPrecise reads the precise time from the PHC along with SYS time to measure the call delay.
func (dev *Device) ReadSysoffPrecise() (*PTPSysOffsetPrecise, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (dev *Device) readSysoffExtended(samples uint) (*PTPSysOffsetExtended, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (dev *Device) readSysoffExtendedClockID(samples uint, clockid uint32) (*PTPSysOffsetExtended, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (dev *Device) readSysoffPrecise() (*PTPSysOffsetPrecise, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// readCaps reads PTP capabilities using ioctl
func (dev *Device) readCaps() (*PtpClockCaps, error) { _ = "STUB: not implemented"; return nil, nil }

// setPinFunc sets the function on a single PTP pin descriptor
func (dev *Device) setPinFunc(index uint, pf int, ch uint) error {
	_ = "STUB: not implemented"
	return nil
}

//#nosec G115
//#nosec G115
//#nosec G115

// MaxFreqAdjPPB reads max value for frequency adjustments (in PPB) from ptp device
func (dev *Device) MaxFreqAdjPPB() (maxFreq float64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func maxAdj(caps *PtpClockCaps) float64 { _ = "STUB: not implemented"; return 0 }

func (dev *Device) setPTPPerout(req *PtpPeroutRequest) error { _ = "STUB: not implemented"; return nil }

func (dev *Device) extTTSRequest(req *PtpExttsRequest) error { _ = "STUB: not implemented"; return nil }

// FreqPPB reads PHC device frequency in PPB (parts per billion)
func (dev *Device) FreqPPB() (freqPPB float64, err error) { _ = "STUB: not implemented"; return 0, nil }

// AdjFreq adjusts the PHC clock frequency in PPB
func (dev *Device) AdjFreq(freqPPB float64) error { _ = "STUB: not implemented"; return nil }

// Step steps the PHC clock by given duration
func (dev *Device) Step(step time.Duration) error { _ = "STUB: not implemented"; return nil }

// SetTime sets the time of the PHC clock
func (dev *Device) SetTime(t time.Time) error { _ = "STUB: not implemented"; return nil }

func (dev *Device) Read(buffer []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
