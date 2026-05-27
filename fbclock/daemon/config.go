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

package daemon

import (
	"time"
)

// Config represents configuration we expect to read from file
type Config struct {
	PTPClientAddress               string        // where should fbclock connect to
	RingSize                       int           // must be at least the size of N samples we use in expressions
	Math                           Math          // configuration for calculation we'll be doing
	Interval                       time.Duration // how often do we poll ptp4l and update data in shm
	Iface                          string        // network interface to use
	LinearizabilityTestInterval    time.Duration // perform the linearizability test every so often
	SPTP                           bool          // denotes whether we are running in sptp or ptp4l mode
	LinearizabilityTestMaxGMOffset time.Duration // max offset between GMs before linearizability test considered failed
	BootDelay                      time.Duration // postpone startup by this time after boot
	EnableDataV2                   bool          // enable fbclock data v2
}

// EvalAndValidate makes sure config is valid and evaluates expressions for further use.
func (c *Config) EvalAndValidate() error { _ = "STUB: not implemented"; return nil }

// PostponeStart postpones startup by BootDelay
func (c *Config) PostponeStart() error { _ = "STUB: not implemented"; return nil }

// uptime returns system boot time
func uptime() (time.Duration, error) { _ = "STUB: not implemented"; return *new(time.Duration), nil }

// ReadConfig reads config and unmarshals it from yaml into Config
func ReadConfig(path string) (*Config, error) { _ = "STUB: not implemented"; return nil, nil }
