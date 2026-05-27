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
	"io"

	"github.com/facebook/time/ptp/sptp/stats"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	sourcesNoDNSFlag bool
)

func init() {
	RootCmd.AddCommand(sourcesCmd)
	sourcesCmd.Flags().StringVarP(&rootClientFlag, "client", "C", "", rootClientFlagDesc)
	sourcesCmd.Flags().BoolVarP(&sourcesNoDNSFlag, "no-resolving", "n", false, "disable resolving of IP addresses to hostnames")
}

func sourcesRunPTP4l(server string, noDNS bool, domainNumber uint8) error {
	_ = "STUB: not implemented"
	return nil
}

// obtain time from clock that ptp4l uses

// SELECTED
// IDENTITY
// ADDRESS
// STATE
// CLOCK
// VARIANCE
// P1:P2
// OFFSET(NS)
// DELAY(NS)
// LAST SYNC

func sourcesRunSPTP(address string, noDNS bool) error { _ = "STUB: not implemented"; return nil }

func sourcesRenderSPTP(w io.Writer, umt stats.Stats, noDNS bool) error {
	_ = "STUB: not implemented"
	return nil
}

// SELECTED
// IDENTITY
// ADDRESS
// CLOCK
// VARIANCE
// P1:P2:P3
// OFFSET(NS)
// DELAY(NS)
// CF TX:RX(NS)
// ERROR

func sourcesRun(address string, noDNS bool, domainNumber uint8) error {
	_ = "STUB: not implemented"
	return nil
}

var sourcesCmd = &cobra.Command{
	Use:   "sources",
	Short: "Print PTP client unicast master table",
	Long:  "Print PTP client unicast master table. Like `chronyc sources`, but for PTP.",
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()

		domain, err := RootCmd.PersistentFlags().GetUint8("domain")
		if err != nil {
			log.Fatal(err)
		}
		if err := sourcesRun(rootClientFlag, sourcesNoDNSFlag, domain); err != nil {
			log.Fatal(err)
		}
	},
}
