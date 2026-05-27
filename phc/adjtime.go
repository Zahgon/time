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
)

// errorClockState is an error type returned in a situation when the clock is found in bad state
type errorClockState struct {
	path string
	st   int
}

// Error implements the error interface
func (e *errorClockState) Error() string { _ = "STUB: not implemented"; return "" }

// freqPPBFromDevice reads PHC device frequency in PPB
func freqPPBFromDevice(dev *Device) (freqPPB float64, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// clockAdjFreq adjusts PHC clock frequency in PPB
func clockAdjFreq(dev *Device, freqPPB float64) error { _ = "STUB: not implemented"; return nil }

// clockStep steps PHC clock by given step
func clockStep(dev *Device, step time.Duration) error { _ = "STUB: not implemented"; return nil }

func clockSetTime(dev *Device, t time.Time) error { _ = "STUB: not implemented"; return nil }
