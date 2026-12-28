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

package validation

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func TestServerAutoAssignPortsOnly(t *testing.T) {
	cfg := &v1.ServerConfig{AutoAssignPortsOnly: true}
	require.NoError(t, cfg.Complete())
	validate := NewConfigValidator(nil).ValidateServerConfig
	_, err := validate(cfg)
	require.ErrorContains(t, err, "autoAssignPortsOnly requires a non-empty allowPorts")

	for _, bad := range []types.PortsRange{
		{}, {Single: -1}, {Single: 65536}, {Start: 0, End: 1}, {Start: 2, End: 1},
		{Start: 1, End: 65536}, {Single: 1, Start: 1, End: 2},
	} {
		cfg.AllowPorts = []types.PortsRange{{Single: 5000}, bad}
		_, err = validate(cfg)
		require.ErrorContains(t, err, "allowPorts[1]", bad)
	}
	cfg.AllowPorts = []types.PortsRange{{Single: 1}, {Start: 65534, End: 65535}, {Start: 6000, End: 6000}}
	_, err = validate(cfg)
	require.NoError(t, err)
	cfg.AutoAssignPortsOnly = false
	cfg.AllowPorts = nil
	_, err = validate(cfg)
	require.NoError(t, err)
}

func TestValidateServerHTTPPluginTimeout(t *testing.T) {
	cfg := &v1.ServerConfig{HTTPPlugins: []v1.HTTPPluginOptions{
		{Ops: []string{"Login"}},
		{Ops: []string{"Ping"}, TimeoutSeconds: 7},
		{Ops: []string{"NewProxy"}, TimeoutSeconds: -1},
	}}
	require.NoError(t, cfg.Complete())
	require.Equal(t, 30, cfg.HTTPPlugins[0].TimeoutSeconds)
	require.Equal(t, 7, cfg.HTTPPlugins[1].TimeoutSeconds)
	require.Equal(t, -1, cfg.HTTPPlugins[2].TimeoutSeconds)

	validator := NewConfigValidator(nil)
	_, err := validator.ValidateServerConfig(cfg)
	require.ErrorContains(t, err, "httpPlugins[2].timeoutSeconds")
	cfg.HTTPPlugins[2].TimeoutSeconds = 0
	_, err = validator.ValidateServerConfig(cfg)
	require.NoError(t, err)
}

func TestValidateServerConfigMaxPoolCount(t *testing.T) {
	for _, tc := range []struct {
		name         string
		maxPoolCount int64
		wantErr      bool
	}{
		{name: "negative", maxPoolCount: -1, wantErr: true},
		{name: "zero", maxPoolCount: 0},
		{name: "positive", maxPoolCount: 5},
		{name: "maximum int64", maxPoolCount: math.MaxInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := validServerConfigWithAuth(v1.AuthServerConfig{Method: v1.AuthMethodToken})
			cfg.Transport.MaxPoolCount = tc.maxPoolCount
			require.NoError(t, cfg.Complete())

			_, err := NewConfigValidator(nil).ValidateServerConfig(cfg)
			if tc.wantErr {
				require.ErrorContains(t, err, "invalid transport.maxPoolCount")
				require.ErrorContains(t, err, "must be non-negative")
				return
			}
			require.NoError(t, err)
		})
	}
}
