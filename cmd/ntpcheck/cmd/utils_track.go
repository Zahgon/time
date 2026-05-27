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
	"time"

	"github.com/spf13/cobra"
)

func getRawMonotonic() float64 { _ = "STUB: not implemented"; return 0 }

// track reports wall time / mono time difference on stdout
func track(interval time.Duration) { _ = "STUB: not implemented"; return }

var trackInterval time.Duration

func init() {
	utilsCmd.AddCommand(trackCmd)
	trackCmd.Flags().DurationVarP(&trackInterval, "interval", "i", time.Second, "Measurement interval")
}

var trackCmd = &cobra.Command{
	Use:   "track",
	Short: "Allows to compare monotonic with wall clock.",
	Long: `Allows to compare monotonic with wall clock.
Legend:
  * Wall timestamp - local date and time with TZ
  * Wall difference - wall time elapsed since the start
  * Mono difference - monotonic time elapsed since the start
  * Mono raw diff - monotonic raw time elapsed since the start
  * Offset mono - offset between monotonic and wall elapsed
  * Offset mono raw - offset between monotonic raw and wall elapsed`,
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()
		track(trackInterval)
	},
}
