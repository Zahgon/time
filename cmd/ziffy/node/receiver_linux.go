//go:build linux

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

package node

import (
	"net"
	"sync"
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
	"github.com/google/gopacket"
)

const (
	// Promiscuous sets the pcap handle promiscuous flag
	Promiscuous = false
	// RecvTimeout sets the resolution for the listener
	RecvTimeout = 1 * time.Microsecond
	// SnapshotLen sets max length of packets
	SnapshotLen = 1024
)

// Receiver listens for PTP packets
type Receiver struct {
	Config *Config

	runningHandlers int
	sync.Mutex

	icmpConn net.PacketConn
}

// Start listens for PTP packets and reply to sender
func (r *Receiver) Start() error { _ = "STUB: not implemented"; return nil }

func (r *Receiver) incRunningHandlers() bool { _ = "STUB: not implemented"; return false }

func (r *Receiver) decRunningHandlers() bool { _ = "STUB: not implemented"; return false }

func (r *Receiver) handlePacket(rawPacket gopacket.Packet) { _ = "STUB: not implemented"; return }

// sendResponse sends ICMPTypeTimeExceeded to sender
func (r *Receiver) sendResponse(sourceIP string, rawPacket gopacket.Packet) error {
	_ = "STUB: not implemented"
	return nil
}

// parseSyncPacket parses SYNC/DELAY_REQ packets and returns the packet, source IP and source port
func parseSyncPacket(packet gopacket.Packet) (*ptp.SyncDelayReq, string, string, error) {
	_ = "STUB: not implemented"
	return nil, "", "", nil
}
