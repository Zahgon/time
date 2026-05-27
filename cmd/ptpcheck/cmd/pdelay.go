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
	"context"
	"errors"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/facebook/time/ptp/pdelay"
	"github.com/facebook/time/ptp/sptp/client"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

// Default probe configuration
const (
	// DefaultProbeInterval is 5 minutes as per PTP in-rack linearizability requirements
	DefaultProbeInterval = 5 * time.Minute
	// DefaultProbeJitterMax is maximum random jitter to add to probe interval
	DefaultProbeJitterMax = 30 * time.Second
)

// flags for pdelay command
var (
	pdelayIfacef    string
	pdelayIntervalf time.Duration
	pdelayJitterf   time.Duration
	pdelayDscpf     int
	pdelayTimeoutf  time.Duration
	pdelayTsf       string
	pdelayIPv4f     bool
	pdelayCountf    int
)

func init() {
	RootCmd.AddCommand(pdelayCmd)
	pdelayCmd.Flags().StringVarP(&pdelayIfacef, "iface", "i", "eth0", "network interface to use")
	pdelayCmd.Flags().DurationVarP(&pdelayIntervalf, "interval", "I", DefaultProbeInterval, "probe interval (e.g., 5m)")
	pdelayCmd.Flags().DurationVarP(&pdelayJitterf, "jitter", "j", DefaultProbeJitterMax, "maximum random jitter to add to interval")
	pdelayCmd.Flags().IntVarP(&pdelayDscpf, "dscp", "d", 35, "DSCP value (QoS)")
	pdelayCmd.Flags().DurationVarP(&pdelayTimeoutf, "timeout", "t", time.Second, "timeout for collecting responses")
	pdelayCmd.Flags().StringVarP(&pdelayTsf, "timestamping", "T", "hardware", "timestamping mode (hardware or software)")
	pdelayCmd.Flags().BoolVarP(&pdelayIPv4f, "ipv4", "4", false, "use IPv4 multicast (224.0.0.107) instead of IPv6 (ff02::6b)")
	pdelayCmd.Flags().IntVarP(&pdelayCountf, "count", "c", 0, "number of peer delay requests to send (0 = run continuously with interval)")
}

// CalculateJitter returns a random duration between 0 and maxJitter
func CalculateJitter(maxJitter time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

// ProbeConfig holds configuration for periodic probing
type ProbeConfig struct {
	Iface        string
	Interval     time.Duration
	Jitter       time.Duration
	Dscp         int
	Timeout      time.Duration
	Timestamping string
	IPv4         bool
	// Count is the number of probe cycles to run. 0 means run continuously.
	Count int
}

// ProbeResultCallback is called with all measurement results after each probe cycle
type ProbeResultCallback func(results []*pdelay.Result)

// OnProbeResult is an optional callback that gets called with all results from each probe cycle.
// Set this from external packages (e.g., internal) to add custom logging.
var OnProbeResult ProbeResultCallback

// RunPeriodicProbe runs periodic peer delay measurements using multicast
// Sends PDelay_Req to ff02::6b multicast address as per IEEE 1588 specification
// All SPTP clients in the rack that joined the multicast group will respond
// If cfg.Count > 0, runs exactly that many probe cycles back-to-back without
// waiting for the interval between them, then returns. Otherwise, runs
// continuously using cfg.Interval (plus jitter) between cycles.
func RunPeriodicProbe(ctx context.Context, cfg ProbeConfig) error {
	_ = "STUB: not implemented"
	return nil
}

// Calculate next probe time with jitter

// Run multicast probe

// Call callback with all results from this cycle

// selectNonLinkLocalAddr returns the first global unicast IPv6 address from addrs.
// Returns error if no suitable address is found.
func selectNonLinkLocalAddr(addrs []net.Addr) (net.IP, error) {
	_ = "STUB: not implemented"
	return *new(net.IP), nil
}

// getNonLinkLocalAddr returns a global unicast IPv6 address for the given interface.
func getNonLinkLocalAddr(iface *net.Interface) (net.IP, error) {
	_ = "STUB: not implemented"
	return *new(net.IP), nil
}

// getIPv4Addr returns the first IPv4 address for the given interface.
func getIPv4Addr(iface *net.Interface) (net.IP, error) {
	_ = "STUB: not implemented"
	return *new(net.IP), nil
}

// pdelaySequence is the sequence counter for PDelay_Req messages
var pdelaySequence uint16

// runMulticastProbe sends a PDelay_Req to the multicast address and collects responses
func runMulticastProbe(cfg ProbeConfig) ([]*pdelay.Result, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Parse timestamping mode

// Select source address based on address family

// Create connection for sending/receiving

// Send PDelay_Req to multicast address with sequential sequence number

// Select multicast address based on address family

// Collect responses with timeout

// collectMulticastResponses collects PDelay responses from multiple responders
func collectMulticastResponses(conn client.UDPConnWithTS, expectedSeq uint16, t1 time.Time, timeout time.Duration) []*pdelay.Result {
	_ = "STUB: not implemented"
	return nil
}

// Track responses by source address

// From PDelay_Resp
// From PDelay_Resp_Follow_Up
// RX timestamp of PDelay_Resp
// CorrectionField from PDelay_Resp (request path)
// CorrectionField from PDelay_Resp_Follow_Up (response path)

// Set socket read timeout so ReadPacketWithRXTimestampBuf doesn't block forever

// Set read deadline

// Timeout or error - stop collecting

// Get source address

// Check for one-step mode

// Convert collected responses to results

// Print output

var pdelayCmd = &cobra.Command{
	Use:   "pdelay",
	Short: "Periodic in-rack peer delay measurement using multicast",
	Long: `Run periodic peer delay measurements against all hosts in the same rack.

This command sends PDelay_Req messages to the PTP peer delay multicast address
(ff02::6b for IPv6, 224.0.0.107 for IPv4) as per IEEE 1588. All SPTP clients
in the same L2 domain (rack) that have joined the multicast group will receive
the request and respond.

The probe runs every 5 minutes (configurable) with random jitter to avoid
synchronized probing across the fleet. This implements in-rack linearizability
checks for detecting time offset asymmetries between servers.

Pdelay_Req, Pdelay_Resp, and Pdelay_Resp_Follow_Up messages are used for
accurate peer delay measurement with hardware timestamping.`,
	Args: cobra.NoArgs,
	Run: func(_ *cobra.Command, _ []string) {
		ConfigureVerbosity()

		cfg := ProbeConfig{
			Iface:        pdelayIfacef,
			Interval:     pdelayIntervalf,
			Jitter:       pdelayJitterf,
			Dscp:         pdelayDscpf,
			Timeout:      pdelayTimeoutf,
			Timestamping: pdelayTsf,
			IPv4:         pdelayIPv4f,
			Count:        pdelayCountf,
		}

		// Set up signal handling for graceful shutdown
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

		go func() {
			<-sigChan
			log.Infof("[pdelay] received shutdown signal")
			cancel()
		}()

		if err := RunPeriodicProbe(ctx, cfg); err != nil && !errors.Is(err, context.Canceled) {
			log.Fatal(err)
		}
	},
}
