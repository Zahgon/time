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
	"net/http"
)

// JSONStats is what we want to report as stats via http
type JSONStats struct {
	report counters

	counters
}

// NewJSONStats returns a new JSONStats
func NewJSONStats() *JSONStats { _ = "STUB: not implemented"; return nil }

// Start runs http server and initializes maps
func (s *JSONStats) Start(monitoringport int) { _ = "STUB: not implemented"; return }

// Snapshot the values so they can be reported atomically
func (s *JSONStats) Snapshot() { _ = "STUB: not implemented"; return }

// handleRequest is a handler used for all http monitoring requests
func (s *JSONStats) handleRequest(w http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

// IncReload atomically add 1 to the counter
func (s *JSONStats) IncReload() { _ = "STUB: not implemented"; return }

// ResetReload atomically sets the counter to 0
func (s *JSONStats) ResetReload() { _ = "STUB: not implemented"; return }

// IncDataError atomically add 1 to the counter
func (s *JSONStats) IncDataError() { _ = "STUB: not implemented"; return }

// ResetDataError atomically sets the counter to 0
func (s *JSONStats) ResetDataError() { _ = "STUB: not implemented"; return }

// SetUTCOffsetSec atomically sets the utcoffset
func (s *JSONStats) SetUTCOffsetSec(utcOffsetSec int64) { _ = "STUB: not implemented"; return }

// SetPHCOffsetNS atomically sets the phcoffset
func (s *JSONStats) SetPHCOffsetNS(phcOffsetNS int64) { _ = "STUB: not implemented"; return }

// SetOscillatorOffsetNS atomically sets the oscillatoroffset
func (s *JSONStats) SetOscillatorOffsetNS(oscillatorOffsetNS int64) {
	_ = "STUB: not implemented"
	return
}

// SetClockAccuracyWorst atomically sets the worst clock accuracy (before adjustment to baseline)
func (s *JSONStats) SetClockAccuracyWorst(clockAccuracy int64) { _ = "STUB: not implemented"; return }

// SetClockAccuracy atomically sets the clock accuracy
func (s *JSONStats) SetClockAccuracy(clockAccuracy int64) { _ = "STUB: not implemented"; return }

// SetClockClass atomically sets the clock class
func (s *JSONStats) SetClockClass(clockClass int64) { _ = "STUB: not implemented"; return }
