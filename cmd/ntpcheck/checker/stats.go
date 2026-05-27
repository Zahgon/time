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

// NTPStats are metrics for upstream reporting
type NTPStats struct {
	PeerDelay             float64 `json:"ntp.peer.delay"`                      // sys.peer delay in ms
	PeerPoll              int     `json:"ntp.peer.poll"`                       // sys.peer poll in seconds
	PeerJitter            float64 `json:"ntp.peer.jitter"`                     // sys.peer jitter in ms
	PeerOffset            float64 `json:"ntp.peer.offset"`                     // sys.peer offset in ms
	PeerStratum           int     `json:"ntp.peer.stratum"`                    // sys.peer stratum
	Frequency             float64 `json:"ntp.sys.frequency"`                   // clock frequency in PPM
	Offset                float64 `json:"ntp.sys.offset"`                      // tracking clock offset in MS
	RootDelay             float64 `json:"ntp.sys.root_delay"`                  // tracking root delay in MS
	StatError             bool    `json:"ntp.stat.error"`                      // error reported in Leap Status
	Correction            float64 `json:"ntp.correction"`                      // current correction
	PeerCount             int     `json:"ntp.peer.count"`                      // number of upstream peers
	OffsetComparedToPeers float64 `json:"ntp.sys.offset_selected_vs_peers_ms"` // sys peer offset vs median peer offset in ms
}

type averages struct {
	delay   float64
	jitter  float64
	offset  float64
	poll    uint
	stratum int
}

func peersAverages(peers []*Peer) (*averages, error) {
	_ = "STUB: not implemented"
	// calculate averages
	return nil, nil
}

func medianOffset(peers []*Peer) float64 { _ = "STUB: not implemented"; return 0 }

// NewNTPStats constructs NTPStats from NTPCheckResult
func NewNTPStats(r *NTPCheckResult) (*NTPStats, error) { _ = "STUB: not implemented"; return nil, nil }

// get averages from non-sys peers

// hpoll and ppoll are stored in seconds as a power of two

// that's how ntpstat defines unsynchronized
