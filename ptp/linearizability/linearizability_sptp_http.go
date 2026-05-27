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

package linearizability

import (
	"context"
	"time"

	ptp "github.com/facebook/time/ptp/protocol"
)

// SPTPHTTPTestResult is what we get after the test run
type SPTPHTTPTestResult struct {
	Config     SPTPHTTPTestConfig
	Offset     float64
	Error      error
	ClockClass ptp.ClockClass
}

// Target returns value of server
func (tr SPTPHTTPTestResult) Target() string { _ = "STUB: not implemented"; return "" }

// Good check if the test passed
func (tr SPTPHTTPTestResult) Good() (bool, error) { _ = "STUB: not implemented"; return false, nil }

// Explain provides plain text explanation of linearizability test result
func (tr SPTPHTTPTestResult) Explain() string { _ = "STUB: not implemented"; return "" }

// Err returns an error value of the SPTPHTTPTestResult
func (tr SPTPHTTPTestResult) Err() error {
	_ = "STUB: not implemented"

	// SPTPHTTPTestConfig is a configuration for Tester
	return nil
}

type SPTPHTTPTestConfig struct {
	Server                         string
	sptpurl                        string
	LinearizabilityTestMaxGMOffset time.Duration
}

// Target sets the server to test
func (p *SPTPHTTPTestConfig) Target(server string) {
	_ = "STUB: not implemented"

	// SPTPHTTPTester queries sptp http api to get linearizability metrics
	return
}

type SPTPHTTPTester struct {
	cfg *SPTPHTTPTestConfig

	// measurement result
	result *SPTPHTTPTestResult
}

// NewSPTPHTTPTester initializes a Tester
func NewSPTPHTTPTester(server string, sptpurl string, linearizabilityTestMaxGMOffset time.Duration) (*SPTPHTTPTester, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Close the connection
func (lt *SPTPHTTPTester) Close() error {
	_ = "STUB: not implemented"

	// RunTest performs one Tester run and will exit on completion.
	// It collects sptp linearizability metrics from sptp http api.
	// The result of the test will be returned, including any error arising during the test.
	// Warning: the listener must be started via RunListener before calling this function.
	return nil
}

func (lt *SPTPHTTPTester) RunTest(_ context.Context) TestResult {
	_ = "STUB: not implemented"
	return *new(TestResult)
}
