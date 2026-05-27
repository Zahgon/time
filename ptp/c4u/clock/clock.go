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

package clock

import (
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
)

const (
	// ClockClassLock is a class representing locked state
	ClockClassLock ptp.ClockClass = ptp.ClockClass6
	// ClockClassHoldover is a class representing holdover state
	ClockClassHoldover ptp.ClockClass = ptp.ClockClass7
	// ClockClassCalibrating is a class representing calibrating state
	ClockClassCalibrating ptp.ClockClass = ptp.ClockClass13
	// ClockClassUncalibrated is a class representing uncalibrated state
	ClockClassUncalibrated ptp.ClockClass = ptp.ClockClass52
)

// DataPoint representing a sample of data used in clock class/accuracy calculations
type DataPoint struct {
	PHCOffset            time.Duration
	OscillatorOffset     time.Duration
	OscillatorClockClass ptp.ClockClass
}

// RingBuffer is a ring buffer of ClockQuality data
type RingBuffer struct {
	data  []*DataPoint
	index int
	size  int
}

// NewRingBuffer creates new RingBuffer of a defined size
func NewRingBuffer(size int) *RingBuffer { _ = "STUB: not implemented"; return nil }

// Write new element to a ring buffer
func (rb *RingBuffer) Write(c *DataPoint) { _ = "STUB: not implemented"; return }

// Data from the ring buffer
func (rb *RingBuffer) Data() []*DataPoint {
	_ = "STUB: not implemented"

	// Worst finding worst case clock quality from supplied data points
	return nil
}

func Worst(points []*DataPoint, accuracyExpr, classExpr string) (*ptp.ClockQuality, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Run the data point collection
func Run() (*DataPoint, error) { _ = "STUB: not implemented"; return nil, nil }
