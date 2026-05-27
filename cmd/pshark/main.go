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
	"os"

	log "github.com/sirupsen/logrus"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"

	ptp "github.com/facebook/time/ptp/protocol"
)

// for flags

// MultiMessageType is a wrapper around []string to parse from flags
type MultiMessageType []ptp.MessageType

// Set adds message type to the filter
func (m *MultiMessageType) Set(messageType string) error { _ = "STUB: not implemented"; return nil }

// String returns joined list of message types
func (m *MultiMessageType) String() string { _ = "STUB: not implemented"; return "" }

// GetDefaults returns default message type filter
func (m *MultiMessageType) GetDefaults() []ptp.MessageType { _ = "STUB: not implemented"; return nil }

// SetDefault sets default message type filter
func (m *MultiMessageType) SetDefault() { _ = "STUB: not implemented"; return }

// Tiny wrapper code to support gopacket integration

// LayerPTP wraps around ptp packet
type LayerPTP struct {
	layers.BaseLayer

	Packet ptp.Packet
}

// LayerTypePTP is registered as a layer with gopacket
var LayerTypePTP = gopacket.RegisterLayerType(
	1588,
	gopacket.LayerTypeMetadata{
		Name:    "PTPv2",
		Decoder: gopacket.DecodeFunc(decodePTP),
	},
)

// LayerType returns type this layer implements
func (l *LayerPTP) LayerType() gopacket.LayerType {
	_ = "STUB: not implemented"
	return *

	// Payload is empty as it's the final layer
	new(gopacket.LayerType)
}

func (l *LayerPTP) Payload() []byte {
	_ = "STUB: not implemented"

	// decodePTP actually does the decoding
	return nil
}

func decodePTP(data []byte, p gopacket.PacketBuilder) error { _ = "STUB: not implemented"; return nil }

// packetHandle abstracts packet handles provided by pcapgo.Reader and pcapgo.NGReader
type packetHandle interface {
	gopacket.PacketDataSource
	LinkType() layers.LinkType
}

func run(input string, filter []ptp.MessageType) error {
	_ = "STUB: not implemented"
	// register mapping between ports and our custom PTP layer
	return nil
}

// open the input file

// try NGReader, if it fails - fall back to Reader

// Loop through packets in file

// thanks to the mapping we can easily pick PTP packets

// decode src and dst address and port

// dump ip:port info on stdout

// dump the packet itself

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "pshark: PTP-specific poor man's tshark. Dumps PTPv2 packets parsed from capture file to stdout.\nUsage:\n")
		fmt.Fprintf(flag.CommandLine.Output(), "%s [file]\n", os.Args[0])
		fmt.Fprint(flag.CommandLine.Output(), "where [file] is any .pcap or .pcapng packet capture\n")
		flag.PrintDefaults()
	}
	var msgTypes MultiMessageType
	flag.Var(&msgTypes, "msgtype", fmt.Sprintf("Only print certain PTP message types. Choose from: %v. Repeat for multiple", msgTypes.GetDefaults()))
	flag.Parse()
	if len(flag.Args()) != 1 {
		flag.Usage()
		os.Exit(1)
	}
	msgTypes.SetDefault()
	if err := run(flag.Arg(0), msgTypes); err != nil {
		log.Fatal(err)
	}
}
