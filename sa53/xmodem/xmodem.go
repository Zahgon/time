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

package xmodem

import (
	"io"
)

const (
	cSOH    byte = 0x01
	cSTX    byte = 0x02
	cEOT    byte = 0x04
	cACK    byte = 0x06
	cNAK    byte = 0x15
	cPOLL   byte = 0x43
	cCPMEOF byte = 0x1A

	//XModem1KBlockSsize is the size of the block that must be provided
	XModem1KBlockSsize uint16 = 1024
)

// CRC16 calculates CRC16 for data frame
func CRC16(data []byte) uint16 { _ = "STUB: not implemented"; return 0 }

// SendBlock1K is used to send 1K data block over XModem
func SendBlock1K(p io.ReadWriter, block uint8, data []byte, size uint16) error {
	_ = "STUB: not implemented"
	return nil
}

// SendEOT is used to finish the transmission of the data
func SendEOT(p io.ReadWriter) error { _ = "STUB: not implemented"; return nil }
