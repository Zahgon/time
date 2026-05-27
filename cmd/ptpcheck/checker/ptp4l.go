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
	"net"

	ptp "github.com/facebook/time/ptp/protocol"
)

func preparePTP4lConn(address string) (conn *net.UnixConn, cleanup func(), err error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// cleanup

// PrepareMgmtClient creates a ptp.MgmtClient with connection to ptp4l over unix socket
func PrepareMgmtClient(address string) (c *ptp.MgmtClient, cleanup func(), err error) {
	_ = "STUB: not implemented"
	return nil, nil, nil
}

// RunPTP4L will talk over conn and return PTPCheckResult
func RunPTP4L(c *ptp.MgmtClient) (*PTPCheckResult, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

/* gmPresent calculation from non-standard TIME_STATUS_NP

 if (cid_eq(&c->dad.pds.grandmasterIdentity, &c->dds.clockIdentity))
            tsn->gmPresent = 0;
        else
			tsn->gmPresent = 1;

where dad.pds is PARENT_DATA_SET and dds is DEFAULT_DATA_SET
*/

// it's a non-standard ptp4l thing, might be missing

// it's a non-standard ptp4l thing, might be missing

// it's a non-standard ptp4l thing, might be missing
