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
	"io"

	"github.com/facebook/time/ntp/control"
)

var vnMode = control.MakeVnMode(3, control.Mode)

type ntpClient interface {
	Communicate(packet *control.NTPControlMsgHead) (*control.NTPControlMsg, error)
	CommunicateWithData(packet *control.NTPControlMsgHead, data []uint8) (*control.NTPControlMsg, error)
}

// NTPCheck gathers NTP stats using UDP network client
type NTPCheck struct {
	Client ntpClient
}

func (n *NTPCheck) getReadStatusPacket() *control.NTPControlMsgHead {
	_ = "STUB: not implemented"
	return nil
}

// This is a 00, then three-bit integer indicating the NTP version number, currently three, then
// a three-bit integer indicating the mode. It must have the value 6, indicating an NTP control message.

// Response Bit, Error Bit and More bit set to zero, Operation Code set to 1 (read status command/response)

func (n *NTPCheck) getReadVariablesPacket(associationID uint16) *control.NTPControlMsgHead {
	_ = "STUB: not implemented"
	return nil
}

// This is a 00, then three-bit integer indicating the NTP version number, currently three, then
// a three-bit integer indicating the mode. It must have the value 6, indicating an NTP control message.

// Response Bit, Error Bit and More bit set to zero, Operation Code set to 2 (read variables command/response)

// ReadStatus sends Read Status packet and returns response packet
func (n *NTPCheck) ReadStatus() (*control.NTPControlMsg, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ReadVariables sends Read Variables packet for associationID.
// associationID set to 0 means 'read local system variables'
func (n *NTPCheck) ReadVariables(associationID uint16) (*control.NTPControlMsg, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ReadServerVariables sends Read Variables packet asking for server vars and returns response packet
func (n *NTPCheck) ReadServerVariables() (*control.NTPControlMsg, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ntpd for some reason requires all those fields to be present in request (order doesn't matter though)

// Run is the main method of NTPCheck and it fetches all information to return NTPCheckResult.
// Essentially we request system status that contains list of peers, and then request variables
// for our server and each peer individually.
func (n *NTPCheck) Run() (*NTPCheckResult, error) { _ = "STUB: not implemented"; return nil, nil }

// ServerStats return server stats
func (n *NTPCheck) ServerStats() (*ServerStats, error) { _ = "STUB: not implemented"; return nil, nil }

// NewNTPCheck is a constructor for NTPCheck
func NewNTPCheck(conn io.ReadWriter) *NTPCheck { _ = "STUB: not implemented"; return nil }
