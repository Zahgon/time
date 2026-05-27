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

// GNSS check
type GNSS struct {
	Remediation Remediation
}

// Name returns the name of the check
func (p *GNSS) Name() string {
	_ = "STUB: not implemented"

	// Run executes the check
	return ""
}

func (p *GNSS) Run(target string, insecureTLS bool) error { _ = "STUB: not implemented"; return nil }

// Remediate the check
func (p *GNSS) Remediate(ctx context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

// GNSSRemediation is an open source remediation for GNSS check
type GNSSRemediation struct{}

// Remediate remediates the GNSS check failure
func (a GNSSRemediation) Remediate(_ context.Context) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}
