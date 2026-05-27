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

package main

import (
	"bytes"
	"os"
	"regexp"

	"github.com/facebook/time/caliper"
	"github.com/spf13/cobra"
)

var (
	serialRegexp = regexp.MustCompile(`^PF\d{6}$`)
	nameRegexp   = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)
)

var (
	serial            string
	name              string
	model             string
	antennaGen        string
	coaxCableLength   float64
	launchCableLength float64
	outputDir         string
	logLevel          string
)

var rootCmd = &cobra.Command{
	Use:   "caliper <tor-file>",
	Short: "Calculate end-to-end latency from GPS antenna to GNSS receiver",
	Long: `Caliper parses Luciol LOR-220 OTDR .tor files, auto-detects reflective peaks
(OA, OB, OC, OD), computes delays between them, generates SVG plots, and
writes measurement data as a JSON file.`,
	Args: cobra.ExactArgs(1),
	Run:  run,
}

func init() {
	rootCmd.Flags().StringVar(&serial, "serial", "", "serial number of the Huber-Suhner GNSS receiver (required)")
	rootCmd.Flags().StringVar(&name, "name", "", "device name (required)")
	rootCmd.Flags().StringVar(&model, "model", string(caliper.GNSSoF16RxE),
		"receiver model: GNSSoF16-RxE or GNSSPoF16-4RxE")
	rootCmd.Flags().StringVar(&antennaGen, "antenna-gen", string(caliper.Gen2Phase2),
		"antenna generation: gen2-p0, gen2-p1, gen2-p2, gen2a-p2")
	rootCmd.Flags().Float64Var(&coaxCableLength, "coax-cable-length", 0,
		"length in meters of the RG58 coax cable at the SMA port")
	rootCmd.Flags().Float64Var(&launchCableLength, "launch-cable-length", 3.0,
		"length in meters of the launch cable (peaks within this distance are ignored)")
	rootCmd.Flags().StringVarP(&outputDir, "output-dir", "o", ".",
		"directory to write output files")
	rootCmd.Flags().StringVar(&logLevel, "loglevel", "info", "log level: debug, info, warning, error")

	_ = rootCmd.MarkFlagRequired("serial")
	_ = rootCmd.MarkFlagRequired("name")

	_ = rootCmd.RegisterFlagCompletionFunc("model", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return []string{
			string(caliper.GNSSoF16RxE) + "\tQ-ODC-12 connector model",
			string(caliper.GNSSPoF164RxE) + "\tLC/FC APC connector model",
		}, cobra.ShellCompDirectiveNoFileComp
	})

	_ = rootCmd.RegisterFlagCompletionFunc("antenna-gen", func(_ *cobra.Command, _ []string, _ string) ([]string, cobra.ShellCompDirective) {
		return []string{
			string(caliper.Gen2Phase0) + "\tGen2 Phase 0 (20.5ns electrical delay)",
			string(caliper.Gen2Phase1) + "\tGen2 Phase 1 (20.5ns electrical delay)",
			string(caliper.Gen2Phase2) + "\tGen2 Phase 2 (39.3ns electrical delay)",
			string(caliper.Gen2aPhase2) + "\tGen2a Phase 2 (39.3ns electrical delay)",
		}, cobra.ShellCompDirectiveNoFileComp
	})
}

func setLogLevel() { _ = "STUB: not implemented"; return }

func run(_ *cobra.Command, args []string) { _ = "STUB: not implemented"; return }

// Parse the TOR file

// Detect peaks

// Compute result

// Ensure output directory exists

// Write JSON

// Generate and write full SVG

// Generate and write zoomed SVG (first 50 ns)

// Generate and write cable-end SVG (8m before OC to 2m after OD)

func writeSVG(path string, generate func(*bytes.Buffer) error) error {
	_ = "STUB: not implemented"
	return nil
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
