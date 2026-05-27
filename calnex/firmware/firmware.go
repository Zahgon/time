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

package firmware

import (
	"errors"

	calnexAPI "github.com/facebook/time/calnex/api"
	version "github.com/hashicorp/go-version"
)

// ErrRecoveryMode is returned when device is in recovery mode
var ErrRecoveryMode = errors.New("device is in recovery mode")

// FW is an interface of the Firmware Version
type FW interface {
	// Version returns latest fw version available
	Version() *version.Version
	// Path returns local FW path
	Path() (string, error)
}

// CalnexUpgraderInterface represents an upgradeable firmware
type CalnexUpgraderInterface interface {
	Firmware(target string, insecureTLS bool, fw FW, apply bool, force bool) error
	InProgress(target string, api *calnexAPI.API) (bool, error)
	ShouldUpgrade(target string, api *calnexAPI.API, fw FW, force bool) (bool, error)
}

// CalnexUpgrader represents an upgradeable firmware
type CalnexUpgrader struct{}

// ShouldUpgrade checks if Calnex firmware needs an upgrade
func (up CalnexUpgrader) ShouldUpgrade(target string, api *calnexAPI.API, fw FW, force bool) (bool, error) {
	_ = "STUB: not implemented"
	return false, nil
}

//remove major version 2.17.0 -> 17.0 as this is hadware revision related

// InProgress checks if Calnex firmware upgrade is in progress
func (up CalnexUpgrader) InProgress(target string, api *calnexAPI.API) (bool, error) {
	_ = "STUB: not implemented"
	// Checking maybe upgrade is in progress
	return false, nil
}

// Firmware checks target Calnex firmware version and upgrades if apply is specified
// Returns err if there is a failure at any point in the process
func (up CalnexUpgrader) Firmware(target string, insecureTLS bool, fw FW, apply bool, force bool) error {
	_ = "STUB: not implemented"
	return nil
}

// stop measurement

// ParallelFirmwareUpgrade upgrades the provided list of devices in parallel
// Returns a slice of errors, which contains an error for each device that failed to upgrade
func ParallelFirmwareUpgrade(devices []string, insecureTLS bool, fw FW, ufw CalnexUpgraderInterface, apply bool, force bool) map[string]error {
	_ = "STUB: not implemented"
	return nil
}
