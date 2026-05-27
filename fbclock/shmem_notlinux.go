//go:build !linux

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

import (
	"os"
	"unsafe"
)

const PTPPath = "/dev/null"

const (
	shmDataSize   = 48 // sizeof(fbclock_shmdata): 8 (atomic_uint64) + 40 (fbclock_clockdata)
	shmDataV2Size = 64 // sizeof(fbclock_shmdata_v2): 8 (atomic_uint64) + 56 (fbclock_clockdata_v2)
	shmPath       = "/run/fbclock_data_v1"
	shmPathV2     = "/run/fbclock_data_v2"
	maxReadTries  = 1000
)

// OpenShm opens a shared memory file
func OpenShm(path string, flags int, permissions os.FileMode) (*Shm, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// OpenFBClockShmCustom returns opened POSIX shared mem used by fbclock
func OpenFBClockShmCustom(path string) (*Shm, error) { _ = "STUB: not implemented"; return nil, nil }

// OpenFBClockShmCustomVer returns opened POSIX shared mem used by fbclock
func OpenFBClockShmCustomVer(path string, version int) (*Shm, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// OpenFBClockSHM returns opened POSIX shared mem used by fbclock
func OpenFBClockSHM() (*Shm, error) { _ = "STUB: not implemented"; return nil, nil }

// OpenFBClockSHMv2 returns opened POSIX shared mem used by fbclock
func OpenFBClockSHMv2() (*Shm, error) { _ = "STUB: not implemented"; return nil, nil }

// MmapShmpData mmaps open file as fbclock shared memory
func MmapShmpData(fd uintptr) (unsafe.Pointer, error) {
	_ = "STUB: not implemented"
	return *new(unsafe.Pointer), nil
}

// MmapShmpDataV2 mmaps open file as fbclock v2 shared memory
func MmapShmpDataV2(fd uintptr) (unsafe.Pointer, error) {
	_ = "STUB: not implemented"
	return *new(unsafe.Pointer), nil
}

func clockDataCRC(d *[40]byte) uint64 { _ = "STUB: not implemented"; return 0 }

// StoreFBClockData writes fbclock data to shared memory via mmap
func StoreFBClockData(fd uintptr, d Data) error { _ = "STUB: not implemented"; return nil }

// ReadFBClockData reads Data from mmaped fbclock shared memory
func ReadFBClockData(shmp unsafe.Pointer) (*Data, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// StoreFBClockDataV2 writes fbclock v2 data to shared memory via mmap using seqlock
func StoreFBClockDataV2(fd uintptr, d DataV2) error { _ = "STUB: not implemented"; return nil }

// ReadFBClockDataV2 reads DataV2 from mmaped fbclock shared memory using seqlock
func ReadFBClockDataV2(shmp unsafe.Pointer) (*DataV2, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
