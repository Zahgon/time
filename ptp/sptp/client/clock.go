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
	"time"

	"github.com/facebook/time/phc"
)

// Clock is the iface for clock device controls
type Clock interface {
	AdjFreqPPB(freq float64) error
	Step(step time.Duration) error
	FrequencyPPB() (float64, error)
	MaxFreqPPB() (float64, error)
	SetSync() error
}

// PHC groups methods for interactions with PHC devices
type PHC struct {
	dev *phc.Device
}

// NewPHC creates new PHC device abstraction from network interface name
func NewPHC(iface string) (*PHC, error) { _ = "STUB: not implemented"; return nil, nil }

// Keep file open for the lifetime of the sptp

// AdjFreqPPB adjusts PHC frequency
func (p *PHC) AdjFreqPPB(freqPPB float64) error { _ = "STUB: not implemented"; return nil }

// Step jumps time on PHC
func (p *PHC) Step(step time.Duration) error { _ = "STUB: not implemented"; return nil }

// FrequencyPPB returns current PHC frequency
func (p *PHC) FrequencyPPB() (float64, error) {
	_ = "STUB: not implemented"
	return 0,

		// MaxFreqPPB returns maximum frequency adjustment supported by PHC
		nil
}

func (p *PHC) MaxFreqPPB() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

// SetSync is a no-op for PHC
func (p *PHC) SetSync() error {
	_ = "STUB: not implemented"

	// SysClock groups methods for interacting with system clock
	return nil
}

type SysClock struct{}

// AdjFreqPPB adjusts PHC frequency
func (c *SysClock) AdjFreqPPB(freqPPB float64) error { _ = "STUB: not implemented"; return nil }

// SetSync sets clock status to TIME_OK
func (c *SysClock) SetSync() error { _ = "STUB: not implemented"; return nil }

// Step jumps time on PHC
func (c *SysClock) Step(step time.Duration) error { _ = "STUB: not implemented"; return nil }

// FrequencyPPB returns current PHC frequency
func (c *SysClock) FrequencyPPB() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

// MaxFreqPPB returns maximum frequency adjustment supported by PHC
func (c *SysClock) MaxFreqPPB() (float64, error) { _ = "STUB: not implemented"; return 0, nil }

// FreeRunningClock is a dummy clock that does nothing
type FreeRunningClock struct{}

// AdjFreqPPB adjusts PHC frequency
func (c *FreeRunningClock) AdjFreqPPB(_ float64) error {
	_ = "STUB: not implemented"

	// Step jumps time on PHC
	return nil
}

func (c *FreeRunningClock) Step(_ time.Duration) error {
	_ = "STUB: not implemented"

	// FrequencyPPB returns current PHC frequency
	return nil
}

func (c *FreeRunningClock) FrequencyPPB() (float64, error) {
	_ = "STUB: not implemented"

	// MaxFreqPPB returns maximum frequency adjustment supported by PHC
	return 0, nil
}

func (c *FreeRunningClock) MaxFreqPPB() (float64, error) {
	_ = "STUB: not implemented"

	// SetSync sets clock status to TIME_OK
	return 0, nil
}

func (c *FreeRunningClock) SetSync() error { _ = "STUB: not implemented"; return nil }
