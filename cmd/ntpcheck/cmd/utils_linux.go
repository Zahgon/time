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
	"github.com/spf13/cobra"
)

const (
	timeOK = iota
	timeIns
	timeDel
	timeOOP
	timeWait
	timeError
)

// man 2 adjtimex
var timexToDesc = map[int]string{
	timeOK:    "TIME_OK                Clock synchronized, no leap second adjustment pending.",
	timeIns:   "TIME_INS      Indicates that a leap second will be added at the end of the UTC day.",
	timeDel:   "TIME_DEL      Indicates that a leap second will be deleted at the end of the UTC day.",
	timeOOP:   "TIME_OOP      Insertion of a leap second is in progress.",
	timeWait:  "TIME_WAIT    A leap-second insertion or deletion has been completed.",
	timeError: "TIME_ERROR  The system clock is not synchronized to a reliable server.",
}

// clockState report system clock state via adjtimex syscall
func clockState() { _ = "STUB: not implemented"; return }

// ntpTime prints data similar to 'ntptime' command output
func ntpTime() { _ = "STUB: not implemented"; return }

// 0x2000 is STA_NANO

// ns -> us

func init() {
	// clockstate
	utilsCmd.AddCommand(clockStateCmd)
	// ntptime
	utilsCmd.AddCommand(ntpTimeCmd)
}

var clockStateCmd = &cobra.Command{
	Use:   "clockstate",
	Short: "Print kernel clock state with description.",
	Long: `Print kernel clock state with description.
Useful for checking if kernel noticed leap second. Uses adjtimex(2) to get info.`,
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()
		clockState()
	},
}

var ntpTimeCmd = &cobra.Command{
	Use:   "ntptime",
	Short: "Print OS kernel output that is similar to ntp_gettime() and ntp_adjtime() output of 'ntptime' utility.",
	Long:  "'ntptime' utility is a part of ntp package. This command produces similar output.",
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()
		ntpTime()
	},
}
