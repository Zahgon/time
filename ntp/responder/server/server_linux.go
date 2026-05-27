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

package server

import (
	"net"
	"time"
)

// bitsInBytes is a number of bits in byte
const bitsInBytes = 8

// ipv4Len is the IPv4 len in bits
const ipv4Len = net.IPv4len * bitsInBytes

// ipv6Len is the IPv6 len in bits
const ipv6Len = net.IPv6len * bitsInBytes

func addIfaceIP(iface *net.Interface, addr *net.IP) error {
	_ = "STUB: not implemented"
	// Check if IP is assigned:
	return nil
}

func deleteIfaceIP(iface *net.Interface, addr *net.IP) error {
	_ = "STUB: not implemented"
	// Check if IP is assigned:
	return nil
}

// PHCOffset periodically checks for PHC-SYS offset and updates it in the config
func phcOffset(iface string) (time.Duration, error) {
	_ = "STUB: not implemented"
	return *new(time.Duration), nil
}
