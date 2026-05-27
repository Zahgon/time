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

package node

import (
	ptp "github.com/facebook/time/ptp/protocol"
)

type status int

const (
	tcTrue = iota
	tcFalse
	tcNA
)

var statusToString = map[status]string{
	tcTrue:  "On",
	tcFalse: "Off",
	tcNA:    "Unknown",
}

const maxColWidth = 100

type keyPair struct {
	host string
	hop  int
}

// getHostNoPrefix has ip as input and returns device hostname without interface prefix
func getHostNoPrefix(ip string) string { _ = "STUB: not implemented"; return "" }

// getHostIfPrefix has ip as input and returns device interface without suffix
func getHostIfPrefix(ip string) string { _ = "STUB: not implemented"; return "" }

// PrettyPrint formats and prints the output to stdout
func PrettyPrint(c *Config, routes []*PathInfo, cfThreshold ptp.Correction) {
	_ = "STUB: not implemented"
	return
}

func debugPrint(routes []*PathInfo) { _ = "STUB: not implemented"; return }

func correctionField(c *Config, swIndex int, switches []SwitchTrafficInfo) ptp.Correction {
	_ = "STUB: not implemented"
	return *new(ptp.Correction)
}

func computeInfo(c *Config, routes []*PathInfo, cfThreshold ptp.Correction) map[keyPair]*SwitchPrintInfo {
	_ = "STUB: not implemented"
	return nil
}

// If switches are not adjacent (hop count difference > 1) do not subtract CF
// This may happen in two cases: switch does not send ICMP Hop Limit Exceeded
// back to source or the packet may be lost in transit

func parseSwitchMap(info map[keyPair]*SwitchPrintInfo) []SwitchPrintInfo {
	_ = "STUB: not implemented"
	return nil
}

func hopCount(sw []SwitchPrintInfo, hop int) int { _ = "STUB: not implemented"; return 0 }

func colNumber(header []string, colName string) (int, error) {
	_ = "STUB: not implemented"
	return 0, nil
}

func computePrintData(sw []SwitchPrintInfo) [][]string { _ = "STUB: not implemented"; return nil }

// unique counts number of devices discovered

func detailedPrint(info map[keyPair]*SwitchPrintInfo) { _ = "STUB: not implemented"; return }

// currentHop is incremented each time we pass to the next hop. Used to print newline between hops

// headerRow is the row index for the header

// blank space for data

// CsvPrint outputs the data in a csv file
func CsvPrint(c *Config, routes []*PathInfo, path string, cfThreshold ptp.Correction) {
	_ = "STUB: not implemented"
	return
}
