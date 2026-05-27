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

/*
Package stats implements statistics collection and reporting.
It is used by server to report internal statistics, such as number of
requests and responses.
*/
package stats

import (
	"net/http"
)

// JSONStats implements Stat interface
// This implementation reports JSON metrics via http interface
// This is a passive implementation. Only "Start" needs to be called
type JSONStats struct {
	// keep these aligned to 64-bit for sync/atomic
	invalidFormat int64
	requests      int64
	responses     int64
	listeners     int64
	workers       int64
	readError     int64
	announce      int64
}

// toMap converts struct to a map
func (j *JSONStats) toMap() (export map[string]int64) { _ = "STUB: not implemented"; return nil }

// handleRequest is a handler used for all http monitoring requests
func (j *JSONStats) handleRequest(w http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

// Start with launch 303 thrift and report ODS metrics periodically
func (j *JSONStats) Start(port int) { _ = "STUB: not implemented"; return }

// IncInvalidFormat atomically add 1 to the counter
func (j *JSONStats) IncInvalidFormat() { _ = "STUB: not implemented"; return }

// IncRequests atomically add 1 to the counter
func (j *JSONStats) IncRequests() { _ = "STUB: not implemented"; return }

// IncResponses atomically add 1 to the counter
func (j *JSONStats) IncResponses() { _ = "STUB: not implemented"; return }

// IncListeners atomically add 1 to the counter
func (j *JSONStats) IncListeners() { _ = "STUB: not implemented"; return }

// IncWorkers atomically add 1 to the counter
func (j *JSONStats) IncWorkers() { _ = "STUB: not implemented"; return }

// IncReadError atomically add 1 to the counter
func (j *JSONStats) IncReadError() { _ = "STUB: not implemented"; return }

// DecListeners atomically removes 1 from the counter
func (j *JSONStats) DecListeners() { _ = "STUB: not implemented"; return }

// DecWorkers atomically removes 1 from the counter
func (j *JSONStats) DecWorkers() { _ = "STUB: not implemented"; return }

// SetAnnounce atomically sets counter to 1
func (j *JSONStats) SetAnnounce() { _ = "STUB: not implemented"; return }

// ResetAnnounce atomically sets counter to 0
func (j *JSONStats) ResetAnnounce() { _ = "STUB: not implemented"; return }
