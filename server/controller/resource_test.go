// Copyright 2026 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package controller

import (
	"sync"
	"testing"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func TestPortPolicyConcurrentRegistrations(t *testing.T) {
	first := []types.PortsRange{{Single: 7002}}
	second := []types.PortsRange{{Single: 8002}}
	rc := &ResourceController{}
	rc.InitPortManagers(&v1.ServerConfig{AllowPorts: first})
	defer rc.Close()

	// A registration can see either policy, never a mix of validation rules
	// and allocation pools from two different saves.
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 250 {
				cfg, release := rc.BeginPortRegistration()
				allowed, excluded := 7002, 8002
				if cfg.AutoAssignPortsOnly {
					allowed, excluded = excluded, allowed
				}
				consistent := cfg.AllowPorts[0].Single == allowed &&
					rc.TCPPortManager.IsAllowed(allowed) && !rc.TCPPortManager.IsAllowed(excluded) &&
					rc.UDPPortManager.IsAllowed(allowed) && !rc.UDPPortManager.IsAllowed(excluded)
				release()
				if !consistent {
					t.Error("registration observed inconsistent port policies")
					return
				}
			}
		})
	}
	for range 100 {
		rc.ApplyPortPolicy(second, true)
		rc.ApplyPortPolicy(first, false)
	}
	wg.Wait()
}
