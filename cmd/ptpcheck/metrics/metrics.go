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

package metrics

import (
	"container/list"
	"net/http"
	"sync"
)

// Handler is a handler for a metrics endpoint
type Handler struct {
	maxOffsetAbs float64
	lastUpdate   int64
	offsets      *list.List
	offsetsLock  sync.Mutex
}

// maxSamples is the maximum samples considered for calculating min/max offset
const maxSamples = 60

// RunMetricsServer starts a metrics server on the given port
func RunMetricsServer(monitoringPort uint, handler *Handler) error {
	_ = "STUB: not implemented"
	return nil
}

// ObserveOffset sets the value of the ts2phc offset metrics
func (h *Handler) ObserveOffset(offset float64) { _ = "STUB: not implemented"; return }

func (h *Handler) ServeHTTP(w http.ResponseWriter, _ *http.Request) {
	_ = "STUB: not implemented"
	return
}

func (h *Handler) getMetrics() map[string]float64 { _ = "STUB: not implemented"; return nil }
