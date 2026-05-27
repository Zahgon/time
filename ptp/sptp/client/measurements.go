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

package client

import (
	"fmt"
	"net/netip"
	"sync"
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
)

var errNotEnoughData = fmt.Errorf("not enough data")

// Supported path delay filters
const (
	FilterNone   = ""
	FilterMedian = "median"
	FilterMean   = "mean"

	// maxCorrectionField is the maximum acceptable CF value.
	// CF above this indicates a broken Transparent Clock (see S483230).
	maxCorrectionField = time.Second
)

// mData is a single measured raw data of GM to OC communication
type mData struct {
	t1       time.Time     // departure time of Sync packet from GM
	t2       time.Time     // arrival time of Sync packet on OC
	t3       time.Time     // departure time of DelayReq from OC
	t4       time.Time     // arrival time of DelayReq packet on GM
	c1       time.Duration // correctionField of Sync
	c2       time.Duration // correctionField of DelayReq
	announce ptp.Announce
}

func (d *mData) Complete() bool { _ = "STUB: not implemented"; return false }

// MeasurementResult is a single measured datapoint
type MeasurementResult struct {
	Delay             time.Duration
	Offset            time.Duration
	S2CDelay          time.Duration
	C2SDelay          time.Duration
	CorrectionFieldRX time.Duration
	CorrectionFieldTX time.Duration
	Timestamp         time.Time
	Announce          ptp.Announce
	T1                time.Time
	T2                time.Time
	T3                time.Time
	T4                time.Time
	BadDelay          bool
}

// measurements abstracts away tracking and calculation of various packet timestamps
type measurements struct {
	sync.Mutex
	server           netip.Addr
	cfg              *MeasurementConfig
	currentUTCoffset time.Duration
	data             map[uint16]*mData
	lastData         *mData
	delaysWindow     *slidingWindow
	pathDelay        time.Duration
}

func (m *measurements) addAnnounce(announce ptp.Announce) { _ = "STUB: not implemented"; return }

func (m *measurements) addT2andCF1(seq uint16, ts time.Time, correction time.Duration) {
	_ = "STUB: not implemented"
	return
}

func (m *measurements) addT1(seq uint16, ts time.Time) { _ = "STUB: not implemented"; return }

func (m *measurements) addCF2(seq uint16, correction time.Duration) {
	_ = "STUB: not implemented"
	return
}

func (m *measurements) addT3(seq uint16, ts time.Time) { _ = "STUB: not implemented"; return }

// addDelayResp stores ts and seq of DELAY_RESP packet and updates history with latest measurements
func (m *measurements) addT4(seq uint16, ts time.Time) { _ = "STUB: not implemented"; return }

// delay evaluates the latest path delay and applies filter logic
// It returns false if delay is bad and wasn't used
func (m *measurements) delay(newDelay time.Duration) bool { _ = "STUB: not implemented"; return false }

// we want to have at least one sample recorded, even if it doesn't meet the filter, otherwise we'll never sync

// Filter territory

// Discard below min from the beginning

// TODO: look at this logic again

// Ignore spikes above maxPathDelay starting from m.cfg.PathDelayDiscardFrom

// Ignore negative or excessively large CF — indicates malfunctioning TC

func (m *measurements) applyDelay(newDelay time.Duration) { _ = "STUB: not implemented"; return }

// we take last complete sample of sync/followup data and last complete sample of delay req/resp data
// to calculate delay and offset
func (m *measurements) latest() (*MeasurementResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// offset = ((t2 − t1 − c1) − (t4 − t3 − c2))/2
// delay = ((t2 − t1 − c1) + (t4 − t3 − c2))/2

// or this expression of same formula
// offset := (S2CDelay - C2SDelay)/2

func (m *measurements) cleanup() { _ = "STUB: not implemented"; return }

func newMeasurements(server netip.Addr, cfg *MeasurementConfig) *measurements {
	_ = "STUB: not implemented"
	return nil
}
