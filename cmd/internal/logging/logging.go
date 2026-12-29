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

// Package logging connects the process logger to the active dashboard.
package logging

import (
	"io"

	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/util/log"
)

// Init enables an in-memory log only for a password-protected, bundled dashboard.
func Init(cfg v1.LogConfig, web v1.WebServerConfig, secrets ...string) *log.History {
	var history *log.History
	var extra io.Writer
	if web.Port > 0 && web.Password != "" && web.AssetsDir == "" {
		history = log.NewHistory(append(secrets, web.Password)...)
		extra = history
	}
	log.InitLoggerWithOutputs(cfg.To, cfg.Level, int(cfg.MaxDays), cfg.DisablePrintColor, cfg.Console, extra)
	return history
}
