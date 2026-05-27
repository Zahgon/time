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

package client

import (
	"errors"
	"time"
)

var errBackoff = errors.New("backoff for faulty GM")

const (
	backoffNone        = ""
	backoffFixed       = "fixed"
	backoffLinear      = "linear"
	backoffExponential = "exponential"
)

type backoff struct {
	cfg BackoffConfig
	// state
	counter int
	value   time.Duration
}

func (b *backoff) active() bool { _ = "STUB: not implemented"; return false }

func (b *backoff) reset() { _ = "STUB: not implemented"; return }

func (b *backoff) dec(d time.Duration) time.Duration {
	_ = "STUB: not implemented"
	return *new(time.Duration)
}

func (b *backoff) inc() time.Duration { _ = "STUB: not implemented"; return *new(time.Duration) }

// do nothing, never active

func newBackoff(cfg BackoffConfig) *backoff { _ = "STUB: not implemented"; return nil }
