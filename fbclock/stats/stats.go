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
	"sync"
)

var mux sync.Mutex

// Server is a stats server interface
type Server interface {
	// Reset atomically sets all the counters to 0
	Reset()
	SetCounter(key string, val int64)
	UpdateCounterBy(key string, count int64)
}

// Stats is an implementation of
type Stats struct {
	counters map[string]int64
}

// NewStats created new instance of Stats
func NewStats() *Stats { _ = "STUB: not implemented"; return nil }

// UpdateCounterBy will increment counter
func (s Stats) UpdateCounterBy(key string, count int64) { _ = "STUB: not implemented"; return }

// SetCounter will set a counter to the provided value.
func (s Stats) SetCounter(key string, val int64) { _ = "STUB: not implemented"; return }

// Get returns an map of counters
func (s Stats) Get() map[string]int64 { _ = "STUB: not implemented"; return nil }

// Copy all key-values between maps
func (s Stats) Copy(dst *Stats) { _ = "STUB: not implemented"; return }

// Reset all the values of counters
func (s Stats) Reset() { _ = "STUB: not implemented"; return }
