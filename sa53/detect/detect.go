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

package detect

const (
	// VendorCelestica identifies Celestica time cards (SA53 CSAC)
	VendorCelestica = "celestica"
	// VendorOrolia identifies Orolia time cards (MRO50 atomic clock)
	VendorOrolia = "orolia"
	// VendorUnknown is returned when the vendor cannot be determined
	VendorUnknown = "unknown"

	// oroliaBoardID is the fixed board.id for Orolia time cards
	oroliaBoardID = "1003066C00"

	// sysfs path for timecard class devices
	timecardClassPath = "/sys/class/timecard"
)

// celesticaBoardIDs are revisions of the same Celestica timecard board.
// Hardcoded here because devlink does not surface a vendor-name field;
// widen this list as new board revisions appear in production.
var celesticaBoardIDs = []string{"R4006G000103", "R4006G000102"}

// Result holds the outcome of time card detection
type Result struct {
	Vendor  string `json:"vendor"`
	BoardID string `json:"board_id"`
	PCIAddr string `json:"pci_addr"`
}

// IsSA5x returns true if the detected time card uses an SA5x (Celestica) oscillator
func (r *Result) IsSA5x() bool { _ = "STUB: not implemented"; return false }

// Timecards enumerates all time cards via /sys/class/timecard and determines
// each card's vendor by reading the board.id from devlink.
// Returns an error only if the class path is unreadable.
func Timecards() ([]*Result, error) { _ = "STUB: not implemented"; return nil, nil }

// findTimecardPCIAddrs resolves the PCI addresses of all time cards by
// following the "device" symlink under each /sys/class/timecard/ocp<n>.
func findTimecardPCIAddrs(classPath string) ([]string, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// getDevlinkBoardID runs "devlink dev info" and extracts the board.id field
func getDevlinkBoardID(pciAddr string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// parseBoardID extracts the board.id value from devlink output
func parseBoardID(output string) (string, error) { _ = "STUB: not implemented"; return "", nil }

// classifyVendor determines the vendor from the board.id string.
func classifyVendor(boardID string) string { _ = "STUB: not implemented"; return "" }
