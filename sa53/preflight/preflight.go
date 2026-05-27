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

// Package preflight refuses to start a poll session when another process
// already has the SA53 tty open. /dev/ttyS6 is shared with oscillatord on
// Time Card hosts and Linux ttys are not exclusive: if both peers scribble
// on the wire we get garbage. Surfaces who's holding it (PID + comm) so the
// operator can stop the right thing — including the config-management daemon
// that might restart it.
package preflight

// Scanner finds processes that have a given device file open. Defaults to
// scanning /proc; tests substitute a temporary tree.
type Scanner struct {
	ProcRoot string
}

// Default is the production Scanner pointed at the real /proc.
var Default = Scanner{ProcRoot: "/proc"}

// Holders returns the PIDs of processes whose open file descriptors point at
// device. Both the literal path and any symlink target are matched.
// Per-pid read errors are ignored since /proc is racy.
func (s Scanner) Holders(device string) ([]int, error) { _ = "STUB: not implemented"; return nil, nil }

// process may have exited or we lack permission

// ProcessName reads /proc/<pid>/comm. Empty string on failure.
func (s Scanner) ProcessName(pid int) string { _ = "STUB: not implemented"; return "" }

// Preflight refuses to proceed if another process is holding the device. A
// scan failure is fatal: returning the error lets the caller bail rather
// than charging ahead and producing garbage when the wire might still be
// contended.
func (s Scanner) Preflight(device string) error { _ = "STUB: not implemented"; return nil }
