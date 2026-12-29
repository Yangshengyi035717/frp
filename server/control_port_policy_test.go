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

package server

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config/types"
	"github.com/fatedier/frp/pkg/msg"
)

func TestControlHotReloadPortPolicy(t *testing.T) {
	svr, _, _ := newLifecycleTestService(t, false)
	t.Cleanup(func() { _ = svr.Close() })
	ctl, _, _, _ := newYamuxTestControl(t, svr)
	original := freeLifecycleTCPPort(t)
	_, err := ctl.RegisterProxy(&msg.NewProxy{ProxyName: "original", ProxyType: "tcp", RemotePort: original})
	require.NoError(t, err)

	// A connected client must use the new policy, even when it omits the type.
	port := freeLifecycleTCPPort(t)
	svr.rc.ApplyPortPolicy([]types.PortsRange{{Single: port}}, true)
	for _, typ := range []string{"", "tcp", "udp"} {
		_, err := ctl.RegisterProxy(&msg.NewProxy{ProxyName: "fixed-" + typ, ProxyType: typ, RemotePort: port})
		require.ErrorContains(t, err, "requires automatic port assignment")
	}
	addr, err := ctl.RegisterProxy(&msg.NewProxy{ProxyName: "automatic", ProxyType: "tcp"})
	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf(":%d", port), addr)

	// Disable auto-only without bringing the original port back into the pool.
	fixed := freeLifecycleTCPPort(t)
	svr.rc.ApplyPortPolicy([]types.PortsRange{{Single: fixed}}, false)
	for _, typ := range []string{"tcp", "udp"} {
		_, err := ctl.RegisterProxy(&msg.NewProxy{ProxyName: "excluded-" + typ, ProxyType: typ, RemotePort: original})
		require.ErrorContains(t, err, "port not allowed")
	}
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "fixed", RemotePort: fixed})
	require.NoError(t, err)
	assertLifecyclePorts(t, []string{
		fmt.Sprintf("127.0.0.1:%d", original), "127.0.0.1" + addr, fmt.Sprintf("127.0.0.1:%d", fixed),
	}, false)

	// Closing a grandfathered listener must not restore its old reservation.
	require.NoError(t, ctl.CloseProxy(&msg.CloseProxy{ProxyName: "original"}))
	_, err = ctl.RegisterProxy(&msg.NewProxy{ProxyName: "original", ProxyType: "tcp"})
	require.ErrorContains(t, err, "no available port")
}
