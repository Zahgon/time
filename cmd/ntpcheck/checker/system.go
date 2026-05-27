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

package checker

import (
	"github.com/facebook/time/ntp/chrony"
	"github.com/facebook/time/ntp/control"
)

// SystemVariables holds System Variables extracted from k=v pairs, as described in http://doc.ntp.org/current-stable/ntpq.html
type SystemVariables struct {
	Version   string
	Processor string
	System    string
	Leap      int
	Stratum   int
	Precision int
	RootDelay float64
	RootDisp  float64
	Peer      int
	TC        int
	MinTC     int
	Clock     string
	RefID     string
	RefTime   string
	Offset    float64
	SysJitter float64
	Frequency float64
	ClkWander float64
	ClkJitter float64
	Tai       int
}

// sanityCheckSysVars checks if we parsed enough info from NTPD response
func sanityCheckSysVars(sysVars *SystemVariables) error { _ = "STUB: not implemented"; return nil }

// NewSystemVariablesFromChrony returns initialized instance of SystemVariables
func NewSystemVariablesFromChrony(p *chrony.ReplyTracking) *SystemVariables {
	_ = "STUB: not implemented"
	return nil
}

// NewSystemVariablesFromNTP constructs System from NTPControlMsg packet
func NewSystemVariablesFromNTP(p *control.NTPControlMsg) (*SystemVariables, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// data comes as k=v pairs in packet, and those kv pairs are parsed by GetAssociationInfo.
// If data is severely corrupted GetAssociationInfo will return error.
// It's ok to have some fields missing, thus we don't check for errors below.

// from variables

// sometimes NTPD returns malformed k=v pairs and we can't parse important info
