//go:build !linux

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

// Timex is a simplified version for non-linux platforms.
// On Linux this is an alias for unix.Timex which has many more fields.
type Timex struct {
	Modes     uint32
	Freq      int64
	Tolerance int64
	Time      Timeval
}

// Linux-only constants that need stub values on Darwin
//
//nolint:revive
const (
	TIME_OK             = 0
	CLOCK_BOOTTIME      = 7
	CLOCK_MONOTONIC_RAW = 4
)

// FdToClockID is not supported on non-linux.
func FdToClockID(_ int) int32 {
	_ = "STUB: not implemented"

	// ClockAdjtime is not supported on non-linux.
	return 0
}

func ClockAdjtime(_ int32, _ *Timex) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// Adjtimex is not supported on non-linux.
func Adjtimex(_ *Timex) (int, error) { _ = "STUB: not implemented"; return 0, nil }

// ClockSettime is not supported on non-linux.
func ClockSettime(_ int32, _ *Timespec) error { _ = "STUB: not implemented"; return nil }

// IoctlPtpSysOffsetExtendedClock is not supported on non-linux.
func IoctlPtpSysOffsetExtendedClock(_ int, _ uint32, _ uint) (*PtpSysOffsetExtended, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// IoctlPtpSysOffsetPrecise is not supported on non-linux.
func IoctlPtpSysOffsetPrecise(_ int) (*PtpSysOffsetPrecise, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// IoctlPtpClockGetcaps is not supported on non-linux.
func IoctlPtpClockGetcaps(_ int) (*PtpClockCaps, error) { _ = "STUB: not implemented"; return nil, nil }

// IoctlPtpPinSetfunc is not supported on non-linux.
func IoctlPtpPinSetfunc(_ int, _ *PtpPinDesc) error { _ = "STUB: not implemented"; return nil }

// IoctlPtpPeroutRequest is not supported on non-linux.
func IoctlPtpPeroutRequest(_ int, _ *PtpPeroutRequest) error { _ = "STUB: not implemented"; return nil }

// IoctlPtpExttsRequest is not supported on non-linux.
func IoctlPtpExttsRequest(_ int, _ *PtpExttsRequest) error { _ = "STUB: not implemented"; return nil }

// IoctlGetEthtoolTsInfo is not supported on non-linux.
func IoctlGetEthtoolTsInfo(_ int, _ string) (*EthtoolTsInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// IoctlGetHwTstamp is not supported on non-linux.
func IoctlGetHwTstamp(_ int, _ string) (*HwTstampConfig, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// IoctlPtpPinGetfunc is not supported on non-linux.
func IoctlPtpPinGetfunc(_ int, _ uint) (*PtpPinDesc, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
