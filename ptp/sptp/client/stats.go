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

package client

import (
	"net/netip"
	"runtime"
	"sync"
	"time"

	gmstats "github.com/facebook/time/ptp/sptp/stats"
	"github.com/shirou/gopsutil/process"
)

// StatsServer is a stats server interface
type StatsServer interface {
	SetGmsTotal(gmsTotal int)
	SetGmsAvailable(gmsAvailable int)
	SetTickDuration(tickDuration time.Duration)
	SetServoState(state int)
	IncFiltered()
	IncRXSync()
	IncRXAnnounce()
	IncRXDelayReq()
	IncTXDelayReq()
	IncUnsupported()
	SetGMStats(stat *gmstats.Stat)
	CollectSysStats()
	IncPortChangeCount(AsymmetricTotal int)
}

// Stats is an implementation of
type Stats struct {
	sync.Mutex

	clientStats
	sysStats
	gmStats       gmstats.Stats
	snapshot      gmstats.Stats
	procStartTime time.Time
	memstats      runtime.MemStats
	proc          *process.Process
}

// clientStats is just a grouping, don't use directly
type clientStats struct {
	gmsTotal        int64
	gmsAvailable    int64
	tickDuration    int64
	filtered        int64
	rxSync          int64
	rxAnnounce      int64
	rxDelayReq      int64
	txDelayReq      int64
	unsupported     int64
	servoState      int64
	portChangeCount int64
}

// sysStats is just a grouping, don't use directly
type sysStats struct {
	uptimeSec      int64
	cpuPCT         int64
	rss            int64
	goRoutines     int64
	gcPauseNs      int64
	gcPauseTotalNs int64
}

// NewStats created new instance of Stats
func NewStats() (*Stats, error) { _ = "STUB: not implemented"; return nil, nil }

// SetGmsTotal atomically sets the gmsTotal
func (s *Stats) SetGmsTotal(gmsTotal int) { _ = "STUB: not implemented"; return }

// SetGmsAvailable atomically sets the gmsTotal
func (s *Stats) SetGmsAvailable(gmsAvailable int) { _ = "STUB: not implemented"; return }

// SetTickDuration atomically sets the gmsTotal
func (s *Stats) SetTickDuration(tickDuration time.Duration) { _ = "STUB: not implemented"; return }

// SetServoState atomically sets the servoState
func (s *Stats) SetServoState(state int) { _ = "STUB: not implemented"; return }

// IncFiltered atomically adds 1 to the rxsync
func (s *Stats) IncFiltered() { _ = "STUB: not implemented"; return }

// IncRXSync atomically adds 1 to the rxsync
func (s *Stats) IncRXSync() { _ = "STUB: not implemented"; return }

// IncRXAnnounce atomically adds 1 to the rxAnnounce
func (s *Stats) IncRXAnnounce() { _ = "STUB: not implemented"; return }

// IncRXDelayReq atomically adds 1 to the rxDelayReq
func (s *Stats) IncRXDelayReq() { _ = "STUB: not implemented"; return }

// IncTXDelayReq atomically adds 1 to the txDelayReq
func (s *Stats) IncTXDelayReq() { _ = "STUB: not implemented"; return }

// IncUnsupported atomically adds 1 to the unsupported
func (s *Stats) IncUnsupported() { _ = "STUB: not implemented"; return }

// IncPortChangeCount increases number port changes performed
func (s *Stats) IncPortChangeCount(count int) { _ = "STUB: not implemented"; return }

// GetCounters returns an map of counters
func (s *Stats) GetCounters() map[string]int64 { _ = "STUB: not implemented"; return nil }

// clientStats

// sysStats

// GetGMStats returns an all gm stats
func (s *Stats) GetGMStats() gmstats.Stats { _ = "STUB: not implemented"; return *new(gmstats.Stats) }

// SetGMStats sets GM stats for particular gm
func (s *Stats) SetGMStats(stat *gmstats.Stat) { _ = "STUB: not implemented"; return }

// CollectSysStats gathers cpu, mem, gc statistics
func (s *Stats) CollectSysStats() { _ = "STUB: not implemented"; return }

// Go Runtime metrics

// Diff between current and previous where s.gcPauseTotal acts as a previous

func runResultToGMStats(address netip.Addr, r *RunResult, p3 int, selected bool, servoState int) *gmstats.Stat {
	_ = "STUB: not implemented"
	return nil
}

// we are one step away from GM
