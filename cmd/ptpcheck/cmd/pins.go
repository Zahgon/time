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

package cmd

import (

	// a temporary shim for "golang.org/x/sys/unix" until v0.27.0 is cut
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

// flags
var devPath string
var pinName string
var pinFunc PinFunc
var setMode bool

func init() {
	RootCmd.AddCommand(pinsCmd)
	pinsCmd.Flags().StringVarP(&devPath, "device", "d", "/dev/ptp0", "the PTP device")
	pinsCmd.Flags().StringVarP(&pinName, "name", "n", "", "name of the pin")
	pinsCmd.Flags().VarP(&pinFunc, "mode", "m", "the PTP function")
	pinsCmd.Flags().BoolVarP(&setMode, "set", "s", false, "set PTP function")
}

var pinsCmd = &cobra.Command{
	Use:   "pins",
	Short: "Print PHC pins and their functions",
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()
		if setMode && pinName == "" {
			log.Fatal("-set needs -name")
		}
		if err := doListPins(devPath); err != nil {
			log.Fatal(err)
		}
	},
}

func doListPins(device string) error {
	_ = "STUB: not implemented"
	// we may need RW permissions to issue PTP_SETFUNC ioctl on the device
	return nil
}

//#nosec G115

// PinFunc type represents the pin function values.
type PinFunc uint32

// Type implements cobra.Value
func (pf *PinFunc) Type() string { _ = "STUB: not implemented"; return "" }

// String implements flags.Value
func (pf PinFunc) String() string { _ = "STUB: not implemented"; return "" }

// user friendly

// user friendly

// Set implements flags.Value
func (pf *PinFunc) Set(s string) error { _ = "STUB: not implemented"; return nil }
