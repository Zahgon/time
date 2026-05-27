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
	"flag"
	"fmt"
	"net"
	"os"

	"github.com/facebook/time/ntp/chrony"
	log "github.com/sirupsen/logrus"
)

// dialUnix opens a unixgram connection with chrony
func dialUnix(address string) (*net.UnixConn, string, error) {
	_ = "STUB: not implemented"
	return nil, "", nil
}

// all commands implemented in our chrony protocol implementation
var commands = []string{
	"sourcedata",
	"tracking",
	"sourcestats",
	"activity",
	"serverstats",
	"ntpdata",
	"sourcename",
	"selectdata",
}

func runCommand(address string, cmd string) error { _ = "STUB: not implemented"; return nil }

// make sure to add new commands to the list above

// Skip sources with unresolved addresses (IPADDR_ID family)

// Skip sources with unresolved addresses (IPADDR_ID family)

func usage() { _ = "STUB: not implemented"; return }

func main() {
	var (
		verboseFlag bool
		addressFlag string
	)
	flag.Usage = usage

	flag.BoolVar(&verboseFlag, "verbose", false, "verbose output")
	flag.StringVar(&addressFlag, "address", "localhost:323", "Address of chronyd to connect to")

	flag.Parse()

	log.SetLevel(log.InfoLevel)
	if verboseFlag {
		chrony.Logger = log.StandardLogger()
		log.SetLevel(log.DebugLevel)
	}

	if len(flag.Args()) < 1 {
		fmt.Printf("no command specified\n")
		usage()
		os.Exit(1)
	}
	if err := runCommand(addressFlag, flag.Arg(0)); err != nil {
		fmt.Printf("failed to run command: %v\n", err)
		fmt.Printf("if you got UNATH - try to run with sudo and -address flag set to chronyd unix socket (%q by default)\n", chrony.ChronySocketPath)
		os.Exit(1)
	}
}
