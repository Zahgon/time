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

#include "fbclock.h" // @oss-only
// @fb-only: #include "time/fbclock/fbclock.h"

#include <stdlib.h>   // for free()
#include <sys/stat.h> // For mode constants
#include <fcntl.h>    // For O_* constants
#include <unistd.h>   // for ftruncate

*/
import "C"

import (
	"os"
	"unsafe"
)

// PTPPath is the path we set for PTP device
const PTPPath = C.FBCLOCK_PTPPATH

// OpenShm opens POSIX shared memory
func OpenShm(path string, flags int, permissions os.FileMode) (*Shm, error) {
	_ = "STUB: not implemented"

	// store old umask, set it to 0.
	// otherwise our creating flags might be affected by umask
	// and shmem won't be readable by all users.
	return nil, nil
}

// make sure we return umask back to original value

// OpenFBClockShmCustom returns opened POSIX shared mem used by fbclock,
// with custom path and version specified
func OpenFBClockShmCustom(path string) (*Shm, error) { _ = "STUB: not implemented"; return nil, nil }

// OpenFBClockShmCustomVer returns opened POSIX shared mem used by fbclock,
// with custom path and version specified
func OpenFBClockShmCustomVer(path string, version int) (*Shm, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// OpenFBClockSHM returns opened POSIX shared mem used by fbclock
func OpenFBClockSHM() (*Shm, error) { _ = "STUB: not implemented"; return nil, nil }

// OpenFBClockSHMv2 returns opened POSIX shared mem used by fbclock
func OpenFBClockSHMv2() (*Shm, error) { _ = "STUB: not implemented"; return nil, nil }

// StoreFBClockData will store fbclock data in shared mem,
// fd param should be open file descriptor of that shared mem.
func StoreFBClockData(fd uintptr, d Data) error { _ = "STUB: not implemented"; return nil }

// fbclock_clockdata_store_data comes from fbclock.c

// MmapShmpData mmaps open file as fbclock shared memory. Used in tests only.
func MmapShmpData(fd uintptr) (unsafe.Pointer, error) {
	_ = "STUB: not implemented"
	return *new(unsafe.Pointer), nil
}

// ReadFBClockData will read Data from mmaped fbclock shared memory. Used in tests only
func ReadFBClockData(shmp unsafe.Pointer) (*Data, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// fbclock_clockdata_load_data comes from fbclock.c

// MmapShmpDataV2 mmaps open file as fbclock shared memory. Used in tests only.
func MmapShmpDataV2(fd uintptr) (unsafe.Pointer, error) {
	_ = "STUB: not implemented"
	return *new(unsafe.Pointer), nil
}

// StoreFBClockDataV2 will store fbclock data in shared mem,
// fd param should be open file descriptor of that shared mem.
func StoreFBClockDataV2(fd uintptr, d DataV2) error { _ = "STUB: not implemented"; return nil }

// fbclock_clockdata_store_data comes from fbclock.c

// ReadFBClockDataV2 will read Data from mmaped fbclock shared memory. Used in tests only
func ReadFBClockDataV2(shmp unsafe.Pointer) (*DataV2, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// fbclock_clockdata_load_data comes from fbclock.c
