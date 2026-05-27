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

package checker

import (
	"github.com/facebook/time/ntp/chrony"
	"github.com/facebook/time/ntp/control"
)

// Peer contains parsed information from Peer Variables and peer status word, as described in http://doc.ntp.org/current-stable/ntpq.html
type Peer struct {
	// from PeerStatusWord
	Configured   bool
	AuthPossible bool
	Authentic    bool
	Reachable    bool
	Broadcast    bool
	Selection    uint8
	Condition    string
	// from variables
	SRCAdr     string
	SRCPort    int
	Hostname   string
	DSTAdr     string
	DSTPort    int
	Leap       int
	Stratum    int
	Precision  int
	RootDelay  float64
	RootDisp   float64
	RefID      string
	RefTime    string
	Reach      uint8
	Unreach    int
	HMode      int
	PMode      int
	HPoll      int
	PPoll      int
	Headway    int
	Flash      uint16
	Flashers   []string
	Offset     float64
	Delay      float64
	Dispersion float64
	Jitter     float64
	Xleave     float64
	Rec        string
	FiltDelay  string
	FiltOffset string
	FiltDisp   string
	NoSelect   bool
}

// sanityCheckPeerVars checks if we parsed enough info from NTPD response
func sanityCheckPeerVars(p *Peer) error { _ = "STUB: not implemented"; return nil }

// GetSyncSource returns human readable representation of sync source address for remote, 4 rune word for local
func GetSyncSource(p *Peer, clockSource string) string { _ = "STUB: not implemented"; return "" }

// NewPeerFromNTP constructs Peer from NTPControlMsg packet
func NewPeerFromNTP(p *control.NTPControlMsg) (*Peer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// data comes as k=v pairs in packet, and those kv pairs are parsed by GetAssociationInfo.
// If data is severely corrupted GetAssociationInfo will return error.
// It's ok to have some fields missing, thus we don't check for errors below.

// from PeerStatusWord

// from variables

// that's how noselect peers are visible in sources

// this mapping is not 100% correct, but fits the purpose of the tool
var chronyToPeerSelection = map[chrony.SourceStateType]uint8{
	chrony.SourceStateSync:        control.SelSYSPeer,
	chrony.SourceStateUnreach:     control.SelReject, // not a direct mapping
	chrony.SourceStateFalseTicker: control.SelFalseTick,
	chrony.SourceStateJittery:     control.SelReject, // ditto
	chrony.SourceStateCandidate:   control.SelCandidate,
	chrony.SourceStateOutlier:     control.SelOutlier,
}

// NewPeerFromChrony constructs Peer from three chrony packets
func NewPeerFromChrony(s *chrony.ReplySourceData, p *chrony.NTPData, n *chrony.ReplyNTPSourceName) (*Peer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// clear auth and interleaved flag

// don't report all flashers if peer is unreachable

// negate bits as original NTPD flashers have opposite meaning

// all NTP measures are in ms, and chrony reports all in seconds, thus secToMS everywhere

// all 8 attempts

// sourceData offset and NTPData offset sign has opposite meaning

// that's how noselect peers are visible in sources. Ideally we'd rather use Chrony SelectData, but it's not part of public API.

// populate data from ntpdata struct

// best approx we have

// no need for sanity check as we are not parsing k=v pairs in case of chrony proto
