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
	"time"
)

// SpeedOfLight in meters per second
const SpeedOfLight = 299792458.0

// TORFile represents a parsed Luciol LOR-220 OTDR .tor file
type TORFile struct {
	DateTime               time.Time
	InstrumentInfo         string
	ModuleSerialNumber     string
	CableID                string
	FiberID                string
	FiberType              int
	Wavelength             int
	PulseWidth             int
	RefractiveIndex        float64
	DistanceUnit           int
	Average                int
	End                    float64
	Start                  float64
	Resolution             float64
	DistanceRange          int
	LossThreshold          float64
	ReflectanceThreshold   float64
	EndOfFiberThreshold    float64
	BackscatterCoefficient float64
	HighResolution         int
	DataPoints             []DataPoint
}

// DataPoint is a single OTDR measurement
type DataPoint struct {
	DistanceM   float64
	AmplitudeDB float64
}

// TimeNs converts distance in meters to time in nanoseconds using the refractive index
func (d DataPoint) TimeNs(refractiveIndex float64) float64 { _ = "STUB: not implemented"; return 0 }

// ParseTOR parses a Luciol OTDR .tor text file from a path
func ParseTOR(path string) (*TORFile, error) { _ = "STUB: not implemented"; return nil, nil }

// ParseTORReader parses a Luciol OTDR .tor text file from a reader
func ParseTORReader(r io.Reader) (*TORFile, error) { _ = "STUB: not implemented"; return nil, nil }

// Skip header lines until we find the first section

// Extract wavelength from InstrumentInfo if Wavelength field is an index

func parseDataPoint(line string) (DataPoint, error) {
	_ = "STUB: not implemented"
	return *new(DataPoint), nil
}

// parseWavelengthFromInfo extracts the wavelength in nm from the InstrumentInfo string.
// Example: "1310  nm - 1  ns -" -> 1310
func parseWavelengthFromInfo(info string) (int, bool) { _ = "STUB: not implemented"; return 0, false }

func cleanLine(line string) string { _ = "STUB: not implemented"; return "" }
