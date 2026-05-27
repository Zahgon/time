//go:build linux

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

package fbclock

/*
#cgo LDFLAGS: -lrt
#cgo amd64 CFLAGS: -msse4.2

#include "fbclock.h" // @oss-only
// @fb-only: #include "time/fbclock/fbclock.h"

#include <stdlib.h>   // for free()
*/
import "C"

func strerror(errCode C.int) string { _ = "STUB: not implemented"; return "" }

// FBClock wraps around fbclock C lib
type FBClock struct {
	cFBClock *C.fbclock_lib
}

// NewFBClockCustom returns new FBClock wrapper with custom path
func NewFBClockCustom(path string) (*FBClock, error) { _ = "STUB: not implemented"; return nil, nil }

// NewFBClock returns new FBClock wrapper
func NewFBClock() (*FBClock, error) { _ = "STUB: not implemented"; return nil, nil }

// NewFBClockV2 returns new FBClock wrapper using v2 data structure
func NewFBClockV2() (*FBClock, error) { _ = "STUB: not implemented"; return nil, nil }

// Close destroys fbclock wrapper
func (f *FBClock) Close() error { _ = "STUB: not implemented"; return nil }

// GetTime returns TrueTime
func (f *FBClock) GetTime() (*TrueTime, error) { _ = "STUB: not implemented"; return nil, nil }

// GetTimeUTC returns TrueTime in UTC
func (f *FBClock) GetTimeUTC() (*TrueTime, error) { _ = "STUB: not implemented"; return nil, nil }
