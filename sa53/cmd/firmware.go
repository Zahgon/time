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
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	fwFile  string
	upgrade bool
	force   bool
	check   bool
)

func init() {
	RootCmd.AddCommand(firmwareCmd)
	firmwareCmd.Flags().StringVar(&fwFile, "fw", "", "SA53 new firmware file")
	firmwareCmd.Flags().BoolVar(&upgrade, "upgrade", false, "Apply the firmware upgrade")
	firmwareCmd.Flags().BoolVar(&force, "force", false, "Force firmware upgrade")
	firmwareCmd.Flags().BoolVar(&check, "check", false, "Check firmware version only (JSON output)")
}

type checkResult struct {
	Vendor   string `json:"vendor"`
	BoardID  string `json:"board_id"`
	Firmware string `json:"firmware"`
}

var firmwareCmd = &cobra.Command{
	Use:   "firmware",
	Short: "read or upgrade SA53 firmware",
	Run: func(_ *cobra.Command, _ []string) {
		if err := runFirmware(); err != nil {
			log.Fatal(err)
		}
	},
}

func runFirmware() error { _ = "STUB: not implemented"; return nil }

// --check mode: print version as JSON and exit

// n is bounded by len(buff) = xmodem.XModem1KBlockSsize (1024), fits in uint16.
//nolint:gosec // G115 false positive: n bounded by xmodem block size
