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

// NTPCheckResult represents result of NTPCheck run populated with information about the server and its peers.
type NTPCheckResult struct {
	// parsed from SystemStatusWord
	LI          uint8
	LIDesc      string
	ClockSource string
	Correction  float64
	Event       string
	EventCount  uint8
	// data parsed from System Variables
	SysVars *SystemVariables
	// map of peers with data from PeerStatusWord and Peer Variables
	Peers map[uint16]*Peer
}

// FindSysPeer returns sys.peer (main source of NTP information for server)
func (r *NTPCheckResult) FindSysPeer() (*Peer, error) { _ = "STUB: not implemented"; return nil, nil }

// FindGoodPeers returns list of peers suitable for synchronization
func (r *NTPCheckResult) FindGoodPeers() ([]*Peer, error) {
	_ = "STUB: not implemented"
	return nil,

		// see http://doc.ntp.org/current-stable/decode.html#peer for reference
		nil
}

// FindNoSelectPeers returns list of peers in noselect state
func (r *NTPCheckResult) FindNoSelectPeers() ([]*Peer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// FindAcceptableNonSysPeers returns list of peers suitable for checking time with excluding sys.peer
func (r *NTPCheckResult) FindAcceptableNonSysPeers() ([]*Peer, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NewNTPCheckResult returns new instance of NewNTPCheckResult
func NewNTPCheckResult() *NTPCheckResult { _ = "STUB: not implemented"; return nil }
