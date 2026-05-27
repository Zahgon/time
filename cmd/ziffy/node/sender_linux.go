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
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
	"golang.org/x/sys/unix"
)

const (
	// RackMaskBits identifies the rack ipv6 prefix
	RackMaskBits = 64
	// FaceHexaTop is the upper byte of 0xface
	FaceHexaTop = 0xfa
	// FaceHexaBot is the lower byte of 0xface
	FaceHexaBot = 0xce
	// LLDPTypeStr Ether type string
	LLDPTypeStr = "0x88cc"
)

type traceTask struct {
	destinationIP string
	sendingPort   int
	routeID       int
}

// Sender sweeps the network with PTP packets
type Sender struct {
	Config *Config

	icmpConn *net.IPConn

	inputQueue []chan *SwitchTrafficInfo
	icmpDone   chan bool

	rackSwHostname string
}

func prepareTracing(c *Config) []traceTask { _ = "STUB: not implemented"; return nil }

// Start sending PTP packets
func (s *Sender) Start() ([]*PathInfo, error) { _ = "STUB: not implemented"; return nil, nil }

// prepare tasks

// prepare input queue

// start icmp listener

// Waiting for late packets, if any

// Insert late packets into corresponding path
// Fixes the scenario in which packets arrive after traceRoute finished
func (s *Sender) popAllQueue(routes []*PathInfo) { _ = "STUB: not implemented"; return }

func sortSwitchesByHop(swArray []SwitchTrafficInfo) { _ = "STUB: not implemented"; return }

// clearPaths fixes corner case scenarios
func (s *Sender) clearPaths(routes []*PathInfo) []*PathInfo { _ = "STUB: not implemented"; return nil }

// Sort each route. This fixes the scenario where a
// packet with lower hop arrives after a packet with higher hop

// Strip out duplicate ICMP replies to address issue where
// switch sends more than one ICMP Hop Limit Exceeded message with same hop number

func (s *Sender) traceRoute(destinationIP string, sendingPort int, routeID int) (*PathInfo, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// set SO_REUSEPORT so we can trace network path from same source port that ptp4u uses

// Stop incrementing hops when either the max hop count is reached or
// the destination has responded unless continue is specified

// First 2 bits from Traffic Class are unused, so we shift the value 2 bits

// check previous sample for this hop to see if CF was lower.
// this is intended to eliminate use cases where CF has a transient spike
// which when subtracted from CF on subsequent hop can lead to negative values

func (s *Sender) sendEventMsg(p ptp.Packet, ptpConn int, ptpAddr unix.Sockaddr) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *Sender) monitorIcmp(conn net.PacketConn) { _ = "STUB: not implemented"; return }

// handleIcmpPacket is a handler which gets called every time icmp packets arrive
func (s *Sender) handleIcmpPacket(rawPacket []byte, l int, rAddr net.Addr) {
	_ = "STUB: not implemented"
	return
}

// formNewDest generates new ip address using the
// rack prefix /64 of DestinationAddress by adding
// :face:face:0:$i to the ipv6
func formNewDest(c *Config, i int) net.IP { _ = "STUB: not implemented"; return *new(net.IP) }

// add first :face: in the new ipv6

// add second :face: in the new ipv6

// add argument i at the end of the new ipv6

// if rack switch /64 is 2401:db00:251c:2608:: and i is 4
// resulting ip is 2401:db00:251c:2608:face:face:0:4

// rackSwHostname listens to lldp packets from rack switch
func rackSwHostnameMonitor(device string, lldpTimeout time.Duration) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func formSignalingPacket(hop int, routeIndex int) *ptp.Signaling {
	_ = "STUB: not implemented"
	return nil
}
