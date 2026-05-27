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

package c4u

import (
	"time"

	"github.com/facebook/time/ptp/c4u/clock"
	"github.com/facebook/time/ptp/c4u/stats"
	ptp "github.com/facebook/time/ptp/protocol"
	"github.com/facebook/time/ptp/ptp4u/server"
)

// SdNotify notifies systemd about service successful start
func SdNotify() error {
	_ = "STUB: not implemented"
	// daemon.SdNotify returns one of the following:
	// (false, nil) - notification not supported (i.e. NOTIFY_SOCKET is unset)
	// (false, err) - notification supported, but failure happened (e.g. error connecting to NOTIFY_SOCKET or while sending data)
	// (true, nil) - notification supported, data has been sent
	return nil
}

// Config is a struct representing the config of the c4u
type Config struct {
	Apply               bool
	Path                string
	Pid                 string
	Sample              int
	AccuracyExpr        string
	ClassExpr           string
	LockBaseLine        ptp.ClockAccuracy
	CalibratingBaseLine ptp.ClockAccuracy
	HoldoverBaseLine    ptp.ClockAccuracy
}

var defaultConfig = &server.DynamicConfig{
	DrainInterval:  30 * time.Second,
	MaxSubDuration: 1 * time.Hour,
	MetricInterval: 1 * time.Minute,
	MinSubInterval: 1 * time.Second,
}

func evaluateClockQuality(config *Config, q *ptp.ClockQuality) *ptp.ClockQuality {
	_ = "STUB: not implemented"

	// If all data in ring buffer is nil we have to give up and pronounce
	// clock as uncalibrated with unknown accuracy
	return nil
}

// Some override logic to represent the situation better:
// * In locked/calibrating states we may fallback to nearly 0ns. Keep the baseline or worse
// * In holdover we don't know the offset. Let's fallback to Baseline or worse
// * In uncalibrated state we don't know the offset - let's say it

// Run config generation once
func Run(config *Config, rb *clock.RingBuffer, st stats.Stats) error {
	_ = "STUB: not implemented"
	return nil
}

// If DP is missing - assume the worst

// stats

// Evaluate and override if needed

// UTC data

// Keep going. UTC offset will be 0.
// Clock data needs to be updated anyway as higher priority

// set reload to 0
