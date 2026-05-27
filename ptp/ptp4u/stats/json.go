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

	ptp "github.com/facebook/time/ptp/protocol"
)

// JSONStats is what we want to report as stats via http
type JSONStats struct {
	report counters

	counters
}

// NewJSONStats returns a new JSONStats
func NewJSONStats(rworkers int) *JSONStats { _ = "STUB: not implemented"; return nil }

// Start runs http server and initializes maps
func (s *JSONStats) Start(monitoringport int) { _ = "STUB: not implemented"; return }

// Snapshot the values so they can be reported atomically
func (s *JSONStats) Snapshot() { _ = "STUB: not implemented"; return }

// handleRequest is a handler used for all http monitoring requests
func (s *JSONStats) handleRequest(w http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

// Reset atomically sets all the counters to 0
func (s *JSONStats) Reset() {
	_ = "STUB: not implemented"

	// IncSubscription atomically add 1 to the counter
	return
}

func (s *JSONStats) IncSubscription(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// IncRX atomically add 1 to the counter
func (s *JSONStats) IncRX(t ptp.MessageType) {
	_ = "STUB: not implemented"

	// IncTX atomically add 1 to the counter
	return
}

func (s *JSONStats) IncTX(t ptp.MessageType) {
	_ = "STUB: not implemented"

	// IncRXSignalingGrant atomically add 1 to the counter
	return
}

func (s *JSONStats) IncRXSignalingGrant(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// IncRXSignalingCancel atomically add 1 to the counter
func (s *JSONStats) IncRXSignalingCancel(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// IncTXSignalingGrant atomically add 1 to the counter
func (s *JSONStats) IncTXSignalingGrant(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// IncTXSignalingCancel atomically add 1 to the counter
func (s *JSONStats) IncTXSignalingCancel(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// IncWorkerSubs atomically add 1 to the counter
func (s *JSONStats) IncWorkerSubs(workerid int) { _ = "STUB: not implemented"; return }

// IncReload atomically add 1 to the counter
func (s *JSONStats) IncReload() { _ = "STUB: not implemented"; return }

// DecSubscription atomically removes 1 from the counter
func (s *JSONStats) DecSubscription(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// DecRX atomically removes 1 from the counter
func (s *JSONStats) DecRX(t ptp.MessageType) {
	_ = "STUB: not implemented"

	// DecTX atomically removes 1 from the counter
	return
}

func (s *JSONStats) DecTX(t ptp.MessageType) {
	_ = "STUB: not implemented"

	// DecRXSignalingGrant atomically removes 1 from the counter
	return
}

func (s *JSONStats) DecRXSignalingGrant(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// DecRXSignalingCancel atomically removes 1 from the counter
func (s *JSONStats) DecRXSignalingCancel(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// DecTXSignalingGrant atomically removes 1 from the counter
func (s *JSONStats) DecTXSignalingGrant(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// DecTXSignalingCancel atomically removes 1 from the counter
func (s *JSONStats) DecTXSignalingCancel(t ptp.MessageType) { _ = "STUB: not implemented"; return }

// DecWorkerSubs atomically removes 1 from the counter
func (s *JSONStats) DecWorkerSubs(workerid int) { _ = "STUB: not implemented"; return }

// SetMaxWorkerQueue atomically sets worker queue len
func (s *JSONStats) SetMaxWorkerQueue(workerid int, queue int64) { _ = "STUB: not implemented"; return }

// SetMaxTXTSAttempts atomically sets number of retries for get latest TX timestamp
func (s *JSONStats) SetMaxTXTSAttempts(workerid int, attempts int64) {
	_ = "STUB: not implemented"
	return
}

// IncTXTSMissing atomically increments the counter when all retries to get latest TX timestamp exceeded
func (s *JSONStats) IncTXTSMissing() { _ = "STUB: not implemented"; return }

// SetMinMaxCF atomically sets max CF value observed (assuming all CF values are positive)
// or min CF (if any CF values are negative)
// CF values may be negative if PTP TCs are malfunctioning
func (s *JSONStats) SetMinMaxCF(cf int64) { _ = "STUB: not implemented"; return }

// Atomically compare and swap - retry if another goroutine modified the value

// If CompareAndSwap failed, another goroutine modified the value
// Continue the loop to retry with the new value

// SetUTCOffsetSec atomically sets the utcoffset
func (s *JSONStats) SetUTCOffsetSec(utcoffsetSec int64) { _ = "STUB: not implemented"; return }

// SetClockAccuracy atomically sets the clock accuracy
func (s *JSONStats) SetClockAccuracy(clockaccuracy int64) { _ = "STUB: not implemented"; return }

// SetClockClass atomically sets the clock class
func (s *JSONStats) SetClockClass(clockclass int64) { _ = "STUB: not implemented"; return }

// SetDrain atomically sets the drain status
func (s *JSONStats) SetDrain(drain int64) { _ = "STUB: not implemented"; return }

// SetRXDrops adds rx drops per worker
func (s *JSONStats) SetRXDrops(rworker int, drops int64) { _ = "STUB: not implemented"; return }
