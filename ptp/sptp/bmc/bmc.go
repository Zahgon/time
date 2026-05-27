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

package bmc

import (
	ptp "github.com/facebook/time/ptp/protocol"
)

// ComparisonResult is the type to represent comparisons
type ComparisonResult int8

const (
	// ABetterTopo means A is better based on topology
	ABetterTopo ComparisonResult = 2
	// ABetter means A is better based on Announce Response
	ABetter ComparisonResult = 1
	// Unknown means we failed to determine better
	Unknown ComparisonResult = 0
	// BBetter means B is better based on Announce Response
	BBetter ComparisonResult = -1
	// BBetterTopo means B is better based on topology
	BBetterTopo ComparisonResult = -2
)

// Dscmp2 finds better Announce based on network topology
func Dscmp2(a, b *ptp.Announce) ComparisonResult {
	_ = "STUB: not implemented"
	return *new(ComparisonResult)
}

// Base comparison on all attributes
func dscmp(a *ptp.Announce, b *ptp.Announce) ComparisonResult {
	_ = "STUB: not implemented"
	return *new(ComparisonResult)
}

// Dscmp finds better Announce based on Announce response content
func Dscmp(a *ptp.Announce, b *ptp.Announce) ComparisonResult {
	_ = "STUB: not implemented"
	return *new(ComparisonResult)
}

// Base comparison on all attributes

// TelcoDscmp finds better Announce based on Announce response content and local priorities
func TelcoDscmp(a *ptp.Announce, b *ptp.Announce, localPrioA int, localPrioB int) ComparisonResult {
	_ = "STUB: not implemented"
	return *new(ComparisonResult)
}

// Base comparison on all attributes
