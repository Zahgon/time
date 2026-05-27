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

package simpleclient

import (
	"sync"
	"time"
)

// mDataSync is a single measured raw data of GM to OC communication
type mDataSync struct {
	seq uint16
	t1  time.Time     // departure time of Sync packet from GM
	t2  time.Time     // arrival time of Sync packet on OC
	c1  time.Duration // correctionField of Sync
	c2  time.Duration // correctionFiled of FollowUp
}

// mDataDelay is a single measured raw data of OC to GM communication
type mDataDelay struct {
	seq uint16
	t3  time.Time     // departure time of DelayReq from OC
	t4  time.Time     // arrival time of DelayReq packet on GM
	c3  time.Duration // // correctionFiled of DelayReq
}

// MeasurementResult is a single measured datapoint
type MeasurementResult struct {
	Delay              time.Duration
	Offset             time.Duration
	ServerToClientDiff time.Duration
	ClientToServerDiff time.Duration
	Timestamp          time.Time
}

// measurements abstracts away tracking and calculation of various packet timestamps
type measurements struct {
	sync.Mutex

	currentUTCoffset time.Duration
	serverToClient   map[uint16]*mDataSync
	clientToServer   map[uint16]*mDataDelay
}

// addSync stores ts and seq of SYNC packet
func (m *measurements) addSync(seq uint16, ts time.Time, correction time.Duration) {
	_ = "STUB: not implemented"
	return
}

// addFollowUp stores ts and seq of FOLLOW_UP packet
func (m *measurements) addFollowUp(seq uint16, ts time.Time, correction time.Duration) {
	_ = "STUB: not implemented"
	return
}

// addDelayReq stores ts and seq of DELAY_REQ packet
func (m *measurements) addDelayReq(seq uint16, ts time.Time) { _ = "STUB: not implemented"; return }

// addDelayResp stores ts and seq of DELAY_RESP packet and updates history with latest measurements
func (m *measurements) addDelayResp(seq uint16, ts time.Time, correction time.Duration) {
	_ = "STUB: not implemented"
	return
}

// we take last complete sample of sync/followup data and last complete sample of delay req/resp data
// to calculate delay and offset
func (m *measurements) latest() (*MeasurementResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// offset = ((t2 − t1 − c1 − c2) − (t4 − t3 − c3))/2
// delay = ((t2 − t1 − c1 − c2) + (t4 − t3 − c3))/2

// or this expression of same formula
// offset := (serverToClientDiff - clientToServerDiff)/2

func newMeasurements() *measurements { _ = "STUB: not implemented"; return nil }
