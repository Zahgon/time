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
)

// Returns number of port changes requested (which equals the number of GMS assumed to be asymmetric)
func correctAsymmetrySimple(clients map[netip.Addr]*Client, results map[netip.Addr]*RunResult, bestAddr netip.Addr, config AsymmetryConfig) int {
	_ = "STUB: not implemented"
	return 0
}

// correctAsymmetry adjusts client AlternateResponsePortTLV Offset to correct path asymmetry based on the asymmetry configs provided.
// Returns number of port changes requested (which equals the number of GMS assumed to be asymmetric)
func correctAsymmetry(clients map[netip.Addr]*Client, results map[netip.Addr]*RunResult, bestAddr netip.Addr, config AsymmetryConfig) int {
	_ = "STUB: not implemented"
	return 0
}

// correctNonSelectedGMsAsymmetry Increases AlternateResponsePortTLV Offset if clock offset is above a threshold after a configured period
func correctNonSelectedGMsAsymmetry(clients map[netip.Addr]*Client, results map[netip.Addr]*RunResult, bestAddr netip.Addr, config AsymmetryConfig) {
	_ = "STUB: not implemented"
	return
}

// Result not asymmetric, reset counter

// simpleSelectedGMAsymmetric checks if currently selected GM is asymmetric based on how many non-selected GMs are asymmetric
func simpleSelectedGMAsymmetric(clients map[netip.Addr]*Client, results map[netip.Addr]*RunResult, selectedAddr netip.Addr, config AsymmetryConfig) bool {
	_ = "STUB: not implemented"
	return false
}

// For each non-selected GM, check if asymmetric

// result from unknown client, can be caused by malformed packets

// At every pass we reset asymmetryCounter for non selected GMs, in case selected GM has changed

// Avoid switching offset if we have only one good GM (the selected one)

// Checks if selected GM has been asymmetric for over MaxConsecutiveAsymmetry times

// selectedGMAsymmetric verifies if we have attempted enough ports on any client to the point where we assume the currently selected GM is using a bad path
func selectedGMAsymmetric(clients map[netip.Addr]*Client, config AsymmetryConfig) bool {
	_ = "STUB: not implemented"
	return false
}

func countAsymmetric(clients map[netip.Addr]*Client) int { _ = "STUB: not implemented"; return 0 }

// simpleCorrectSelectedGMAsymmetry requests a port change for the current selected GM
func simpleCorrectSelectedGMAsymmetry(clients map[netip.Addr]*Client, bestAddr netip.Addr) {
	_ = "STUB: not implemented"
	return
}

// correctSelectedGMAsymmetry requests a port change for the current selected GM and resets asymmetry status for all other clients.
// It performs no checks, and assumes the selected GM is asymmetric.
func correctSelectedGMAsymmetry(clients map[netip.Addr]*Client, bestAddr netip.Addr) {
	_ = "STUB: not implemented"
	return
}

func getAlternateResponsePortTLV(client *Client) *ptp.AlternateResponsePortTLV {
	_ = "STUB: not implemented"
	return nil
}

// isAsymmetric checks if a GM run result used an asymmetric path
func isAsymmetric(result *RunResult, asymmetryThreshold time.Duration) bool {
	_ = "STUB: not implemented"
	// TODO: Threshold calculation could consider best GM as reference, in case all GMs fluctuate together (100ns fluctuation seen on tests)
	return false
}
