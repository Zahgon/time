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

// RootCmd is a main entry point. It's exported so ntpcheck could be easily extended without touching core functionality.
var RootCmd = &cobra.Command{
	Use:   "ntpcheck",
	Short: "Swiss Army Knife for NTP",
}

var verbose bool
var server string
var noDNS bool

func init() {
	RootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
}

// ConfigureVerbosity configures log verbosity based on parsed flags. Needs to be called by any subcommand.
func ConfigureVerbosity() { _ = "STUB: not implemented"; return }

// Execute is the main entry point for CLI interface
func Execute() { _ = "STUB: not implemented"; return }
