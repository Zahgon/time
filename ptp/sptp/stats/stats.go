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

package stats

import (
	ptp "github.com/facebook/time/ptp/protocol"
)

// port stats prefixes
const (
	PortStatsTxPrefix = "ptp.sptp.portstats.tx."
	PortStatsRxPrefix = "ptp.sptp.portstats.rx."
)

// Stat is a representation of a monitoring struct for sptp client
type Stat struct {
	GMAddress         string           `json:"gm_address"`
	ClockQuality      ptp.ClockQuality `json:"clock_quality"`
	Error             string           `json:"error"`
	GMPresent         int              `json:"gm_present"`
	IngressTime       int64            `json:"ingress_time"`
	MeanPathDelay     float64          `json:"mean_path_delay"`
	Offset            float64          `json:"offset"`
	PortIdentity      string           `json:"port_identity"`
	Priority1         uint8            `json:"priority1"`
	Priority2         uint8            `json:"priority2"`
	Priority3         uint8            `json:"priority3"`
	Selected          bool             `json:"selected"`
	StepsRemoved      int              `json:"steps_removed"`
	CorrectionFieldRX int64            `json:"cf_rx"`
	CorrectionFieldTX int64            `json:"cf_tx"`
	C2SDelay          int64            `json:"client_server_delay"`
	S2CDelay          int64            `json:"server_client_delay"`
	PortChangeCount   uint64           `json:"port_change_count"`
	ServoState        int              `json:"servo_state"`
}

// Stats is a list of Stat
type Stats []*Stat

func (s Stats) Len() int           { _ = "STUB: not implemented"; return 0 }
func (s Stats) Less(i, j int) bool { _ = "STUB: not implemented"; return false }

func (s Stats) Swap(i, j int) { _ = "STUB: not implemented"; return }

// Index returns the index of the e if it's already in s. Otherwise -1
func (s Stats) Index(e *Stat) int { _ = "STUB: not implemented"; return 0 }

// Counters is various counters exported by SPTP client
type Counters map[string]int64

// PortStats returns two maps: packet type to counter, TX and RX
func (c Counters) PortStats() (tx map[string]uint64, rx map[string]uint64) {
	_ = "STUB: not implemented"
	return nil, nil
}

// SysStats return sys stats from counters
func (c Counters) SysStats() map[string]int64 { _ = "STUB: not implemented"; return nil }

// FetchStats returns populated Stats structure fetched from the url
func FetchStats(url string) (Stats, error) { _ = "STUB: not implemented"; return *new(Stats), nil }

// FetchCounters returns counters map fetched from the url
func FetchCounters(url string) (Counters, error) {
	_ = "STUB: not implemented"
	return *new(Counters), nil
}

// FetchPortStats fetches all counters and then returns two maps: packet type to counter, TX and RX
func FetchPortStats(url string) (tx map[string]uint64, rx map[string]uint64, err error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// FetchSysStats fetches all counters and return sys stats from them
func FetchSysStats(url string) (map[string]int64, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
