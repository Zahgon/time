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

	// a temporary shim for "golang.org/x/sys/unix" until v0.27.0 is cut

	"github.com/spf13/cobra"
)

func init() {
	cmd := &cobra.Command{
		Use:   "nic [eth0]",
		Short: "List timestamping attributes for network interfaces",
		RunE:  runNicCmd,
	}
	RootCmd.AddCommand(cmd)
}

func runNicCmd(_ *cobra.Command, args []string) error { _ = "STUB: not implemented"; return nil }

// TxType represents a value of unix.HwTstampConfig.Tx_type
type TxType int32

var txTypeNames = []string{
	"off",      // unix.HWTSTAMP_TX_OFF
	"on",       // unix.HWTSTAMP_TX_ON
	"stepsync", // unix.HWTSTAMP_TX_ONESTEP_SYNC
}

// String implements fmt.Stringer interface
func (x TxType) String() string { _ = "STUB: not implemented"; return "" }

// TxTypeCaps represents a value of unix.EthtoolTsInfo.Tx_types
type TxTypeCaps uint32

// String implements fmt.Stringer interface
func (c TxTypeCaps) String() string { _ = "STUB: not implemented"; return "" }

// RxFilter represents a value of unix.HwTstampConfig.Rx_filter
type RxFilter int32

var rxFilterNames = []string{
	"none",           // unix.HWTSTAMP_FILTER_NONE
	"all",            // unix.HWTSTAMP_FILTER_ALL
	"some",           // unix.HWTSTAMP_FILTER_SOME
	"ptpv1-l4-event", // unix.HWTSTAMP_FILTER_PTP_V1_L4_EVENT
	"ptpv1-l4-sync",
	"ptpv1-l4-delay-req",
	"ptpv2-l4-event", // unix.HWTSTAMP_FILTER_PTP_V2_L4_EVENT
	"ptpv2-l4-sync",
	"ptpv2-l4-delay-req",
	"ptpv2-l2-event", // unix.HWTSTAMP_FILTER_PTP_V2_L2_EVENT
	"ptpv2-l2-sync",
	"ptpv2-l2-delay-req",
	"ptpv2-event", // unix.HWTSTAMP_FILTER_PTP_V2_EVENT
	"ptpv2-sync",
	"ptpv2-delay-req",
}

// String implements fmt.Stringer interface
func (f RxFilter) String() string { _ = "STUB: not implemented"; return "" }

// RxFilterCaps represents a value of unix.EthtoolTsInfo.Rx_filters
type RxFilterCaps uint32

// String implements fmt.Stringer interface
func (c RxFilterCaps) String() string { _ = "STUB: not implemented"; return "" }
