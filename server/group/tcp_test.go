package group

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/pkg/config/types"
	"github.com/fatedier/frp/server/ports"
)

func TestTCPGroupSetAllowedPorts(t *testing.T) {
	const addr = "127.0.0.1"
	pm := ports.NewManager("tcp", addr, nil)
	defer pm.Close()
	ctl := NewTCPGroupCtl(pm)
	first, port, err := ctl.Listen("first", "group", "key", addr, 0)
	require.NoError(t, err)
	defer first.Close()

	// Group members request port 0, but the assigned port must still be allowed.
	pm.SetAllowedPorts([]types.PortsRange{{Single: 80}})
	_, _, err = ctl.Listen("second", "group", "key", addr, 0)
	require.ErrorIs(t, err, ports.ErrPortNotAllowed)

	peer, err := net.DialTimeout("tcp", first.Addr().String(), time.Second)
	require.NoError(t, err)
	defer peer.Close()
	conn, err := first.Accept()
	require.NoError(t, err)
	conn.Close()

	pm.SetAllowedPorts([]types.PortsRange{{Single: port}})
	second, joined, err := ctl.Listen("second", "group", "key", addr, 0)
	require.NoError(t, err)
	defer second.Close()
	require.Equal(t, port, joined)
}
