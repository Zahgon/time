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
	"math"
	"time"

	"github.com/spf13/cobra"
)

// flags
var (
	device      string
	freq        float64
	step        time.Duration
	unixSec     int64
	setAndPrint bool
)

var phcCmd = &cobra.Command{
	Use:   "phc",
	Short: "Print PHC clock information. Use `phc_ctl` cli for richer functionality",
	Run:   runPhcCmd,
}

func init() {
	RootCmd.AddCommand(phcCmd)
	flags := phcCmd.Flags()
	flags.StringVarP(&device, "device", "d", "/dev/ptp0", "PTP device to get time from")
	flags.Float64VarP(&freq, "freq", "f", math.NaN(), "set the frequency (PPB)")
	flags.DurationVarP(&step, "step", "t", 0, "step the clock")
	flags.Int64VarP(&unixSec, "set", "s", -1, "set the clock to Unix seconds, like $(date +%s)")
	flags.BoolVarP(&setAndPrint, "print", "p", false, "print clock status after changes")
}

func runPhcCmd(_ *cobra.Command, _ []string) { _ = "STUB: not implemented"; return }

func setPHC(device string, unixSec int64) error { _ = "STUB: not implemented"; return nil }

func stepPHC(device string, step time.Duration) error { _ = "STUB: not implemented"; return nil }

func tunePHC(device string, freq float64) error { _ = "STUB: not implemented"; return nil }

func printPHC(device string) error { _ = "STUB: not implemented"; return nil }
