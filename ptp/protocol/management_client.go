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

package protocol

// management client is used to talk to (presumably local) PTP server using Management packets

import (
	"io"
)

// MgmtClient talks to ptp server over unix socket
type MgmtClient struct {
	Connection   io.ReadWriter
	Sequence     uint16
	DomainNumber uint8
}

// SetDomainNumber sets the domain number for the client
func (c *MgmtClient) SetDomainNumber(domainNumber uint8) { _ = "STUB: not implemented"; return }

// SendPacket sends packet, incrementing sequence counter and sets the domain number
func (c *MgmtClient) SendPacket(packet *Management) error { _ = "STUB: not implemented"; return nil }

// Communicate sends the management the packet, parses response into something usable
func (c *MgmtClient) Communicate(packet *Management) (*Management, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ParentDataSet sends PARENT_DATA_SET request and returns response
func (c *MgmtClient) ParentDataSet() (*ParentDataSetTLV, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// DefaultDataSet sends DEFAULT_DATA_SET request and returns response
func (c *MgmtClient) DefaultDataSet() (*DefaultDataSetTLV, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// CurrentDataSet sends CURRENT_DATA_SET request and returns response
func (c *MgmtClient) CurrentDataSet() (*CurrentDataSetTLV, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// ClockAccuracy sends CLOCK_ACCURACY request and returns response
func (c *MgmtClient) ClockAccuracy() (*ClockAccuracyTLV, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
