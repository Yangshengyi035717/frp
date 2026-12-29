// Copyright 2026 The frp Authors. Licensed under the Apache License, Version 2.0.

package client

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fatedier/frp/client/http/model"
	v1 "github.com/fatedier/frp/pkg/config/v1"
)

func TestTunnelRedactionAndRouteReuse(t *testing.T) {
	for _, typ := range []string{"tcp", "udp", "http", "https", "tcpmux", "stcp", "sudp", "xtcp"} {
		t.Run(typ, func(t *testing.T) {
			cfg := v1.NewProxyConfigurerByType(v1.ProxyType(typ))
			cfg.GetBaseConfig().Name = "site"
			cfg.GetBaseConfig().Type = typ
			auth := v1.ProxyTunnel(cfg)
			auth.TunnelID = strings.Repeat("a", 32)
			key := strings.Repeat("b", 64)
			auth.TunnelKey = key
			if p, ok := cfg.(*v1.HTTPProxyConfig); ok {
				p.CustomDomains = []string{"site.example"}
				p.Locations = []string{"/docs"}
			}
			def, err := model.ProxyDefinitionFromConfigurer(cfg)
			require.NoError(t, err)
			body, err := json.Marshal(def)
			require.NoError(t, err)
			require.NotContains(t, string(body), key)
			require.Equal(t, key, auth.TunnelKey)
			redacted, err := def.ToConfigurer()
			require.NoError(t, err)
			if p, ok := redacted.(*v1.HTTPProxyConfig); ok {
				p.Locations = []string{"/"}
				_, err = validateTunnelProxy(cfg, p)
				require.Error(t, err)
				p.Locations = []string{"/docs"}
			}
			toggled, err := validateTunnelProxy(cfg, redacted)
			require.NoError(t, err)
			require.Equal(t, key, v1.ProxyTunnel(toggled).TunnelKey)
		})
	}
}
