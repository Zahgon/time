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

	"github.com/facebook/time/timestamp"
)

// DefaultServerIPs is a default list of IPs server will bind to if nothing else is specified
var DefaultServerIPs = MultiIPs{net.ParseIP("127.0.0.1"), net.ParseIP("::1")}

// Config is a server config structure
type Config struct {
	ExtraOffset    time.Duration
	Iface          string
	IPs            MultiIPs
	ManageLoopback bool
	MonitoringPort int
	Port           int
	RefID          string
	ShouldAnnounce bool
	Stratum        int
	TimestampType  timestamp.Timestamp
	Workers        int
	phcOffset      time.Duration
}

// MultiIPs is a wrapper allowing to set multiple IPs with flag parser
type MultiIPs []net.IP

// Set adds check to the runlist
func (m *MultiIPs) Set(ipaddr string) error { _ = "STUB: not implemented"; return nil }

// String returns joined list of checks
func (m *MultiIPs) String() string { _ = "STUB: not implemented"; return "" }

// SetDefault adds all checks to the runlist
func (m *MultiIPs) SetDefault() { _ = "STUB: not implemented"; return }

// Validate checks if config is valid
func (c *Config) Validate() error { _ = "STUB: not implemented"; return nil }
