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

package daemon

import (
	"encoding/csv"
	"io"
)

// LogSample has all the measurements we may want to log
type LogSample struct {
	MasterOffsetNS          float64
	MasterOffsetMeanNS      float64
	MasterOffsetStddevNS    float64
	PathDelayNS             float64
	PathDelayMeanNS         float64
	PathDelayStddevNS       float64
	FreqAdjustmentPPB       float64
	FreqAdjustmentMeanPPB   float64
	FreqAdjustmentStddevPPB float64
	MeasurementNS           float64
	MeasurementMeanNS       float64
	MeasurementStddevNS     float64
	WindowNS                float64
	ClockAccuracyMean       float64
}

var header = []string{
	"offset",
	"offset_mean",
	"offset_stddev",
	"delay",
	"delay_mean",
	"delay_stddev",
	"freq",
	"freq_mean",
	"freq_stddev",
	"measurement",
	"measurement_mean",
	"measurement_stddev",
	"window",
	"clock_accuracy_mean",
}

func shouldLog(sampleRate int) bool { _ = "STUB: not implemented"; return false }

// randomized sampling

// CSVRecords returns all data from this sample as CSV. Must by synced with `header` variable.
func (s *LogSample) CSVRecords() []string { _ = "STUB: not implemented"; return nil }

// Logger is something that can store LogSample somewhere
type Logger interface {
	Log(*LogSample) error
}

// CSVLogger logs Sample as CSV into given writer
type CSVLogger struct {
	csvwriter     *csv.Writer
	sampleRate    int
	printedHeader bool
}

// NewCSVLogger returns new CSVLogger
func NewCSVLogger(w io.Writer, sampleRate int) *CSVLogger { _ = "STUB: not implemented"; return nil }

// Log implements Logger interface
func (l *CSVLogger) Log(s *LogSample) error { _ = "STUB: not implemented"; return nil }

// DummyLogger logs M and W to given writer
type DummyLogger struct {
	w          io.Writer
	sampleRate int
}

// NewDummyLogger returns new DummyLogger
func NewDummyLogger(w io.Writer, sampleRate int) *DummyLogger {
	_ = "STUB: not implemented"
	return nil
}

// Log implements Logger interface
func (l *DummyLogger) Log(s *LogSample) error { _ = "STUB: not implemented"; return nil }
