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

package daemon

import (
	"container/ring"
	"sync"

	"github.com/facebook/time/fbclock"
	"github.com/facebook/time/ptp/linearizability"
)

// state of the daemon, guarded by mutex
type daemonState struct {
	sync.Mutex

	DataPoints                 *ring.Ring // DataPoints we collected from ptp4l
	mmms                       *ring.Ring // M values we calculated
	linearizabilityTestResults *ring.Ring // linearizability test results

	lastIngressTimeNS int64
	lastStoredData    *fbclock.Data
}

func newDaemonState(ringSize int) *daemonState { _ = "STUB: not implemented"; return nil }

// init ring buffers with nils

func (s *daemonState) updateIngressTimeNS(it int64) { _ = "STUB: not implemented"; return }

func (s *daemonState) ingressTimeNS() int64 { _ = "STUB: not implemented"; return 0 }

func (s *daemonState) pushDataPoint(data *DataPoint) { _ = "STUB: not implemented"; return }

func (s *daemonState) takeDataPoint(n int) []*DataPoint { _ = "STUB: not implemented"; return nil }

func (s *daemonState) aggregateDataPointsMax(n int) *DataPoint {
	_ = "STUB: not implemented"
	return nil
}

func (s *daemonState) pushM(data float64) { _ = "STUB: not implemented"; return }

func (s *daemonState) takeM(n int) []float64 { _ = "STUB: not implemented"; return nil }

func (s *daemonState) pushLinearizabilityTestResult(data linearizability.TestResult) {
	_ = "STUB: not implemented"
	return
}

func (s *daemonState) takeLinearizabilityTestResult(n int) []linearizability.TestResult {
	_ = "STUB: not implemented"
	return nil
}
