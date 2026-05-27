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
	"sync/atomic"
)

// JSONStats serves ntripper metrics as JSON over HTTP.
type JSONStats struct {
	counters

	// framesPerSecond is computed by a background ticker.
	framesPerSecond atomic.Int64
	lastFrames      atomic.Int64
}

// NewJSONStats creates a new JSONStats instance.
func NewJSONStats() *JSONStats { _ = "STUB: not implemented"; return nil }

// Start launches the HTTP server and a background goroutine that computes
// per-second rates.
func (s *JSONStats) Start(port int) { _ = "STUB: not implemented"; return }

func (s *JSONStats) computeRates() { _ = "STUB: not implemented"; return }

func (s *JSONStats) handleRequest(w http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

// IncFramesReceived increments the received frame counter.
func (s *JSONStats) IncFramesReceived() { _ = "STUB: not implemented"; return }

// SetConnected sets connection status (1=connected, 0=disconnected).
func (s *JSONStats) SetConnected(v int64) { _ = "STUB: not implemented"; return }

// IncReconnects increments the reconnect counter.
func (s *JSONStats) IncReconnects() { _ = "STUB: not implemented"; return }
