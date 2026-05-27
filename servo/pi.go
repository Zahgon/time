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

package servo

import (
	"container/ring"
	"time"
)

const (
	// kp and ki scale for high offset range - more aggressive servo
	kpScale = 0.7
	kiScale = 0.3

	// kp and ki scale for low offset range - less aggressive servo
	kpScaleLow = 0.07
	kiScaleLow = 0.03

	maxKpNormMax = 1.0
	maxKiNormMax = 2.0

	freqEstMargin = 0.001

	defaultOffsetRange = 100
)

type filterState uint8

const (
	filterNoSpike filterState = iota
	filterSpike
	filterReset
)

// PiServoCfg is an integral servo config
type PiServoCfg struct {
	PiKp         float64
	PiKi         float64
	PiKpScale    float64
	PiKpExponent float64
	PiKpNormMax  float64
	PiKiScale    float64
	PiKiExponent float64
	PiKiNormMax  float64
}

// PiServoFilterCfg is a filter configuration
type PiServoFilterCfg struct {
	minOffsetLocked   int64   // The minimum offset value to treat servo is locked
	maxFreqChange     int64   // The amount of ppb the oscillator can drift per 1s
	maxSkipCount      int     // The amount of samples to skip via filter
	maxOffsetInit     int64   // The initial value above which sample is treated as outlier
	offsetRange       int64   // The range of values within which we consider the sample as valid
	offsetStdevFactor float64 // Standard deviation factor for offset stddev calculations
	freqStdevFactor   float64 // Standard deviation factor for frequency stddev calculations
	ringSize          int     // The amount of samples we have to collect to activate filter
}

// PiServoFilterSample is a structure of offset and frequency
type PiServoFilterSample struct {
	offset int64
	freq   float64
}

// PiServoFilter is a filter state structure
type PiServoFilter struct {
	offsetStdev        int64
	offsetSigmaSq      int64
	offsetMean         int64
	lastOffset         int64
	freqStdev          float64
	freqSigmaSq        float64
	freqMean           float64
	skippedCount       int
	offsetSamples      *ring.Ring
	offsetSamplesCount int
	freqSamples        *ring.Ring
	freqSamplesCount   int
	cfg                *PiServoFilterCfg
}

// PiServo is an integral servo
type PiServo struct {
	Servo
	offset             [2]int64
	local              [2]uint64
	drift              float64
	kp                 float64
	ki                 float64
	lastFreq           float64
	syncInterval       float64
	count              int
	lastCorrectionTime time.Time
	filter             *PiServoFilter
	/* configuration: */
	cfg *PiServoCfg
}

// SetLastFreq function to set last freq
func (s *PiServo) SetLastFreq(freq float64) {
	_ = "STUB: not implemented"

	// InitLastFreq function to reset last freq and drift
	return
}

func (s *PiServo) InitLastFreq(freq float64) { _ = "STUB: not implemented"; return }

// SetMaxFreq is to adjust frequency range supported by PHC
func (s *PiServo) SetMaxFreq(freq float64) {
	_ = "STUB: not implemented"

	// UnsetFirstUpdate function to unset first update flag
	return
}

func (s *PiServo) UnsetFirstUpdate() { _ = "STUB: not implemented"; return }

// GetMaxFreq gets current configured max frequency
func (s *PiServo) GetMaxFreq() float64 {
	_ = "STUB: not implemented"

	// IsStable is used to check if the offset measurement is stable or not
	return 0
}

func (s *PiServo) IsStable(offset int64) bool { _ = "STUB: not implemented"; return false }

// IsSpike function to check if offset is considered as spike
func (s *PiServo) IsSpike(offset int64) bool { _ = "STUB: not implemented"; return false }

// it's safe because fState can only be filterNoSpike without filter

// if there were too many outstanding offsets, reset the filter and the servo

// it's safe because fState can only be filterNoSpike without filter

// Sample function to calculate frequency based on the offset
func (s *PiServo) Sample(offset int64, localTs uint64) (float64, State) {
	_ = "STUB: not implemented"
	return 0, *new(State)
}

/* Adjust drift by the measured frequency offset. */

/*
 * reset the clock servo when offset is greater than the max
 * offset value. Note that the clock jump will be performed in
 * step 1, so it is not necessary to have clock jump
 * immediately. This allows re-calculating drift as in initial
 * clock startup.
 */

func (s *PiServo) resyncInterval() { _ = "STUB: not implemented"; return }

// SyncInterval inform a clock servo about the master's sync interval in seconds
func (s *PiServo) SyncInterval(interval float64) { _ = "STUB: not implemented"; return }

// GetState returns current state of PiServo
func (s *PiServo) GetState() State { _ = "STUB: not implemented"; return *new(State) }

// IsStable is used to check if the offset measurement is stable or not
func (f *PiServoFilter) IsStable(offset int64) bool { _ = "STUB: not implemented"; return false }

// isSpike is used to check whether supplied offset is spike or not
func (f *PiServoFilter) isSpike(offset int64, lastCorrection time.Time) filterState {
	_ = "STUB: not implemented"
	return *new(filterState)
}

// offset can be negative, we have to check absolute value

func inRange(value, minimum, maximum int64) bool { _ = "STUB: not implemented"; return false }

// Sample to add a sample to filter and recalculate value
func (f *PiServoFilter) Sample(s *PiServoFilterSample) { _ = "STUB: not implemented"; return }

/*
 * Mean frequency is heavily affected by the values used to compensate for offsets in case of
 * recovering after holdover state. If we have to go to holdover again while recovering from
 * previous holdover, we may apply bad frequency which will cause PHC going off pretty fast.
 * Let's calculate mean frequency only when we are sure that PHC is running more or less stable.
 */

// this means that ring buffer is fully filled

// the ring wasn't full yet

// we have to calculate mean frequency here for the first time

// Unlock resets and unlocks the servo
func (s *PiServo) Unlock() { _ = "STUB: not implemented"; return }

// Reset - cleanup and restart filter
func (f *PiServoFilter) Reset() { _ = "STUB: not implemented"; return }

// Does not reset freqMean (mean frequency). It's either good enough from previous iteration
// or it's last used mean frequency read during restart

// MeanFreq to return best calculated frequency
func (f *PiServoFilter) MeanFreq() float64 {
	_ = "STUB: not implemented"

	// MeanFreq to return best calculated frequency from filter
	return 0
}

func (s *PiServo) MeanFreq() float64 { _ = "STUB: not implemented"; return 0 }

// NewPiServo to create servo structure
func NewPiServo(s Servo, cfg *PiServoCfg, freq float64) *PiServo {
	_ = "STUB: not implemented"
	return nil
}

// NewPiServoFilter to create new filter instance
func NewPiServoFilter(s *PiServo, cfg *PiServoFilterCfg) *PiServoFilter {
	_ = "STUB: not implemented"
	return nil
}

func (cfg *PiServoCfg) makePiFast() { _ = "STUB: not implemented"; return }

func (cfg *PiServoCfg) makePiSlow() { _ = "STUB: not implemented"; return }

// DefaultPiServoCfg to create default pi servo config
func DefaultPiServoCfg() *PiServoCfg { _ = "STUB: not implemented"; return nil }

// DefaultPiServoFilterCfg to create a default pi servo filter config
func DefaultPiServoFilterCfg() *PiServoFilterCfg { _ = "STUB: not implemented"; return nil }

// the range of the offset values that are considered "normal"
