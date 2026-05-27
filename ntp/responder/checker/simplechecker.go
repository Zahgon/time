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

/*
Package checker implements checking mechanism of server aliveness.
It is used by server to determine if internal health if good and work can be continued
*/
package checker

import (
	"errors"
	"sync"
)

var (
	errSimpleCheckerWrongAmountListeners = errors.New("wrong amount of listeners is up")
	errSimpleCheckerWrongAmountWorkers   = errors.New("wrong amount of workers is up")
)

// SimpleChecker is an implementation of checker containing basic health info such as
// amount of workers and listeners
type SimpleChecker struct {
	// ExpectedListeners is number of listeners we expect to run
	ExpectedListeners int64
	realListeners     int64

	// ExpectedWorkers is number of workers we expect to run
	ExpectedWorkers int64
	realWorkers     int64

	sync.Mutex
}

// IncListeners thread-safely increases number of workers to monitor
func (s *SimpleChecker) IncListeners() { _ = "STUB: not implemented"; return }

// DecListeners thread-safely increases number of workers to monitor
func (s *SimpleChecker) DecListeners() { _ = "STUB: not implemented"; return }

// IncWorkers thread-safely increases number of workers to monitor
func (s *SimpleChecker) IncWorkers() { _ = "STUB: not implemented"; return }

// DecWorkers thread-safely increases number of workers to monitor
func (s *SimpleChecker) DecWorkers() { _ = "STUB: not implemented"; return }

// Check is a method which performs basic validations that responder is alive
func (s *SimpleChecker) Check() error { _ = "STUB: not implemented"; return nil }

// CheckListeners if all ExpectedListeners are alive
func (s *SimpleChecker) checkListeners() error { _ = "STUB: not implemented"; return nil }

// CheckWorkers if all ExpectedListeners are alive
func (s *SimpleChecker) checkWorkers() error { _ = "STUB: not implemented"; return nil }
