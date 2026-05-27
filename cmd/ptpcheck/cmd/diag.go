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
	"os"

	"github.com/fatih/color"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
	"golang.org/x/exp/constraints"

	"github.com/facebook/time/cmd/ptpcheck/checker"
)

// flag
var diagIfaceFlag string

type status int

// possible check results
const (
	OK status = iota
	WARN
	FAIL
	CRITICAL
)

// diagnoser is function that does checks on PTPCheckResult
type diagnoser func(r *checker.PTPCheckResult) (status, string)

var okString = color.GreenString("[ OK ]")
var warnString = color.YellowString("[WARN]")
var failString = color.RedString("[FAIL]")

var statusToColor = []string{okString, warnString, failString}

func fmtThreshold(warnThreshold any) string { _ = "STUB: not implemented"; return "" }

func checkAgainstThresholdPositive[T constraints.Signed](name string, value, warnThreshold, failThreshold T, explanation string) (status, string) {
	_ = "STUB: not implemented"
	// can't use 0 as untyped const, so use zero value for each type
	return *new(status), ""
}

func checkAgainstThresholdNonZero[T constraints.Ordered](name string, value, warnThreshold, failThreshold T, explanation string) (status, string) {
	_ = "STUB: not implemented"
	// can't use 0 as untyped const, so use zero value for each type
	return *new(status), ""
}

// generic function to check value against some thresholds
func checkAgainstThreshold[T constraints.Ordered](name string, value, warnThreshold, failThreshold T, explanation string) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

func checkGMPresent(r *checker.PTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

func checkSyncActive(r *checker.PTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	return *new(status), ""
}

// We expect to get sync messages at least every second

func checkOffset(r *checker.PTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	// We expect our clock difference from server to be no more than 250us.
	return *new(status), ""
}

// If offset is > 1ms something is very very wrong

func checkPathDelay(r *checker.PTPCheckResult) (status, string) {
	_ = "STUB: not implemented"
	// We expect GM to be within same region, so path delay should be relatively small
	return *new(status), ""
}

// If path delay is > 250ms it's really weird

func portServiceStatsDiagnosers(r *checker.PTPCheckResult) []diagnoser {
	_ = "STUB: not implemented"
	// counters are reset on ptp4l restart
	return nil
}

// capture loop variable

// expandDiagnosers returns extra diagnosers based on the checker.PTPCheckResult content.
// For example, if PORT_SERVICE_STATS_NP TLV is supported by ptp4l, we run tests against it.
func expandDiagnosers(r *checker.PTPCheckResult) []diagnoser { _ = "STUB: not implemented"; return nil }

var diagnosers = []diagnoser{
	checkGMPresent,
	checkSyncActive,
	checkOffset,
	checkPathDelay,
}

func runDiagnosers(r *checker.PTPCheckResult, toRun []diagnoser) int {
	_ = "STUB: not implemented"
	return 0
}

func runAllDiagnosers(r *checker.PTPCheckResult) int { _ = "STUB: not implemented"; return 0 }

func init() {
	RootCmd.AddCommand(diagCmd)
	diagCmd.Flags().StringVarP(&rootClientFlag, "client", "C", "", rootClientFlagDesc)
	diagCmd.Flags().StringVarP(&diagIfaceFlag, "iface", "i", "eth0", "Network interface to get time from")
}

var diagCmd = &cobra.Command{
	Use:   "diag",
	Short: "Perform basic PTP diagnosis, report in human-readable form.",
	Long: `Perform basic PTP diagnosis, report in human-readable form.
Runs a set of checks against the PTP client, and prints the results.
Exit code will be equal to sum of failed check, or 127 in case of critical problem.
`,
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()

		domain, err := RootCmd.PersistentFlags().GetUint8("domain")
		if err != nil {
			log.Fatal(err)
		}
		result, err := checker.RunCheck(rootClientFlag, domain)
		if err != nil {
			log.Fatal(err)
		}
		exitCode := runAllDiagnosers(result)
		os.Exit(exitCode)
	},
}
