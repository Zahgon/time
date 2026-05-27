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

package client

import (
	"net/netip"
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
	"github.com/facebook/time/timestamp"
)

// LookupNetIP returns netip.Addr from addr string, which can be either IP or hostname
func LookupNetIP(addr string) (netip.Addr, error) {
	_ = "STUB: not implemented"
	return *new(netip.Addr), nil
}

// BackoffConfig describes configuration for backoff in case of unavailable GM
type BackoffConfig struct {
	Mode     string
	Step     int
	MaxValue int
}

// Validate BackoffConfig is sane
func (c *BackoffConfig) Validate() error { _ = "STUB: not implemented"; return nil }

// MeasurementConfig describes configuration for how we measure offset
type MeasurementConfig struct {
	PathDelayFilterLength         int           `yaml:"path_delay_filter_length"`          // over how many last path delays we filter
	PathDelayFilter               string        `yaml:"path_delay_filter"`                 // which filter to use, see supported path delay filters const
	PathDelayDiscardFilterEnabled bool          `yaml:"path_delay_discard_filter_enabled"` // controls filter that allows us to discard anomalously small path delays
	PathDelayDiscardBelow         time.Duration `yaml:"path_delay_discard_below"`          // discard path delays that are below this threshold
	PathDelayDiscardFrom          time.Duration `yaml:"path_delay_discard_from"`           // do not apply discard filter to the values below this threshold
	PathDelayDiscardMultiplier    int           `yaml:"path_delay_discard_multiplier"`     // discard path delays that are above path delay multiplied by this value
}

// Validate MeasurementConfig is sane
func (c *MeasurementConfig) Validate() error { _ = "STUB: not implemented"; return nil }

// AsymmetryConfig describes configuration for asymmetry correction
type AsymmetryConfig struct {
	AsymmetryCorrectionEnabled bool          `yaml:"correction_enabled"`        // Enable asymmetry correction
	AsymmetryThreshold         time.Duration `yaml:"threshold"`                 // threshold after which we consider a GM to be using an Asymmetric path
	MaxConsecutiveAsymmetry    uint16        `yaml:"max_consecutive_asymmetry"` // number of consecutive bad measurements after which we consider the GM to be using an Asymmetric path
	MaxPortChanges             uint16        `yaml:"max_port_changes"`          // number of port changes after which we will consider the best GM to be using an Asymmetric path
	Simple                     bool          `yaml:"simple"`                    // use simple asymmetry correction, which only changes port of the currently selected GM when the majority of clients are asymmetric
}

// Validate AsymmetryConfig is sane
func (c *AsymmetryConfig) Validate() error { _ = "STUB: not implemented"; return nil }

// Config specifies SPTP run options
type Config struct {
	Iface                    string
	Timestamping             timestamp.Timestamp
	MonitoringPort           int
	Interval                 time.Duration
	ExchangeTimeout          time.Duration
	DSCP                     int
	FirstStepThreshold       time.Duration
	Servers                  map[string]int
	MaxClockClass            ptp.ClockClass
	MaxClockAccuracy         ptp.ClockAccuracy
	Measurement              MeasurementConfig
	Asymmetry                AsymmetryConfig
	MetricsAggregationWindow time.Duration
	AttemptsTXTS             int
	TimeoutTXTS              time.Duration
	FreeRunning              bool
	Backoff                  BackoffConfig
	SequenceIDMaskBits       uint
	SequenceIDMaskValue      uint
	ParallelTX               bool
	ListenAddress            string
}

// DefaultConfig returns Config initialized with default values
func DefaultConfig() *Config { _ = "STUB: not implemented"; return nil }

// Validate config is sane
func (c *Config) Validate() error { _ = "STUB: not implemented"; return nil }

// GenerateMaskAndValue returns the mask that must be applied to sequence id and the constant value to use
func (c *Config) GenerateMaskAndValue() (uint16, uint16) { _ = "STUB: not implemented"; return 0, 0 }

// ReadConfig reads config from the file
func ReadConfig(path string) (*Config, error) { _ = "STUB: not implemented"; return nil, nil }

func addrToIPstr(address string) string { _ = "STUB: not implemented"; return "" }

// PrepareConfig prepares final version of config based on defaults, CLI flags and on-disk config, and validates resulting config
func PrepareConfig(cfgPath string, targets []string, iface string, monitoringPort int, interval time.Duration, dscp int, setFlags map[string]bool) (*Config, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
