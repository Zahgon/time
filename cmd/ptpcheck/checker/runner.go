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

package checker

// Flavour is the type of PTP client
type Flavour int

// Supported PTP client flavours
const (
	FlavourPTP4L Flavour = iota
	FlavourSPTP
)

func isPTP4lListening() bool { _ = "STUB: not implemented"; return false }

// GetFlavour returns detected flavour of ptp client
func GetFlavour() Flavour { _ = "STUB: not implemented"; return *new(Flavour) }

// GetServerAddress returns the address to talk to the client, based on flavour and manual address override
func GetServerAddress(address string, f Flavour) string { _ = "STUB: not implemented"; return "" }

// RunCheck is a simple wrapper to connect to address and run Run()
func RunCheck(address string, domainNumber uint8) (*PTPCheckResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
