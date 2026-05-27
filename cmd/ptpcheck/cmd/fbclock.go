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

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	fbclockRequestsFlag int64
	fbclockDurationFlag time.Duration
	fbclockUTCFlag      bool
)

func init() {
	RootCmd.AddCommand(fbclockCmd)
	fbclockCmd.Flags().Int64VarP(&fbclockRequestsFlag, "requests", "r", 1, "number of requests to fbclock")
	fbclockCmd.Flags().DurationVarP(&fbclockDurationFlag, "duration", "t", 1*time.Second, "spread the requests over this duration")
	fbclockCmd.Flags().BoolVarP(&fbclockUTCFlag, "utc", "", false, "get UTC time (TAI is default)")
}

func fbclockRun(requests int64, duration time.Duration, utc bool) error {
	_ = "STUB: not implemented"
	return nil
}

// we want to spread all 'requests' over 'duration'

// what we got (latest sample)

// WOU aggregates

// WOU buckets

// counters

var fbclockCmd = &cobra.Command{
	Use:   "fbclock",
	Short: "Print fbclock TrueTime",
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()

		if fbclockRequestsFlag < 1 {
			log.Fatal("requests must be greater than 0")
		}

		if fbclockDurationFlag < 0 {
			log.Fatal("duration must be 0 or positive")
		}

		if err := fbclockRun(fbclockRequestsFlag, fbclockDurationFlag, fbclockUTCFlag); err != nil {
			log.Fatal(err)
		}

	},
}
