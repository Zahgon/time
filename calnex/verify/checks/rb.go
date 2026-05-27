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

package checks

import (
	"context"
)

// RB is rubidium clock check
type RB struct {
	Remediation Remediation
}

// Name returns the name of the check
func (p *RB) Name() string { _ = "STUB: not implemented"; return "" }

// Run executes the check
func (p *RB) Run(target string, insecureTLS bool) error { _ = "STUB: not implemented"; return nil }

// RBState 5 is "Disciplining"

// RBState 7 is "Hold-over (Weak GNSS)"

// Remediate the check
func (p *RB) Remediate(ctx context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// RBRemediation is an open source remediation for RB check
type RBRemediation struct{}

// Remediate remediates the RB check failure
func (a RBRemediation) Remediate(_ context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
