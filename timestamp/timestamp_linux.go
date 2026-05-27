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

package timestamp

import (
	"encoding/binary"
	"errors"
	"net"
	"time"

	"golang.org/x/sys/unix"
)

// unix.Cmsghdr size differs depending on platform
var socketControlMessageHeaderOffset = binary.Size(unix.Cmsghdr{})

var timestamping = unix.SO_TIMESTAMPING_NEW

// ErrNoTimestamp is returned when no timestamp is found in the socket control message
var ErrNoTimestamp = errors.New("failed to find timestamp in socket control message")

func init() {
	// if kernel is older than 5, it doesn't support unix.SO_TIMESTAMPING_NEW
	var uname unix.Utsname
	if err := unix.Uname(&uname); err == nil {
		if uname.Release[0] < '5' {
			// reading such timestamps on 32bit machines will not work, but we can't support everything
			timestamping = unix.SO_TIMESTAMPING
		}
	}
}

/*
scmDataToTime parses SocketControlMessage Data field into time.Time.
The structure can return up to three timestamps. This is a legacy
feature. Only one field is non-zero at any time. Most timestamps
are passed in ts[0]. Hardware timestamps are passed in ts[2].
*/
func scmDataToTime(data []byte) (ts time.Time, err error) {
	_ = "STUB: not implemented"
	// 2 x 64bit ints
	return *new(time.Time), nil
}

// first, try to use hardware timestamps

// if hw timestamps aren't present, use software timestamps
// we can't use ts.IsZero because for some crazy reason timestamp parsed using time.Unix()
// reports IsZero() == false, even if seconds and nanoseconds are zero.

// scmDataToSeqID parses SocketControlMessage Data field to get the SequenceID
func scmDataToSeqID(data []byte) (seqID uint32, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

// byteToTime converts bytes into a timestamp
func byteToTime(data []byte) (time.Time, error) {
	_ = "STUB: not implemented"
	// __kernel_timespec from linux/time_types.h
	// can't use unix.Timespec which is old timespec that uses 32bit ints on 386 platform.
	return *new(time.Time), nil
}

func ioctlHWTimestampCaps(fd int, ifname string) (int32, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func ioctlTimestamp(fd int, ifname string, filter int32) error {
	_ = "STUB: not implemented"
	return nil
}

// for the loopback interface

// now check if it matches what we want

// set to desired values

// EnableSWTimestampsRx enables SW RX timestamps on the socket
func EnableSWTimestampsRx(connFd int) error { _ = "STUB: not implemented"; return nil }

// Allow reading of SW timestamps via socket

// EnableRXQueueOverflow enables SO_RXQ_OVFL socket option to receive
// drop count in control messages
func EnableRXQueueOverflow(connFd int) error { _ = "STUB: not implemented"; return nil }

// EnableSWTimestamps enables SW timestamps (TX and RX) on the socket
func EnableSWTimestamps(connFd int) error { _ = "STUB: not implemented"; return nil }

// Makes the kernel return the timestamp as a cmsg alongside an empty packet, as opposed to alongside the original packet.
// Allow reading of SW timestamps via socket

// EnableHWTimestamps enables HW timestamps (TX and RX) on the socket
func EnableHWTimestamps(connFd int, iface *net.Interface) error {
	_ = "STUB: not implemented"
	return nil
}

// Enable hardware timestamp capabilities on socket

// Makes the kernel return the timestamp as a cmsg with a unique ID in second cmsg to identify the SYNC packet that the timestamp is associated with

// Makes the kernel return the timestamp as a cmsg alongside an empty packet, as opposed to alongside the original packet

// Allow reading of HW timestamps via socket

// Bind socket to the interface

// EnableHWTimestampsRx enables HW RX timestamps on the socket
func EnableHWTimestampsRx(connFd int, iface *net.Interface) error {
	_ = "STUB: not implemented"
	return nil
}

// Enable hardware timestamp capabilities on socket

// Allow reading of HW timestamps via socket

// SeqIDSocketControlMessage encodes the SequenceID into a socket control message
// and specifies SCM_TS_OPT_ID as the Control Message Header type
func SeqIDSocketControlMessage(seqID uint32, soob []byte) { _ = "STUB: not implemented"; return }

func waitForHWTS(connFd int) error {
	_ = "STUB: not implemented"
	// Wait until TX timestamp is ready
	return nil
}

//nolint:gosec // fd is always small

// recvoob receives only OOB message from the socket
// This is used for TX timestamp read of MSG_ERRQUEUE where we couldn't care less about other data.
// This is partially based on Recvmsg
// https://github.com/golang/go/blob/2ebe77a2fda1ee9ff6fd9a3e08933ad1ebaea039/src/syscall/syscall_linux.go#L647
func recvoob(connFd int, oob []byte) (oobn int, err error) {
	_ = "STUB: not implemented"
	return 0, nil
}

//nolint:gosec // fd is always small

// Controllen is bounded by len(oob) we passed to SetControllen

// socketControlMessageTimestamp is a very optimised version of ParseSocketControlMessage
// https://github.com/golang/go/blob/2ebe77a2fda1ee9ff6fd9a3e08933ad1ebaea039/src/syscall/sockcmsg_unix.go#L40
// which only parses the timestamp message type
func socketControlMessageTimestamp(b []byte, boob int) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

//#nosec G115

// depending on the kernel version, when we ask for SO_TIMESTAMPING_NEW we still might get messages with type SO_TIMESTAMPING

// socketControlMessageDrops parses SocketControlMessage for drops count
// drops are provided by SO_RXQ_OVFL control message when enabled
func socketControlMessageDrops(b []byte, boob int) uint32 { _ = "STUB: not implemented"; return 0 }

//#nosec G115

// socketControlMessageSeqIDTimestamp parses SocketControlMessage Data field into time.Time and returns it
func socketControlMessageSeqIDTimestamp(b []byte, tboob int, seqID uint32) (time.Time, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), nil
}

//#nosec G115

// ReadTXtimestampBuf returns HW TX timestamp, needs to be provided 2 buffers which all can be re-used after ReadTXtimestampBuf finishes.
func ReadTXtimestampBuf(connFd int, oob, toob []byte) (time.Time, int, error) {
	_ = "STUB: not implemented"
	// Accessing hw timestamp
	return *new(time.Time), 0, nil
}

// Sometimes we end up with more than 1 TX TS in the buffer.
// We need to empty it and completely otherwise we end up with a shifted queue read:
// Sync is out -> read TS from the previous Sync
// Because we always perform at least 2 tries we start with 0 so on success we are at 1.

// Wait for the poll event, ignore the error

// We've already seen the valid TX TS and now we have an empty queue.
// All good

// Keep looking for a valid TX TS

// We found a valid TX TS. Still check more if there is a newer one

// ReadTimeStampSeqIDBuf reads the TX timestamp from MSG_ERRQUEUE by reading socket control messages
// The sequence ID is used to identify the SYNC packet that the timestamp is associated with
func ReadTimeStampSeqIDBuf(connFd int, toob []byte, seqID uint32) (time.Time, int, error) {
	_ = "STUB: not implemented"
	return *new(time.Time), 0, nil
}

// ReadTXtimestamp returns HW TX timestamp
func ReadTXtimestamp(connFd int) (time.Time, int, error) {
	_ = "STUB: not implemented"
	// Accessing hw timestamp
	return *new(time.Time), 0, nil
}

// TMP buffers

// EnableTimestamps enables timestamps on the socket based on requested type
func EnableTimestamps(ts Timestamp, connFd int, iface *net.Interface) error {
	_ = "STUB: not implemented"
	return nil
}
