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

package caliper

import (
	"io"
)

const (
	svgWidth      = 1600
	svgHeight     = 920
	svgMarginL    = 100
	svgMarginR    = 40
	svgMarginT    = 60
	svgMarginB    = 200
	svgPlotWidth  = svgWidth - svgMarginL - svgMarginR
	svgPlotHeight = svgHeight - svgMarginT - svgMarginB
)

// GenerateSVG creates an SVG plot of the full OTDR trace with peaks annotated
func GenerateSVG(tor *TORFile, peaks []Peak, result *MeasurementResult, w io.Writer) error {
	_ = "STUB: not implemented"
	return nil
}

// GenerateSVGZoomed creates an SVG plot of the OTDR trace zoomed to the first
// maxTimeNs nanoseconds, with peaks annotated.
func GenerateSVGZoomed(tor *TORFile, peaks []Peak, result *MeasurementResult, w io.Writer, maxTimeNs float64) error {
	_ = "STUB: not implemented"
	return nil
}

// GenerateSVGWindow creates an SVG plot of the OTDR trace for a specific time
// window (minTimeNs to maxTimeNs), with peaks annotated.
func GenerateSVGWindow(
	tor *TORFile, peaks []Peak, result *MeasurementResult, w io.Writer, minTimeNs, maxTimeNs float64,
) error {
	_ = "STUB: not implemented"
	return nil
}

func generateSVG(
	tor *TORFile, peaks []Peak, result *MeasurementResult, w io.Writer, minTimeNs, maxTimeNs float64,
) error {
	_ = "STUB: not implemented"
	return nil
}

// Filter data points if zoomed

// Filter peaks to visible range

// Compute axis ranges

// Grid lines and axis labels - X axis

// Grid lines and axis labels - Y axis

// Trace path

// Peak annotations

// Info block below the graph

func niceTicksFloat(lo, hi float64, count int) []float64 { _ = "STUB: not implemented"; return nil }
