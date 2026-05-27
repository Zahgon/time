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

package control

// Mode is NTP Control operation mode code
const Mode = 6

// Supported operation codes
const (
	OpReadStatus    = 1
	OpReadVariables = 2
)

// NormalizeData turns bytes that contain kv ASCII string info a map[string]string
func NormalizeData(data []byte) (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// NTPControlMsgHead structure is described in NTPv3 RFC1305 Appendix B. NTP Control Messages.
// We don't have Data defined here as data size is variable and binary package
// simply doesn't support reading or writing structs with non-fixed fields.
type NTPControlMsgHead struct {
	// 0: 00 Version(3bit) Mode(3bit)
	VnMode uint8
	// 1: Response Error More Operation(5bit)
	REMOp uint8
	// 2-3: Sequence (16bit)
	Sequence uint16
	// 4-5: Status (16bit)
	Status uint16
	// 6-7: Association ID (16bit)
	AssociationID uint16
	// 8-9: Offset (16bit)
	Offset uint16
	// 10-11: Count (16bit)
	Count uint16
	// 12+: Data (up to 468 bits)
	// then goes [468]uint8 of data that we have in NTPControlMsg
}

// NTPControlMsg is just a NTPControlMsgHead with data.
type NTPControlMsg struct {
	NTPControlMsgHead
	Data []uint8
}

// LeapDesc stores human-readable descriptions of LI (leap indicator) field
var LeapDesc = [4]string{"none", "add_sec", "del_sec", "alarm"}

// ClockSourceDesc stores human-readable descriptions of ClockSource field
var ClockSourceDesc = [10]string{
	"unspec",     // 00
	"pps",        // 01
	"lf_radio",   // 02
	"hf_radio",   // 03
	"uhf_radio",  // 04
	"local",      // 05
	"ntp",        // 06
	"other",      // 07
	"wristwatch", // 08
	"telephone",  // 09
}

// SystemEventDesc stores human-readable descriptions of SystemEvent field
var SystemEventDesc = [17]string{
	"unspecified",             // 00
	"freq_not_set",            // 01
	"freq_set",                // 02
	"spike_detect",            // 03
	"freq_mode",               // 04
	"clock_sync",              // 05
	"restart",                 // 06
	"panic_stop",              // 07
	"no_system_peer",          // 08
	"leap_armed",              // 09
	"leap_disarmed",           // 0a
	"leap_event",              // 0b
	"clock_step",              // 0c
	"kern",                    // 0d
	"TAI...",                  // 0e
	"stale leapsecond values", // 0f
	"clockhop",                // 10
}

// FlashDescMap maps bit mask with corresponding flash status
var FlashDescMap = map[uint16]string{
	0x0001: "pkt_dup",
	0x0002: "pkt_bogus",
	0x0004: "pkt_unsync",
	0x0008: "pkt_denied",
	0x0010: "pkt_auth",
	0x0020: "pkt_stratum",
	0x0040: "pkt_header",
	0x0080: "pkt_autokey",
	0x0100: "pkt_crypto",
	0x0200: "peer_stratum",
	0x0400: "peer_dist",
	0x0800: "peer_loop",
	0x1000: "peer_unreach",
}

// ReadFlashStatusWord returns list of flashers (as strings) decoded from flash status word
func ReadFlashStatusWord(flash uint16) []string { _ = "STUB: not implemented"; return nil }

// SystemStatusWord stores parsed SystemStatus 16bit word.
type SystemStatusWord struct {
	LI                 uint8
	ClockSource        uint8
	SystemEventCounter uint8
	SystemEventCode    uint8
}

// Word encodes SystemStatusWord as uint16 word
func (ssw *SystemStatusWord) Word() uint16 { _ = "STUB: not implemented"; return 0 }

// ReadSystemStatusWord transforms SystemStatus 16bit word into usable struct.
func ReadSystemStatusWord(b uint16) *SystemStatusWord { _ = "STUB: not implemented"; return nil }

// first 2 bits
// next 6 bits
// 4 bits
// last 4 bits

// PeerStatus word decoded. Sadly values used by ntpd are different from RFC for v2 and v3 of NTP.
// Actual values are from http://doc.ntp.org/4.2.6/decode.html#peer
type PeerStatus struct {
	Broadcast   bool
	Reachable   bool
	AuthEnabled bool
	AuthOK      bool
	Configured  bool
}

// Byte encodes PeerStatus as uint8
func (ps *PeerStatus) Byte() uint8 { _ = "STUB: not implemented"; return 0 }

// Here go peer selection statuses, as described in http://doc.ntp.org/current-stable/decode.html#peer
const (
	// SelReject means peer is discarded as not valid (TEST10-TEST13)
	SelReject uint8 = 0
	// SelFalseTick means peer is discarded by intersection algorithm
	SelFalseTick uint8 = 1
	// SelExcess means peer is discarded by table overflow (not used)
	SelExcess uint8 = 2
	// SelOutlier means peer is discarded by the cluster algorithm
	SelOutlier uint8 = 3
	// SelCandidate means peer is included by the combine algorithm
	SelCandidate uint8 = 4
	// SelBackup means peer is a backup (more than tos maxclock sources)
	SelBackup uint8 = 5
	// SelSYSPeer means peer is a system peer (main synchronization source)
	SelSYSPeer uint8 = 6
	// SelPPSPeer means peer is a PPS peer (when the prefer peer is valid)
	SelPPSPeer uint8 = 7
)

// PeerSelect maps PeerSelection uint8 to human-readable string taken from http://doc.ntp.org/4.2.6/decode.html#peer
var PeerSelect = [8]string{"reject", "falsetick", "excess", "outlyer", "candidate", "backup", "sys.peer", "pps.peer"}

// ReadPeerStatus transforms PeerStatus 8bit flag into usable struct
func ReadPeerStatus(b uint8) PeerStatus {
	_ = "STUB: not implemented"
	// 5 bit code with bits assigned different meanings
	return *new(PeerStatus)
}

// PeerStatusWord stores parsed PeerStatus 16bit word.
type PeerStatusWord struct {
	PeerStatus       PeerStatus
	PeerSelection    uint8
	PeerEventCounter uint8
	PeerEventCode    uint8
}

// Word encodes PeerStatusWord as uint16 word
func (psw *PeerStatusWord) Word() uint16 { _ = "STUB: not implemented"; return 0 }

// ReadPeerStatusWord transforms PeerStatus 16bit word into usable struct
func ReadPeerStatusWord(b uint16) *PeerStatusWord { _ = "STUB: not implemented"; return nil }

// first 5 bits

// 3 bits
// 4 bits
// last 4 bits

// MakeVnMode composes uint8 with version and mode bits set
func MakeVnMode(version int, mode int) uint8 { _ = "STUB: not implemented"; return 0 }

// MakeREMOp composes uint8 with response error and more bits set, combined with operation code
func MakeREMOp(response, err, more bool, op int) uint8 { _ = "STUB: not implemented"; return 0 }

// GetVersion gets int version from Version+Mode 8bit word
func (n NTPControlMsgHead) GetVersion() int { _ = "STUB: not implemented"; return 0 }

// get 3 bits offset by 3 bits

// GetMode gets int mode from Version+Mode 8bit word
func (n NTPControlMsgHead) GetMode() int { _ = "STUB: not implemented"; return 0 }

// get last 3 bits

// IsResponse returns true if packet is a response
func (n NTPControlMsgHead) IsResponse() bool { _ = "STUB: not implemented"; return false }

// response, bit 7

// HasError returns true if packet has error flag set
func (n NTPControlMsgHead) HasError() bool { _ = "STUB: not implemented"; return false }

// error flag, bit 6

// HasMore returns true if packet has More flag set
func (n NTPControlMsgHead) HasMore() bool { _ = "STUB: not implemented"; return false }

// more flag, bit 5

// GetOperation returns int operation extracted from REMOp 8bit word
func (n NTPControlMsgHead) GetOperation() uint8 {
	_ = "STUB: not implemented"
	// last 5 bits
	return 0
}

// GetSystemStatus returns parsed SystemStatusWord struct if present
func (n NTPControlMsg) GetSystemStatus() (*SystemStatusWord, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetPeerStatus returns parsed PeerStatusWord struct if present
func (n NTPControlMsg) GetPeerStatus() (*PeerStatusWord, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// GetAssociations returns map of PeerStatusWord, basically peer information.
func (n NTPControlMsg) GetAssociations() (map[uint16]*PeerStatusWord, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// 2 uint16 encoded as 4 bytes
// uint16 from 2 uint8
// ditto

// GetAssociationInfo returns parsed normalized variables if present
func (n NTPControlMsg) GetAssociationInfo() (map[string]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
