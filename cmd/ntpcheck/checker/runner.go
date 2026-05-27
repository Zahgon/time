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

package checker

import (
	"net"
)

// Runner is something that can produce NTPCheckResult
type Runner interface {
	Run() (*NTPCheckResult, error)
	ServerStats() (*ServerStats, error)
}

type flavour int

const (
	flavourNTPD flavour = iota
	flavourChrony
)

const netFile = "/proc/net/udp6"

func getPublicServer(f flavour) string { _ = "STUB: not implemented"; return "" }

func getPrivateServer(f flavour) string { _ = "STUB: not implemented"; return "" }

func isChronyListening(netFilePath string) bool { _ = "STUB: not implemented"; return false }

func getFlavour() flavour { _ = "STUB: not implemented"; return *new(flavour) }

func getChecker(f flavour, conn net.Conn) Runner { _ = "STUB: not implemented"; return *new(Runner) }

// RunCheck is a simple wrapper to connect to address and run NTPCheck.Run()
func RunCheck(address string) (*NTPCheckResult, error) { _ = "STUB: not implemented"; return nil, nil }

// RunServerStats is a simple wrapper to connect to address and run NTPCheck.ServerStats()
func RunServerStats(address string) (*ServerStats, error) {
	_ = "STUB: not implemented"
	return nil, nil
}
