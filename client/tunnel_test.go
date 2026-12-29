// Copyright 2026 The frp Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.

package client

import (
	"context"
	"encoding/json"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/client/configmgmt"
	"github.com/fatedier/frp/client/http/model"
	"github.com/fatedier/frp/pkg/auth"
	"github.com/fatedier/frp/pkg/config/source"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/msg"
)

const testTunnelID = "0123456789abcdef0123456789abcdef"
const testTunnelKey = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestControlResolveTunnelProtocolAndCompatibility(t *testing.T) {
	var got *msg.ResolveTunnel
	done := make(chan struct{})
	clientRaw, serverRaw := net.Pipe()
	conn := &trackingConn{Conn: clientRaw}
	common := &v1.ClientCommonConfig{Transport: v1.ClientTransportConfig{HeartbeatInterval: -1, HeartbeatTimeout: -1}}
	require.NoError(t, common.Complete())
	clientAuth, err := auth.BuildClientAuth(&common.Auth)
	require.NoError(t, err)
	session := &SessionContext{
		Common:     common,
		Auth:       clientAuth,
		Conn:       msg.NewConn(conn, msg.NewV1ReadWriter(conn)),
		TunnelAuth: true,
	}
	ctl, err := NewControl(context.Background(), session)
	require.NoError(t, err)
	ctl.registerMsgHandlers()
	go ctl.msgDispatcher.Run()
	go func() {
		defer close(done)
		defer serverRaw.Close()
		rw := msg.NewV1ReadWriter(serverRaw)
		raw, err := rw.ReadMsg()
		if err != nil {
			return
		}
		req := raw.(*msg.ResolveTunnel)
		got = req
		rw.WriteMsg(&msg.ResolveTunnelResp{TransactionID: req.TransactionID, RemotePort: 41234, AutoAssignPortsOnly: true})
	}()
	resp, err := ctl.ResolveTunnel(t.Context(), "tcp", testTunnelID, testTunnelKey)
	require.NoError(t, err)
	require.Equal(t, 41234, resp.RemotePort)
	require.True(t, resp.AutoAssignPortsOnly)
	require.Equal(t, testTunnelID, got.TunnelID)
	require.Equal(t, testTunnelKey, got.TunnelKey)
	<-done

	// An old server does not advertise the capability. Do not send an unknown
	// frame that might tear down its control connection.
	oldSession := &SessionContext{Common: session.Common, Conn: session.Conn}
	old := &Control{sessionCtx: oldSession}
	_, err = old.ResolveTunnel(t.Context(), "tcp", testTunnelID, testTunnelKey)
	require.ErrorIs(t, err, ErrTunnelUnsupported)
	session.Connector = newMessageConnector(&testConnector{}, "", time.Second)
	ctl.closeSession()
}

func TestTunnelStorePreservesKeyOnToggleAndRedactsReads(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "store.json")
	ss, err := source.NewStoreSource(source.StoreSourceConfig{Path: storePath})
	require.NoError(t, err)
	agg := source.NewAggregator(source.NewConfigSource())
	agg.SetStoreSource(ss)
	svr := &Service{
		aggregator: agg, configSource: agg.ConfigSource(), storeSource: ss,
		reloadCommon: &v1.ClientCommonConfig{},
	}
	mgr := newServiceConfigManager(svr)
	cfg := &v1.TCPProxyConfig{
		ProxyBaseConfig: v1.ProxyBaseConfig{Name: "web", Type: "tcp", ProxyBackend: v1.ProxyBackend{LocalPort: 8080}},
		TunnelAuth:      v1.TunnelAuth{TunnelID: testTunnelID, TunnelKey: testTunnelKey},
	}
	created, err := mgr.CreateStoreProxy(cfg)
	require.NoError(t, err)
	payload, err := model.ProxyDefinitionFromConfigurer(created)
	require.NoError(t, err)
	require.Empty(t, payload.TCP.TunnelKey)

	// A UI toggle reads a redacted value, disables the proxy and writes it back.
	disabled := tunnelDefinitionConfigurer(t, payload)
	disabled.GetBaseConfig().Enabled = new(bool)
	_, err = mgr.UpdateStoreProxy("web", disabled)
	require.NoError(t, err)
	persisted := ss.GetProxy("web").(*v1.TCPProxyConfig)
	require.Equal(t, testTunnelKey, persisted.TunnelKey)
	require.Equal(t, testTunnelID, persisted.TunnelID)
	require.Zero(t, persisted.RemotePort)

	// Changing the tunnel ID cannot reuse the old key; removing credentials is rejected.
	bad := *payload.TCP
	bad.TunnelID = strings.Repeat("f", 32)
	_, err = mgr.UpdateStoreProxy("web", &bad)
	require.ErrorIs(t, err, configmgmt.ErrInvalidArgument)

	// A tunnel proxy cannot become a manual fixed-port proxy through PATCH-style UI edits.
	manual := *payload.TCP
	manual.TunnelID, manual.TunnelKey = "", ""
	_, err = mgr.UpdateStoreProxy("web", &manual)
	require.ErrorIs(t, err, configmgmt.ErrInvalidArgument)
	// An explicit remotePort from the client is never accepted.
	custom := *payload.TCP
	custom.RemotePort = 9000
	_, err = mgr.UpdateStoreProxy("web", &custom)
	require.ErrorIs(t, err, configmgmt.ErrInvalidArgument)
}

func TestTunnelStoreChecksNewBindings(t *testing.T) {
	auth := v1.TunnelAuth{TunnelID: testTunnelID, TunnelKey: testTunnelKey}
	for _, cfg := range []v1.ProxyConfigurer{
		&v1.TCPProxyConfig{TunnelAuth: auth, RemotePort: 7123},
		&v1.UDPProxyConfig{TunnelAuth: auth, RemotePort: 7123},
		&v1.UDPProxyConfig{TunnelAuth: v1.TunnelAuth{TunnelID: testTunnelID}},
		&v1.TCPProxyConfig{TunnelAuth: v1.TunnelAuth{TunnelKey: testTunnelKey}},
		&v1.TCPProxyConfig{TunnelAuth: auth, ProxyBaseConfig: v1.ProxyBaseConfig{LoadBalancer: v1.LoadBalancerConfig{GroupKey: "group"}}},
	} {
		_, err := validateTunnelProxy(nil, cfg)
		require.Error(t, err)
	}
	old := &v1.TCPProxyConfig{ProxyBaseConfig: v1.ProxyBaseConfig{Type: "tcp"}, TunnelAuth: auth}
	next := &v1.UDPProxyConfig{ProxyBaseConfig: v1.ProxyBaseConfig{Type: "udp"}, TunnelAuth: v1.TunnelAuth{TunnelID: testTunnelID}}
	_, err := validateTunnelProxy(old, next)
	require.Error(t, err)
	require.Empty(t, next.TunnelKey)
}

func TestTunnelStoreAllowsRawLegacyProxy(t *testing.T) {
	valid, err := validateTunnelProxy(nil, newTestRawTCPProxyConfig("legacy"))
	require.NoError(t, err)
	require.Equal(t, "legacy", valid.GetBaseConfig().Name)
	_, err = validateTunnelProxy(
		&v1.TCPProxyConfig{TunnelAuth: v1.TunnelAuth{TunnelID: testTunnelID, TunnelKey: testTunnelKey}},
		&v1.TCPProxyConfig{ProxyBaseConfig: v1.ProxyBaseConfig{Name: "x"}},
	)
	require.Error(t, err)
}

func TestResolveTunnelInputValidation(t *testing.T) {
	svr := &Service{}
	_, _, err := svr.ResolveTunnel(t.Context(), "tcp", testTunnelID, testTunnelKey)
	require.ErrorIs(t, err, ErrTunnelUnsupported)
	_, _, err = svr.ResolveTunnel(t.Context(), "http", testTunnelID, testTunnelKey)
	require.Error(t, err)
	_, _, err = svr.ResolveTunnel(t.Context(), "tcp", "bad", testTunnelKey)
	require.Error(t, err)
}

// ToConfigurerForTest mimics the API decoder without importing a third package.
func tunnelDefinitionConfigurer(t *testing.T, p model.ProxyDefinition) v1.ProxyConfigurer {
	t.Helper()
	raw, err := json.Marshal(p)
	require.NoError(t, err)
	var typed struct {
		TCP v1.TCPProxyConfig `json:"tcp"`
	}
	require.NoError(t, json.Unmarshal(raw, &typed))
	typed.TCP.Name, typed.TCP.Type = "web", "tcp"
	return &typed.TCP
}
