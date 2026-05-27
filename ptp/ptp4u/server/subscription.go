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

/*
Package server implements simple Unicast PTP UDP server.
*/
package server

import (
	"context"
	"sync"
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
	"golang.org/x/sys/unix"
)

// SubscriptionClient is sending subscriptionType messages periodically
type SubscriptionClient struct {
	sync.Mutex

	queue            chan *SubscriptionClient
	signalingQueue   chan *SubscriptionClient
	subscriptionType ptp.MessageType
	serverConfig     *Config

	interval   time.Duration
	expire     time.Time
	sequenceID uint16
	running    bool
	stop       chan bool

	runningInterval time.Duration
	intervalTicker  *time.Ticker

	// socket addresses
	eclisa unix.Sockaddr
	gclisa unix.Sockaddr

	// packets
	syncP      *ptp.SyncDelayReq
	followupP  *ptp.FollowUp
	announceP  *ptp.Announce
	delayRespP *ptp.DelayResp
	signaling  *ptp.Signaling
}

// NewSubscriptionClient gets minimal required arguments to create a subscription
func NewSubscriptionClient(q chan *SubscriptionClient, gq chan *SubscriptionClient, eclisa, gclisa unix.Sockaddr, st ptp.MessageType, sc *Config, i time.Duration, e time.Time) *SubscriptionClient {
	_ = "STUB: not implemented"
	return nil
}

// Start launches the subscription timers and exit on expire
func (sc *SubscriptionClient) Start(ctx context.Context) { _ = "STUB: not implemented"; return }

// Send first message right away

// check if interval changed, maybe update our ticker

// Add myself to the worker queue

// Once adds itself to the worker queue once
func (sc *SubscriptionClient) Once() {
	_ = "STUB: not implemented"

	// OnceSignaling adds itself to the worker signaling queue once
	return
}

func (sc *SubscriptionClient) OnceSignaling() { _ = "STUB: not implemented"; return }

// Expired checks if the subscription expired or not
func (sc *SubscriptionClient) Expired() bool { _ = "STUB: not implemented"; return false }

// Stop stops the subscription
func (sc *SubscriptionClient) Stop() { _ = "STUB: not implemented"; return }

// Make sure we mark subscription as expired

// And demand subscription stop

// setRunning atomically sets running
func (sc *SubscriptionClient) setRunning(running bool) { _ = "STUB: not implemented"; return }

// SetExpire atomically sets expire
func (sc *SubscriptionClient) SetExpire(expire time.Time) { _ = "STUB: not implemented"; return }

// SetInterval atomically sets interval
func (sc *SubscriptionClient) SetInterval(interval time.Duration) {
	_ = "STUB: not implemented"
	return
}

// SetGclisa atomically sets gclisa
func (sc *SubscriptionClient) SetGclisa(gclisa unix.Sockaddr) { _ = "STUB: not implemented"; return }

// Running returns the running bool
func (sc *SubscriptionClient) Running() bool { _ = "STUB: not implemented"; return false }

// IncSequenceID adds 1 to a sequence id
func (sc *SubscriptionClient) IncSequenceID() { _ = "STUB: not implemented"; return }

func (sc *SubscriptionClient) initSync() { _ = "STUB: not implemented"; return }

//#nosec G115

// UpdateSync updates ptp Sync packet
func (sc *SubscriptionClient) UpdateSync() { _ = "STUB: not implemented"; return }

// UpdateSyncDelayReq updates ptp SyncDelayReq packet
func (sc *SubscriptionClient) UpdateSyncDelayReq(received time.Time, seq uint16) {
	_ = "STUB: not implemented"
	return
}

// Sync returns ptp Sync packet
func (sc *SubscriptionClient) Sync() *ptp.SyncDelayReq { _ = "STUB: not implemented"; return nil }

func (sc *SubscriptionClient) initFollowup() { _ = "STUB: not implemented"; return }

// UpdateFollowup updates ptp Follow Up packet
func (sc *SubscriptionClient) UpdateFollowup(hwts time.Time) { _ = "STUB: not implemented"; return }

// Followup returns ptp Follow Up packet
func (sc *SubscriptionClient) Followup() *ptp.FollowUp { _ = "STUB: not implemented"; return nil }

func (sc *SubscriptionClient) initAnnounce() { _ = "STUB: not implemented"; return }

// UpdateAnnounce updates ptp Announce packet
func (sc *SubscriptionClient) UpdateAnnounce() { _ = "STUB: not implemented"; return }

// UpdateAnnounceDelayReq updates ptp Announce Delay Req payload
func (sc *SubscriptionClient) UpdateAnnounceDelayReq(cf ptp.Correction, seq uint16) {
	_ = "STUB: not implemented"
	return
}

// UpdateAnnounceFollowUp updates ptp Announce Follow Up payload
func (sc *SubscriptionClient) UpdateAnnounceFollowUp(transmitted time.Time) {
	_ = "STUB: not implemented"
	return
}

// Announce returns ptp Announce packet
func (sc *SubscriptionClient) Announce() *ptp.Announce { _ = "STUB: not implemented"; return nil }

func (sc *SubscriptionClient) initDelayResp() { _ = "STUB: not implemented"; return }

// UpdateDelayResp updates ptp Delay Response packet
func (sc *SubscriptionClient) UpdateDelayResp(h *ptp.Header, received time.Time) {
	_ = "STUB: not implemented"
	return
}

// DelayResp returns ptp Delay Response packet
func (sc *SubscriptionClient) DelayResp() *ptp.DelayResp { _ = "STUB: not implemented"; return nil }

func (sc *SubscriptionClient) initSignaling() { _ = "STUB: not implemented"; return }

// UpdateSignalingGrant updates ptp Signaling packet granting the requested subscription
func (sc *SubscriptionClient) UpdateSignalingGrant(sg *ptp.Signaling, mt ptp.UnicastMsgTypeAndFlags, interval ptp.LogInterval, duration uint32) {
	_ = "STUB: not implemented"
	return
}

// UpdateSignalingCancel updates ptp Signaling packet canceling the requested subscription
func (sc *SubscriptionClient) UpdateSignalingCancel() { _ = "STUB: not implemented"; return }

// Signaling returns ptp Signaling packet granting the requested subscription
func (sc *SubscriptionClient) Signaling() *ptp.Signaling { _ = "STUB: not implemented"; return nil }

// sendSignalingGrant sends a Unicast Grant message
func (sc *SubscriptionClient) sendSignalingGrant(sg *ptp.Signaling, mt ptp.UnicastMsgTypeAndFlags, interval ptp.LogInterval, duration uint32) {
	_ = "STUB: not implemented"
	return
}

// sendSignalingCancel sends a Unicast Cancel message
func (sc *SubscriptionClient) sendSignalingCancel() { _ = "STUB: not implemented"; return }
