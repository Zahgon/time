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

	"github.com/facebook/time/phc/unix" // a temporary shim for "golang.org/x/sys/unix" until v0.27.0 is cut
)

const (
	// ExtendedNumProbes is the number of samples we request for IoctlPtpSysOffsetExtended
	ExtendedNumProbes = 9
)

// PTPSysOffsetExtended wraps unix.PtpSysOffsetExtended to add methods
type PTPSysOffsetExtended unix.PtpSysOffsetExtended

// PTPSysOffsetPrecise wraps unix.PtpSysOffsetPrecise to add methods
type PTPSysOffsetPrecise unix.PtpSysOffsetPrecise

// SysoffResult is a result of PHC time measurement with related data
type SysoffResult struct {
	Offset     time.Duration
	Delay      time.Duration
	SysTime    time.Time
	SysClockID int
	PHCTime    time.Time
}

// based on sysoff_estimate from ptp4l sysoff.c
func sysoffFromExtendedTS(extendedTS [3]PtpClockTime) SysoffResult {
	_ = "STUB: not implemented"
	return *new(SysoffResult)
}

// SysoffFromPrecise returns SysoffResult from *PTPSysOffsetPrecise . Code based on sysoff_precise from ptp4l sysoff.c
func SysoffFromPrecise(pre *PTPSysOffsetPrecise) SysoffResult {
	_ = "STUB: not implemented"
	return *new(SysoffResult)
}

// They are measured at the same time

// SysoffEstimateBasic logic based on calculate_offset from ptp4l phc_ctl.c
func SysoffEstimateBasic(ts1, rt, ts2 time.Time) SysoffResult {
	_ = "STUB: not implemented"
	return *new(SysoffResult)
}

// BestSample finds a sample which took the least time to be read;
// the logic is loosely based on sysoff_estimate from ptp4l sysoff.c
func (extended *PTPSysOffsetExtended) BestSample() SysoffResult {
	_ = "STUB: not implemented"
	return *new(SysoffResult)
}

// TimeAndOffsetFromDevice returns time we got from phc device + offset
func TimeAndOffsetFromDevice(device string, method TimeMethod) (SysoffResult, error) {
	_ = "STUB: not implemented"
	return *new(SysoffResult), nil
}

// generics in standard library can't come soon enough...
func abs(value time.Duration) time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// Sub returns the estimated difference between two PHC SYS_OFFSET_EXTENDED readings
func (extended *PTPSysOffsetExtended) Sub(a *PTPSysOffsetExtended) (time.Duration, error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}

// Sub returns the estimated difference between two PHC SYS_OFFSET_PRECISE readings
func (precise *PTPSysOffsetPrecise) Sub(a *PTPSysOffsetPrecise) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// offsetBetweenExtendedReadings returns estimated difference between two PHC SYS_OFFSET_EXTENDED readings
func offsetBetweenExtendedReadings(extendedA, extendedB *PTPSysOffsetExtended) (time.Duration, error) {
	_ = "STUB: not implemented"
	// SYS_OFFSET_EXTENDED can provide different system clock, we can compare samples with same system clock id
	return *new(time.Duration), nil
}

// we expect both probes to have same number of measures

// calculate sys time midpoint from both samples

// offset between sys time midpoints

// compensate difference between PHC time by difference in system time

// look for smallest difference between system time midpoints

// offsetBetweenPreciseReadings returns estimated difference between two PHC SYS_OFFSET_PRECISE readings
func offsetBetweenPreciseReadings(preciseA, preciseB *PTPSysOffsetPrecise) time.Duration {
	_ = "STUB: not implemented"
	// calculate sys time midpoint from both samples
	return *new(time.Duration)
}

// offset between sys time midpoints

// compensate difference between PHC time by difference in system time

// OffsetBetweenDevices returns estimated difference between two PHC devices
func OffsetBetweenDevices(deviceA, deviceB *os.File) (time.Duration, error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}
