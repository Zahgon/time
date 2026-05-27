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

package daemon

import (
	"context"
	"errors"
	"time"

	"github.com/facebook/time/fbclock"
	"github.com/facebook/time/fbclock/stats"

	"github.com/facebook/time/leapsectz"
	"github.com/facebook/time/ptp/linearizability"
)

const (
	utcOffsetOriginalS int32  = 10    // UTC-TAI offset was 10s before leap seconds started (1972)
	leapDurationS      uint64 = 62500 // 17.36 hours https://chrony-project.org/doc/4.6/chrony.conf.html
	monPrefix          string = "linearizability."
)

var errNotEnoughData = errors.New("not enough data points")
var errNoTestResults = errors.New("no test results")
var errNoPHC = errors.New("phc error")
var errCorrectness = errors.New("sanity checking data point error")

// defaultTargets is a list of targets if no available
var defaultTargets = []string{"::1", "::2", "::3"}

// DataPoint is what we store in DataPoint ring buffer
type DataPoint struct {
	// IngressTimeNS represents ingress time in NanoSeconds
	IngressTimeNS int64
	// MasterOffsetNS represents master offset in NanoSeconds
	MasterOffsetNS float64
	// PathDelayNS represents path delay in NanoSeconds
	PathDelayNS float64
	// FreqAdjustmentPPB represents freq adjustment in parts per billion
	FreqAdjustmentPPB float64
	// ClockAccuracyNS represents clock accurary in nanoseconds
	ClockAccuracyNS float64
	// ServoState represents the servo state from the PTP client
	ServoState int
}

// SanityCheck checks datapoint for correctness
func (d *DataPoint) SanityCheck() error { _ = "STUB: not implemented"; return nil }

// servo.StateLocked

// DataFetcher is the data fetcher interface
type DataFetcher interface {
	//function to gm data
	FetchGMs(cfg *Config) (targest []string, err error)
	//function to fetch stats
	FetchStats(cfg *Config) (*DataPoint, error)
}

// Daemon is a component of fbclock that
// runs continuously,
// talks to ptp4l,
// does the math
// and populates shared memory for client library to read from.
type Daemon struct {
	DataFetcher
	cfg   *Config
	state *daemonState
	stats stats.Server
	l     Logger

	// function to get PHC time from configured PHC device
	getPHCTime func() (time.Time, error)
	// getPHCAndSysTime returns PHC time, system time, system clock id, and the
	// PHC↔sys round-trip delay observed during the read (uncertainty bound).
	getPHCAndSysTime func() (time.Time, time.Time, uint32, time.Duration, error)
	// function to get PHC freq from configured PHC device
	getPHCFreqPPB func() (float64, error)
}

// minRingSize calculate how many DataPoint we need to have in a ring buffer
// in order to provide aggregate values over 1 minute
func minRingSize(configuredRingSize int, interval time.Duration) int {
	_ = "STUB: not implemented"
	return 0
}

type clockSmearing struct {
	smearingStartS uint64 // time (TAI) when smearing starts
	smearingEndS   uint64 // time (TAI) when smearing ends
	utcOffsetPreS  int32  // DTAI offset prior to Leap Second Event Time
	utcOffsetPostS int32  // DTAI offset post Leap Second Event Time
}

func leapSeconds() ([]leapsectz.LeapSecond, error) { _ = "STUB: not implemented"; return nil, nil }

func leapSecondSmearing(leaps []leapsectz.LeapSecond) *clockSmearing {
	_ = "STUB: not implemented"
	// need a minimum of 2 published leap second events in tzdata
	return nil
}

// this is the leap second adjustment time which is either 23:59:60 UTC or 00:00:00 UTC of following day
// if we don't render a timestamp of 23:59:60 UTC

// smearing starts at leap second event time and ends 18.06 hours after

// noTestResults generates a map of error test results
func noTestResults(targets []string) map[string]linearizability.TestResult {
	_ = "STUB: not implemented"
	return nil
}

// New creates new fbclock-daemon
func New(cfg *Config, stats stats.Server, l Logger) (*Daemon, error) {
	_ = "STUB: not implemented"
	// we need at least 1m of samples for aggregate values
	return nil, nil
}

// Keep file open for the lifetime of the fbclock

// function to get time from phc

//nolint:gosec

// calculated values

// error counters

// values collected from ptp4l

// aggregated values

func (s *Daemon) calcW() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

// push m to ring buffer

func (s *Daemon) calcDriftPPB() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

func (s *Daemon) calculateSHMData(data *DataPoint, leaps []leapsectz.LeapSecond) (*fbclock.Data, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// store DataPoint in ring buffer

// calculate W

// drift is in PPB, parts per billion.
// 1ns = 1/billions of second, so we can just say that
// hValue is measured in ns per second

func (s *Daemon) doWork(shm *fbclock.Shm, data *DataPoint) error {
	_ = "STUB: not implemented"
	// push stats
	return nil
}

// try and calculate how long ago was the ingress time
// use clock_gettime as the fastest and widely available method

// read tzdata for leap seconds

// store everything in shared memory

// aggregated stats over 1 minute

func targetsDiff(oldTargets []string, targets []string) (added []string, removed []string) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *Daemon) runLinearizabilityTests(ctx context.Context) { _ = "STUB: not implemented"; return }

// first run without delay, then at interval

// log when set of targets changes

// we never remove testers, as stopping background listener goroutine is not easy

// get result, log it and push it into ring buffer

// add stats from linearizability checks

func calcCoeffPPB(prev, cur *fbclock.DataV2) (int64, error) {
	_ = "STUB: not implemented"
	return 0, nil

	// first run, no previous data
}

// calculate the ratio of PHC time to system time (how faster (or slower) PHC ticks compared to system time)

// calculate the ratio in parts per billion (PPB)

// check continuity of extrapolated PHC time

// populateDataV2 populates fbclock.DataV2 with data from fbclock.Data plus calculated values
func (s *Daemon) populateDataV2(shmv2 *fbclock.Shm) { _ = "STUB: not implemented"; return }

// first run without delay, then at interval

// we need a copy of the latest v1 data to fill in parts of v2 data
// the pointer dereference is needed to avoid partial reads of the data

// Fold the PHC↔sys read delay into ErrorBoundNS. V2 clients don't
// read the PHC themselves; they extrapolate from this snapshot, so
// the daemon-side read uncertainty must be accounted for here
// (mirroring V1's min_phc_delay). Delay is measured between two
// CLOCK_MONOTONIC_RAW reads so it's non-negative by construction.

//nolint:gosec

//nolint:gosec
//nolint:gosec

// Run a daemon
func (s *Daemon) Run(ctx context.Context) error { _ = "STUB: not implemented"; return nil }

// first run without delay, then at interval

// get PHC freq adjustment
