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

package config

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func TestServerPortsTOML(t *testing.T) {
	ports := []types.PortsRange{{Start: 20000, End: 20099}, {Single: 21000}}
	const list = "[{ start = 20000, end = 20099 }, { single = 21000 }]"
	const missing = "allowPorts = " + list + "\nautoAssignPortsOnly = true\n"
	const rest = "# allowPorts = []\nwebServer.port = 7001\n[auth]\nmethod = 'token'"
	for _, tc := range []struct{ name, before, want string }{
		{"empty", "", missing},
		{"missing before tables", rest, missing + rest},
		{"only mode", "autoAssignPortsOnly=false", "allowPorts = " + list + "\nautoAssignPortsOnly=true"},
		{"only list", "allowPorts=[]\r\n", "autoAssignPortsOnly = true\r\nallowPorts=" + list + "\r\n"},
		{"inline", "  'allowPorts'  =\t[{single=80}] # pool\nautoAssignPortsOnly=false\t# mode\n" + rest,
			"  'allowPorts'  =\t" + list + " # pool\nautoAssignPortsOnly=true\t# mode\n" + rest},
		{"multiline", "autoAssignPortsOnly = false\r\nallowPorts = [\r\n  { single = 80 }, # web\r\n  # more\r\n] # pool\r\n[webServer]\r\nport=7001",
			"autoAssignPortsOnly = true\r\nallowPorts = [\r\n  # web\r\n  # more\r\n  { start = 20000, end = 20099 },\r\n  { single = 21000 }\r\n] # pool\r\n[webServer]\r\nport=7001"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := []byte(tc.before)
			updated, err := EditServerPortsTOML(input, ports, true)
			require.NoError(t, err)
			require.Equal(t, tc.before, string(input))
			require.Equal(t, tc.want, string(updated))
			var server v1.ServerConfig
			require.NoError(t, LoadConfigure(updated, &server, true, "toml"))
			require.Equal(t, ports, server.AllowPorts)
			require.True(t, server.AutoAssignPortsOnly)
			again, err := EditServerPortsTOML(updated, ports, true)
			require.NoError(t, err)
			require.Equal(t, updated, again)
		})
	}
}

func TestServerPortsTOMLIgnoresNestedKeys(t *testing.T) {
	src := []byte(`text="""
allowPorts = [{single=80}]
autoAssignPortsOnly = false
"""
[custom]
allowPorts = []
[[custom.rows]]
autoAssignPortsOnly = true`)
	before, automatic, err := ReadServerPortsTOML(src)
	require.NoError(t, err)
	require.Empty(t, before)
	require.False(t, automatic)
	ports := []types.PortsRange{{Single: 80}}
	result, err := EditServerPortsTOML(src, ports, false)
	require.NoError(t, err)
	require.True(t, bytes.HasSuffix(result, src))
	got, automatic, err := ReadServerPortsTOML(result)
	require.NoError(t, err)
	require.Equal(t, ports, got)
	require.False(t, automatic)
}

func TestServerPortsTOMLRejectsUnsupported(t *testing.T) {
	for _, raw := range []string{
		"[common]\nbind_port=7000", "[auth]\nmethod='{{ .Envs.VALUE }}'", "[[allowPorts]]\nsingle=80",
		"[allowPorts]\nsingle=80", "allowPorts.single=80", "ALLOWPORTS=[]", "AutoAssignPortsOnly=true",
		"autoAssignPortsOnly=1", "allowPorts=[{single=80, note='unrelated'}]", "allowPorts=[", "allowPorts=[]\nallowPorts=[]",
	} {
		input := []byte("label='private value'\n" + raw)
		_, _, err := ReadServerPortsTOML(input)
		require.ErrorIs(t, err, errPortTOML, raw)
		output, err := EditServerPortsTOML(input, []types.PortsRange{{Single: 12345}}, true)
		require.ErrorIs(t, err, errPortTOML, raw)
		require.Nil(t, output)
		require.NotContains(t, err.Error(), "private value")
	}
	for _, ports := range [][]types.PortsRange{nil, {{Single: 65536}}, {{Start: 3, End: 2}}, {{Start: 1, End: 2, Single: 3}}} {
		_, err := EditServerPortsTOML(nil, ports, false)
		require.ErrorIs(t, err, errPortTOML)
	}
}
