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
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// PrometheusExporter holds the exporter details
type PrometheusExporter struct {
	registry   *prometheus.Registry
	listenPort int
	sptpPort   int
	interval   time.Duration
}

// NewPrometheusExporter creates a new instance of PrometheusExporter
func NewPrometheusExporter(listenPort int, sptpPort int, scrapeInterval time.Duration) *PrometheusExporter {
	_ = "STUB: not implemented"
	return nil
}

// Start starts the exporter
func (e *PrometheusExporter) Start() { _ = "STUB: not implemented"; return }

// Opt into OpenMetrics to support exemplars.

func (e *PrometheusExporter) scrapeMetrics() { _ = "STUB: not implemented"; return }

func flattenKey(key string) string { _ = "STUB: not implemented"; return "" }
