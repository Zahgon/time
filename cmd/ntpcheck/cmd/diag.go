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
	"github.com/facebook/time/cmd/ntpcheck/checker"
	"github.com/fatih/color"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

type status int

// possible check results
const (
	OK status = iota
	WARN
	FAIL
	CRITICAL
)

// diagnoser is function that does checks on NTPCheckResult
type diagnoser func(r *checker.NTPCheckResult) (status, string)

var okString = color.GreenString("[ OK ]")
var warnString = color.YellowString("[WARN]")
var failString = color.RedString("[FAIL]")

var statusToColor = []string{okString, warnString, failString}

func formatPeers(peers []string) string { _ = "STUB: not implemented"; return "" }

// generic function to check value against some thresholds
func checkAgainstThreshold(name string, value, warnThreshold, failThreshold float64, explanation string) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

// all checks logic comes from http://doc.ntp.org/current-stable/debug.html

func checkSync(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

func checkLeap(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

func checkJitter(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

// We expect jitter (mean deviation of multiple time samples) to be relatively low.
// We don't have formal SLA, but 1ms is a reasonable expectation on healthy network.

// 1s of jitter is a dead giveaway for network problems.

func checkCorrectionMetric(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

func checkSysPeerOffset(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

// We expect our clock difference from server to be no more than 2ms.
// Currently there is no SLA, so it's just a warning.

// If offset is > 1s something is very very wrong

func checkOffset(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

// We expect our clock difference from server to be no more than 1ms.
// Currently there is no SLA, so it's just a warning.

// If offset is > 1s something is very very wrong

func checkPeersFlash(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

func checkPeersReach(r *checker.NTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

var diagnosers = []diagnoser{
	checkSync,
	checkLeap,
	checkOffset,
	checkSysPeerOffset,
	checkJitter,
	checkCorrectionMetric,
	checkPeersFlash,
	checkPeersReach,
}

func runDiagnosers(r *checker.NTPCheckResult) { _ = "STUB: not implemented"; return }

func init() {
	RootCmd.AddCommand(diagCmd)
	diagCmd.Flags().StringVarP(&server, "server", "S", "", "server to connect to")
}

const desc = "Perform basic NTP diagnosis, report in human-readable form."

var diagCmd = &cobra.Command{
	Use:   "diag",
	Short: desc,
	Long:  desc + "\nIf you need more information, please refer to http://doc.ntp.org/current-stable/debug.html",
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()

		result, err := checker.RunCheck(server)
		if err != nil {
			log.Fatal(err)
		}
		runDiagnosers(result)
	},
}
