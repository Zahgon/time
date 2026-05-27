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

package config

import (
	"github.com/facebook/time/calnex/api"
	"github.com/go-ini/ini"
)

// Calnexes is a map of devices to CalnexConfig
type Calnexes map[string]*CalnexConfig

// CalnexConfig is a config representation of calnex
type CalnexConfig struct {
	Measure        map[api.Channel]MeasureConfig `json:"measure"`
	AntennaDelayNS int                           `json:"antennaDelayNS"`
}

// MeasureConfig is a Calnex channel config
type MeasureConfig struct {
	Target string    `json:"target"`
	Probe  api.Probe `json:"probe"`
	Name   string    `json:"name"`
}

type config struct {
	changed bool
}

// chGet return a value from a section on channel provided
func (c *config) chGet(s *ini.Section, ch api.Channel, key string) string {
	_ = "STUB: not implemented"
	return ""
}

// chSet modifies a config on several channels
func (c *config) chSet(target string, s *ini.Section, start, end api.Channel, keyf, value string) {
	_ = "STUB: not implemented"
	return
}

// set modifies a single config value
func (c *config) set(target string, s *ini.Section, name, value string) {
	_ = "STUB: not implemented"
	return

	// if the settings file does not have a setting the unit does not support it
	// and we should not set it
}

func (c *config) measureConfig(target string, s *ini.Section, mc map[api.Channel]MeasureConfig) {
	_ = "STUB: not implemented"
	return
}

// Check that physical channel (not virtual) is installed before trying to change any settings

// Set Virtual Port to use Physical channel 1

// Set target we measure

// show raw metrics

// use ipv6

// ntp 1 packet per 16 seconds

// Set Virtual Port to use Physical channel 1

// Use SPTP instead of PTPv2

// Set target we measure

// use ipv6

// ptp 1 packet per 16 seconds

// ptp unicast mode

// ptp domain

// enable NTP/PTP/PPS channels

// Disable unused channels

func (c *config) baseConfig(target string, measure *ini.Section, gnss *ini.Section, antennaDelayNS int) {
	_ = "STUB: not implemented"
	// device hostname
	return
}

// gnss antenna compensation

// continuous measurement

// continuous measurement

// 25h measurement

// tie_mode=TIE + 1 PPS Alignment

// ch8 is a ref channel. Always ON

// disable synce

// ptp dscp

// DHCP

// enable QSFP FEC for 100G links (first channel only)

// Enable 1st Physical channel

// Disable 2nd Physical channel only if it is installed

// Disable packet measurement on the two physical channel measurements

// Enable virtual channel measurements for channel 1

// Config configures target Calnex with Network/Calnex configs if apply is specified
func Config(target string, insecureTLS bool, cc *CalnexConfig, apply bool) error {
	_ = "STUB: not implemented"
	return nil
}

// check measurement status

// stop measurement

// set the modified config

// start measurement

// Save saves the Network/Calnex configs to file
func Save(target string, insecureTLS bool, cc *CalnexConfig, saveConfig string) error {
	_ = "STUB: not implemented"
	return nil
}

func prepare(c *config, api *api.API, target string, cc *CalnexConfig) (*ini.File, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// set base config

// set measure config

func (cmc *MeasureConfig) isEqual(m *MeasureConfig) bool { _ = "STUB: not implemented"; return false }

func (cc *CalnexConfig) isEqual(c *CalnexConfig) bool { _ = "STUB: not implemented"; return false }

// IsEqual compares two sets of Calnex configs
func (cs *Calnexes) IsEqual(c *Calnexes) bool { _ = "STUB: not implemented"; return false }
