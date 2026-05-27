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
	"sync"

	ptp "github.com/facebook/time/ptp/protocol"
	"github.com/facebook/time/ptp/ptp4u/stats"
)

// sendWorker monitors the queue of jobs
type sendWorker struct {
	mux            sync.Mutex
	id             int
	queue          chan *SubscriptionClient
	signalingQueue chan *SubscriptionClient
	config         *Config
	stats          stats.Stats

	clients map[ptp.MessageType]map[ptp.PortIdentity]*SubscriptionClient
}

func newSendWorker(i int, c *Config, st stats.Stats) *sendWorker {
	_ = "STUB: not implemented"
	return nil
}

func (s *sendWorker) listen() (eventFD, generalFD int, err error) {
	_ = "STUB: not implemented"
	// socket domain differs depending whether we are listening on ipv4 or ipv6
	return 0, 0, nil
}

// set up event connection

// set SO_REUSEPORT so we can potentially trace network path from same source port.
// needs to be set before we bind to a port.

// bind to any ephemeral port

// get local port we'll send packets from

// Syncs sent from event port, so need to turn on timestamping here

// set up general connection

// set SO_REUSEPORT so we can potentially trace network path from same source port.
// needs to be set before we bind to a port.

// bind to any ephemeral port

// enable DSCP

// Start a SendWorker which will pull data from the queue and send Sync and Followup packets
func (s *sendWorker) Start() { _ = "STUB: not implemented"; return }

// reusable buffers

// TMP buffers

// kernels prior to 6.13 do not support SCM_TS_OPT_ID

// send sync

// EINVAL means the kernel does not support SCM_TS_OPT_ID
// fallback to previous approach

// send followup

// send announce

// send delay response

// Correction Field metrics enable detection of path issues and malfunctioning TCs

// send sync

// EINVAL means the kernel does not support SCM_TS_OPT_ID
// fallback to previous approach

// send announce

// FindSubscription retrieves an existing client
func (s *sendWorker) FindSubscription(clientID ptp.PortIdentity, st ptp.MessageType) *SubscriptionClient {
	_ = "STUB: not implemented"
	return nil
}

// FindClients retrieves all clients for a particular subscription type
func (s *sendWorker) FindClients(st ptp.MessageType) map[ptp.PortIdentity]*SubscriptionClient {
	_ = "STUB: not implemented"
	return nil
}

// RegisterSubscription will overwrite an existing subscription.
// Make sure you call findSubscription before this
func (s *sendWorker) RegisterSubscription(clientID ptp.PortIdentity, st ptp.MessageType, sc *SubscriptionClient) {
	_ = "STUB: not implemented"
	return
}

func (s *sendWorker) inventoryClients() { _ = "STUB: not implemented"; return }
