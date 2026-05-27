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

// Package leapsectz is a utility package for obtaining leap second
// information from the system timezone database
package leapsectz

import (
	"errors"
	"io"
	"time"
)

// leapFile is a file containing leap second information
var leapFile = "/usr/share/zoneinfo/right/UTC"

// LeapFile returns the current default leap second file path
func LeapFile() string {
	_ = "STUB: not implemented"

	// SetLeapFile overrides the default leap second file path. Pass "" to reset.
	return ""
}

func SetLeapFile(path string) { _ = "STUB: not implemented"; return }

var errBadData = errors.New("malformed time zone information")
var errUnsupportedVersion = errors.New("unsupported version")
var errNoLeapSeconds = errors.New("no leap seconds information found")

// LeapSecond represents a leap second
type LeapSecond struct {
	Tleap uint64
	Nleap int32
}

// Header represents file header structure. Fields names are copied from doc
type Header struct {
	// A four-octet unsigned integer specifying the number of UTC/local indicators contained in the body.
	IsUtcCnt uint32
	// A four-octet unsigned integer specifying the number of standard/wall indicators contained in the body.
	IsStdCnt uint32
	// A four-octet unsigned integer specifying the number of leap second records contained in the body.
	LeapCnt uint32
	// A four-octet unsigned integer specifying the number of transition times contained in the body.
	TimeCnt uint32
	// A four-octet unsigned integer specifying the number of local time type Records contained in the body - MUST NOT be zero.
	TypeCnt uint32
	// A four-octet unsigned integer specifying the total number of octets used by the set of time zone designations contained in the body.
	CharCnt uint32
}

// Time returns when the leap second event occurs
func (l LeapSecond) Time() time.Time { _ = "STUB: not implemented"; return *new(time.Time) }

// Parse returns the list of leap seconds from srcfile. Pass "" to use default file
func Parse(srcfile string) ([]LeapSecond, error) { _ = "STUB: not implemented"; return nil, nil }

// Latest returns the latest leap second from srcfile. Pass "" to use default file
func Latest(srcfile string) (*LeapSecond, error) { _ = "STUB: not implemented"; return nil, nil }

func parseVx(r io.Reader) ([]LeapSecond, error) { _ = "STUB: not implemented"; return nil, nil }

// 4-byte magic "TZif"

// 1-byte version, then 15 bytes of padding

// skip uninteresting data:
//  tzh_timecnt (char [4] or char [8] for ver 2)s  coded transition times a la time(2)
//  tzh_timecnt (unsigned char)s types of local time starting at above
//  tzh_typecnt repetitions of
//   one (char [4])  coded UT offset in seconds
//   one (unsigned char) used to set tm_isdst
//   one (unsigned char) that's an abbreviation list index
//  tzh_charcnt (char)s  '\0'-terminated zone abbreviations

// if it's first part of two parts file (version 2 or 3)
// then skip it completely

// calculate the amount of bytes to skip after reading leap seconds array

// we need to skip the rest of the data

func prepareHeader(ver byte, lsCnt int, name string) []byte { _ = "STUB: not implemented"; return nil }

//mandatory >0

func writePreData(f io.Writer, name string) error {
	_ = "STUB: not implemented"
	// we have zero-sized transition times array - skip it
	return nil
}

// one mandatory "local time type Record"

// null terminated string of time zone

func writePostData(f io.Writer) error { _ = "STUB: not implemented"; return nil }

// Write dumps arrays of leap seconds into file with newly created header
func Write(f io.Writer, ver byte, ls []LeapSecond, name string) error {
	_ = "STUB: not implemented"
	return nil
}

// prepare header which will be reused in case of version 2

// Write prepared header

// data before array of leap seconds

// array of leap seconds

// write data after leap seconds array

// now we have to write version 2 part of file
// prepared header could be reused

// data before array of leap seconds

// array of leap seconds version 2

// write data after leap seconds array

// and now we have to write POSIZ TZ string along with new line separators
// usually it's the same string as in the header
