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

// Peak represents a detected reflective event in the OTDR trace
type Peak struct {
	Label       string  // OA, OB, OC, OD
	DistanceM   float64 // distance in meters at peak maximum
	AmplitudeDB float64 // amplitude in dB at peak maximum
	TimeNs      float64 // time in nanoseconds
	Index       int     // index into DataPoints
}

// PeakGroup is a cluster of consecutive elevated data points forming a single reflection event
type PeakGroup struct {
	StartIdx   int
	EndIdx     int
	PeakIdx    int
	PeakDistM  float64
	PeakAmpDB  float64
	Prominence float64
}

// Peak detection parameters tuned for Luciol LOR-220 OTDR traces.
// These values are specific to the LOR-220's resolution and signal
// characteristics. They may need adjustment for other OTDR models.
const (
	// prominenceOuterRadius is the number of points on each side used to
	// compute the local baseline median for prominence calculation.
	prominenceOuterRadius = 50
	// prominenceInnerRadius is the number of points on each side excluded
	// from the baseline (the immediate neighborhood of the point under test).
	prominenceInnerRadius = 5
	// minProminenceDB is the minimum local prominence (in dB above local
	// median) for a point to be considered part of a reflective peak group.
	minProminenceDB = 0.3
	// mergeGapM is the maximum distance in meters between two peak groups
	// for them to be merged into a single group.
	mergeGapM = 0.5
	// minOBOffsetNs is the minimum time offset (ns) after OA to search for OB.
	// Peaks <10 ns after OA are internal tap splitters (~7 ns offset).
	minOBOffsetNs = 10.0
	// maxOBOffsetNs is the maximum time offset (ns) after OA to search for OB.
	maxOBOffsetNs = 20.0
	// minOCOffsetNs is the minimum time offset (ns) before OD to search for OC.
	// The lower bound prevents the search from capturing the rising edge of
	// OD's reflection.
	minOCOffsetNs = 2.0
	// maxOCOffsetNs is the maximum time offset (ns) before OD to search for OC.
	// The antenna-side connector is typically ~5 ns before the optical isolator;
	// 10 ns provides margin for variations in antenna geometry.
	maxOCOffsetNs = 10.0
)

// DetectPeaks finds the 4 reflective peaks (OA, OB, OC, OD) in the OTDR trace.
//
// OA is found via local prominence detection (it is a strong reflection from
// the FO Out connector). OB, OC, OD are found by searching for the
// highest-amplitude raw data point inside fixed time windows, because the
// connectors at OB and OC can produce subtle reflections (e.g. Q-ODC-12 and
// FC APC) that don't exceed the prominence threshold.
//
// OD is anchored to the strongest reflection past OB (the antenna optical
// isolator), and OC is then located in a small window before OD. This avoids
// any reliance on cable-end detection and prevents post-OD saturation noise
// from being mistaken for a peak.
//
// launchCableLengthM specifies the length of the launch cable in meters. Any
// peaks within this distance from the start of the trace are ignored, as they
// are reflections from the launch cable connectors rather than the system under
// test. Use 0 if no launch cable is present.
func DetectPeaks(tor *TORFile, launchCableLengthM float64) ([]Peak, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Compute local prominence for each point

// Find local maxima in the prominence signal

// Merge groups that are very close together

// Filter out peaks within the launch cable region

// Sort groups by distance for ordered selection

// OA: the first prominent peak by distance (nearest connector)

// OB: search raw data points in the 10-20 ns window after OA for the
// highest amplitude point. The Q-ODC-12 and LC connectors can produce a
// very subtle reflection that doesn't exceed the prominence threshold.

// OD: the antenna optical isolator. It is always the strongest reflection
// past OB, so we find it as the highest-amplitude raw data point after the
// OB window. Anchoring on amplitude (not prominence) prevents post-OD
// saturation noise from competing.

// OC: the antenna-side connector (Q-ODC-12 or FC APC). These connectors
// are intentionally low-reflection so they produce only a subtle bump
// shortly before OD. We find OC as the highest-amplitude raw data point
// in a small window before OD.

// findOBInWindow finds the highest-amplitude data point in the OB time window
// (minOBOffsetNs to maxOBOffsetNs after OA). This searches raw data points
// rather than prominent groups because the Q-ODC-12 connector can produce a
// very subtle reflection that doesn't exceed the prominence threshold.
func findOBInWindow(points []DataPoint, oaTimeNs, ri float64) (PeakGroup, error) {
	_ = "STUB: not implemented"
	return *new(PeakGroup), nil
}

// findODAfter finds the highest-amplitude raw data point past the OB window.
// The antenna optical isolator produces the strongest reflection in the OTDR
// trace beyond OB, so its position is the global amplitude maximum.
func findODAfter(points []DataPoint, obMaxDistM float64) (PeakGroup, error) {
	_ = "STUB: not implemented"
	return *new(PeakGroup), nil
}

// findOCInWindow finds the highest-amplitude raw data point in the OC window
// (minOCOffsetNs to maxOCOffsetNs before OD). Searches raw data points rather
// than prominent groups because the antenna-side connector can produce a very
// subtle reflection that doesn't exceed the prominence threshold.
func findOCInWindow(points []DataPoint, odTimeNs, ri float64) (PeakGroup, error) {
	_ = "STUB: not implemented"
	return *new(PeakGroup), nil
}

// computeLocalProminence computes how far above the local baseline each point is.
func computeLocalProminence(points []DataPoint) []float64 { _ = "STUB: not implemented"; return nil }

// findProminentGroups finds contiguous regions where local prominence exceeds the threshold
func findProminentGroups(points []DataPoint, prominences []float64, minProminence float64) []PeakGroup {
	_ = "STUB: not implemented"
	return nil
}

// mergeCloseGroups merges peak groups that are within maxGapM meters of each other
func mergeCloseGroups(points []DataPoint, groups []PeakGroup, maxGapM float64) []PeakGroup {
	_ = "STUB: not implemented"
	return nil
}
