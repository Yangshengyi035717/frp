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

package log

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/stretchr/testify/require"
)

func TestHistoryCursorAndEviction(t *testing.T) {
	h := NewHistory()
	empty := h.Since("")
	require.True(t, empty.Reset)
	require.NotNil(t, empty.Entries)
	require.Empty(t, empty.Entries)
	for i := 1; i <= historyLimit; i++ {
		_, _ = fmt.Fprintln(h, i)
	}
	full := h.Since(empty.Cursor)
	require.False(t, full.Reset)
	require.Len(t, full.Entries, historyLimit)
	require.Equal(t, "1", full.Entries[0].Line)
	_, _ = h.WriteLog([]byte("next\n"), WarnLevel, time.Now())
	diff := h.Since(full.Cursor)
	require.False(t, diff.Reset)
	require.Equal(t, []HistoryEntry{{ID: historyLimit + 1, Level: "warn", Line: "next"}}, diff.Entries)
	require.Empty(t, h.Since(diff.Cursor).Entries)
	for _, old := range []string{empty.Cursor, NewHistory().Since("").Cursor, "malformed", h.generation + ".999999"} {
		reset := h.Since(old)
		require.True(t, reset.Reset)
		require.Len(t, reset.Entries, historyLimit)
		require.Equal(t, "2", reset.Entries[0].Line)
		require.Equal(t, "next", reset.Entries[historyLimit-1].Line)
	}
	require.Equal(t, "1", full.Entries[0].Line, "snapshots must not alias the ring")
}

func TestHistoryDashboardRedactionAndLimits(t *testing.T) {
	h := NewHistory("demo-credential", "")
	buf := []byte("\x1b[1;33mwarning demo-credential\x1b[0m\r\n")
	_, _ = h.Write(buf)
	clear(buf)
	require.Equal(t, "warning [redacted]", h.Since("").Entries[0].Line)
	for _, line := range []string{`Authorization: Bearer hidden`, `Cookie: id=hidden`, `{"tunnelKey":"hidden"}`, `auth.token = "hidden"`, `webServer.password=hidden`, "broken\x00line\nclientSecret: hidden"} {
		_, _ = h.Write([]byte(line))
	}
	for _, e := range h.Since("").Entries {
		require.Contains(t, e.Line, "[redacted]")
		require.NotContains(t, e.Line, "hidden")
		require.NotContains(t, e.Line, "\n")
		require.NotContains(t, e.Line, "\x00")
	}
	require.NotContains(t, h.dashboardLine(bytes.Repeat([]byte("!"), maxEntryBytes+1)), "!")
	expanded := h.dashboardLine([]byte(strings.Repeat("demo-credential", 100) + "\xff"))
	require.True(t, utf8.ValidString(expanded))
	require.LessOrEqual(t, len(expanded), maxEntryBytes)
}

func TestHistoryConcurrentWritersAndReaders(t *testing.T) {
	h := NewHistory()
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			cursor := ""
			for range 160 {
				_, _ = h.Write([]byte("entry"))
				cursor = h.Since(cursor).Cursor
			}
		})
	}
	wg.Wait()
	entries := h.Since("").Entries
	require.Len(t, entries, historyLimit)
	for i, e := range entries {
		require.Equal(t, uint64(8*160-historyLimit+i+1), e.ID)
	}
}
