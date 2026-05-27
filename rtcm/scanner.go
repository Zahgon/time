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

package rtcm

import (
	"bufio"
	"io"
)

// Scanner reads RTCM3 frames from a byte stream. It handles byte-level
// synchronization by scanning for the 0xD3 preamble, validating reserved
// bits and CRC-24Q checksums, and automatically resyncing after corrupted
// or non-RTCM data.
//
// Usage:
//
//	scanner := rtcm.NewScanner(reader)
//	for scanner.Scan() {
//	    frame := scanner.Frame()
//	    // process frame
//	}
//	if err := scanner.Err(); err != nil {
//	    // handle error
//	}
type Scanner struct {
	reader *bufio.Reader
	frame  Frame
	err    error
}

// NewScanner creates a new Scanner that reads RTCM3 frames from r.
func NewScanner(r io.Reader) *Scanner {
	_ = "STUB: not implemented"
	// Buffer must hold at least MaxFrameSize for Peek to work.
	return nil
}

// Scan reads the next RTCM3 frame from the stream. It returns true if a
// frame was successfully read, or false on error or EOF. After Scan returns
// false, the Err method returns any error that occurred (nil on clean EOF).
func (s *Scanner) Scan() bool {
	_ = "STUB: not implemented"

	// Scan for preamble byte. ReadByte consumes it.
	return false
}

// Peek at the rest of the header (2 bytes) without consuming.

// Reserved bits (upper 6 bits of byte after preamble) must be zero.

// Total remaining bytes after preamble: 2 (header rest) + payload + 3 (CRC).

// Peek at the entire frame body (header rest + payload + CRC).

// Frame larger than buffer — skip this preamble.

// Assemble the full frame for validation.

// CRC mismatch or parse error. The preamble was already consumed
// by ReadByte, and the peeked bytes remain in the buffer.
// Continue scanning for the next preamble.

// Frame is valid — consume the peeked bytes.

// Frame returns the most recently scanned frame. It is only valid after
// Scan returns true.
func (s *Scanner) Frame() Frame {
	_ = "STUB: not implemented"

	// Err returns the first non-EOF error encountered by the Scanner.
	return *new(Frame)
}

func (s *Scanner) Err() error { _ = "STUB: not implemented"; return nil }
