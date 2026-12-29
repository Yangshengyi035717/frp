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
	"io"
	"sync"
	"testing"
	"time"

	clocktesting "github.com/fatedier/golib/clock/testing"
	"github.com/fatedier/golib/log"
	"github.com/stretchr/testify/require"
)

func TestIsLevelEnabled(t *testing.T) {
	require.False(t, IsLevelEnabled(DebugLevel))
	require.True(t, IsLevelEnabled(InfoLevel))

	var output bytes.Buffer
	t.Cleanup(SetLogger(TraceLevel, log.WithOutput(&output)))
	for _, tc := range []struct {
		name  string
		level log.Level
	}{
		{"TRACE", TraceLevel},
		{"debug", DebugLevel},
		{"info", InfoLevel},
		{"warn", WarnLevel},
		{"error", ErrorLevel},
		{"invalid", InfoLevel},
	} {
		InitLogger("console", tc.name, 0, true)
		for level := TraceLevel; level <= ErrorLevel; level++ {
			output.Reset()
			Logf(level, 0, "test")
			require.Equal(t, tc.level.Enabled(level), IsLevelEnabled(level), "%s at %s", level, tc.name)
			require.Equal(t, IsLevelEnabled(level), output.Len() > 0, "%s at %s", level, tc.name)
		}
	}
}

func TestConcurrentLevelUpdates(t *testing.T) {
	t.Cleanup(SetLogger(InfoLevel))
	var wg sync.WaitGroup
	for _, name := range []string{"debug", "error"} {
		wg.Go(func() {
			for range 1000 {
				InitLogger("console", name, 0, true)
			}
		})
	}
	wg.Go(func() {
		for range 1000 {
			if IsLevelEnabled(TraceLevel) || !IsLevelEnabled(ErrorLevel) {
				t.Error("unexpected level during update")
				return
			}
		}
	})
	wg.Wait()
}

func TestWriteLoggerDisabled(t *testing.T) {
	p := bytes.Repeat([]byte("message\n"), 16)
	writer := NewWriteLogger(TraceLevel, 0)
	require.Zero(t, testing.AllocsPerRun(100, func() {
		_, _ = writer.Write(p)
	}))
	n, err := writer.Write(p)
	require.NoError(t, err)
	require.Equal(t, len(p), n)
}

type recordedLog struct {
	bytes.Buffer
	level log.Level
	when  time.Time
}

func (r *recordedLog) WriteLog(p []byte, level log.Level, when time.Time) (int, error) {
	r.level, r.when = level, when
	return r.Write(p)
}

func TestLogOutputMirrorsFile(t *testing.T) {
	var file, stdout bytes.Buffer
	var extra recordedLog
	when := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	logger := log.New(
		log.WithClock(clocktesting.NewFakeClock(when)),
		log.WithOutput(newLogOutput(&file, &stdout, &extra, false, true)),
		log.WithLevel(WarnLevel),
	)
	logger.Info("filtered")
	logger.Warn("warning")

	const message = "2026-01-02 03:04:05.000 [W] warning\n"
	require.Equal(t, message, file.String())
	require.Equal(t, "\x1b[1;33m"+message+"\x1b[0m", stdout.String())
	require.Equal(t, message, extra.String())
	require.Equal(t, WarnLevel, extra.level)
	require.Equal(t, when, extra.when)
}

func TestLogOutputDestinations(t *testing.T) {
	var file, stdout, extra bytes.Buffer
	_, err := newLogOutput(&file, &stdout, nil, false, false).Write([]byte("file only\n"))
	require.NoError(t, err)
	require.Equal(t, "file only\n", file.String())
	require.Empty(t, stdout.String())

	_, err = newLogOutput(nil, &stdout, &extra, true, true).Write([]byte("console once\n"))
	require.NoError(t, err)
	require.Equal(t, "console once\n", stdout.String())
	require.Equal(t, stdout.String(), extra.String())
}

func TestLogOutputContinuesAfterWriteError(t *testing.T) {
	r, w := io.Pipe()
	require.NoError(t, r.Close())
	var stdout, extra bytes.Buffer
	output := newLogOutput(w, &stdout, &extra, true, true)
	n, err := output.Write([]byte("still visible\n"))
	require.ErrorIs(t, err, io.ErrClosedPipe)
	require.Zero(t, n)
	require.Equal(t, "still visible\n", stdout.String())
	require.Equal(t, stdout.String(), extra.String())
}
