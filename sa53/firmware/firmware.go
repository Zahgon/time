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

package firmware

import (
	"os"
)

// Firmware represents firmware file
type Firmware struct {
	filename string
	fd       *os.File
	size     int64
	fwMajor  int
	fwMinor  int
	fwPatch  int
	fwCommit string
}

const fwFooterFormat string = "?v=V%d.%d.%d.%8s"

// Open is to open firmware file and create structure
func Open(filename string) (*Firmware, error) { _ = "STUB: not implemented"; return nil, nil }

// Size returns the size of the firmware file
func (f *Firmware) Size() int64 {
	_ = "STUB: not implemented"

	// Close is to close firmware file
	return 0
}

func (f *Firmware) Close() { _ = "STUB: not implemented"; return }

func (f *Firmware) parseFooter(footer string) error { _ = "STUB: not implemented"; return nil }

// ParseVersion finds metadata in the end of the file and parses versions
func (f *Firmware) ParseVersion() error { _ = "STUB: not implemented"; return nil }

// FormatFWVersion return string representation of firmware version
func (f *Firmware) FormatFWVersion() string { _ = "STUB: not implemented"; return "" }

// Version returns firmware as an int value
func (f *Firmware) Version() int { _ = "STUB: not implemented"; return 0 }

// Read implements reader interface
func (f *Firmware) Read(b []byte) (int, error) { _ = "STUB: not implemented"; return 0, nil }
