// Copyright 2016 fatedier, fatedier@gmail.com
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
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fatedier/golib/log"
)

var (
	TraceLevel = log.TraceLevel
	DebugLevel = log.DebugLevel
	InfoLevel  = log.InfoLevel
	WarnLevel  = log.WarnLevel
	ErrorLevel = log.ErrorLevel
)

var (
	Logger       *log.Logger
	loggerMu     sync.Mutex
	currentLevel atomic.Int32
)

func init() {
	Logger = log.New(
		log.WithCaller(true),
		log.AddCallerSkip(1),
		log.WithLevel(log.InfoLevel),
	)
	currentLevel.Store(int32(log.InfoLevel))
}

func IsLevelEnabled(level log.Level) bool {
	return log.Level(currentLevel.Load()).Enabled(level)
}

// SetLogger applies options and a level together and returns a function to restore both.
// As with InitLogger, replace the logger only when no goroutines are writing logs.
func SetLogger(level log.Level, options ...log.Option) func() {
	loggerMu.Lock()
	defer loggerMu.Unlock()
	previous, previousLevel := Logger, currentLevel.Load()
	Logger = Logger.WithOptions(append(options, log.WithLevel(level))...)
	currentLevel.Store(int32(level))
	return func() {
		loggerMu.Lock()
		defer loggerMu.Unlock()
		Logger = previous
		currentLevel.Store(previousLevel)
	}
}

func InitLogger(logPath, levelStr string, maxDays int, disableLogColor bool) {
	// Preserve an output installed with SetLogger for the legacy plain console mode.
	if logPath == "console" && disableLogColor {
		SetLogger(parseLogLevel(levelStr))
		return
	}
	InitLoggerWithOutputs(logPath, levelStr, maxDays, disableLogColor, false, nil)
}

// InitLoggerWithOutputs optionally mirrors file logs to stdout. The extra writer,
// if provided, receives the same uncolored records regardless of the destination.
func InitLoggerWithOutputs(logPath, levelStr string, maxDays int, disableLogColor, console bool, extra io.Writer) {
	var file io.Writer
	if logPath != "console" {
		writer := log.NewRotateFileWriter(log.RotateFileConfig{
			FileName: logPath,
			Mode:     log.RotateFileModeDaily,
			MaxDays:  maxDays,
		})
		writer.Init()
		file = writer
	}
	output := newLogOutput(file, os.Stdout, extra, disableLogColor, console)
	SetLogger(parseLogLevel(levelStr), log.WithOutput(output))
}

func parseLogLevel(levelStr string) log.Level {
	level, err := log.ParseLevel(levelStr)
	if err != nil {
		return log.InfoLevel
	}
	return level
}

func newLogOutput(file, stdout, extra io.Writer, disableLogColor, console bool) io.Writer {
	var outputs logOutputs
	if file != nil {
		outputs = append(outputs, file)
	}
	if file == nil || console {
		outputs = append(outputs, log.NewConsoleWriter(log.ConsoleConfig{Colorful: !disableLogColor}, stdout))
	}
	if extra != nil {
		outputs = append(outputs, extra)
	}
	if len(outputs) == 1 {
		return outputs[0]
	}
	return outputs
}

// Unlike io.MultiWriter, logOutputs preserves log metadata and attempts every
// destination even if an earlier write fails.
type logOutputs []io.Writer

func (outputs logOutputs) Write(p []byte) (int, error) {
	return outputs.WriteLog(p, log.InfoLevel, time.Now())
}

func (outputs logOutputs) WriteLog(p []byte, level log.Level, when time.Time) (int, error) {
	n := len(p)
	var firstErr error
	for _, w := range outputs {
		var written int
		var err error
		if lw, ok := w.(log.Writer); ok {
			written, err = lw.WriteLog(p, level, when)
		} else {
			written, err = w.Write(p)
		}
		n = min(n, written)
		if err == nil && written < len(p) {
			err = io.ErrShortWrite
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	return n, firstErr
}

func Errorf(format string, v ...any) {
	Logger.Errorf(format, v...)
}

func Warnf(format string, v ...any) {
	Logger.Warnf(format, v...)
}

func Infof(format string, v ...any) {
	Logger.Infof(format, v...)
}

func Debugf(format string, v ...any) {
	Logger.Debugf(format, v...)
}

func Tracef(format string, v ...any) {
	Logger.Tracef(format, v...)
}

func Logf(level log.Level, offset int, format string, v ...any) {
	Logger.Logf(level, offset, format, v...)
}

type WriteLogger struct {
	level  log.Level
	offset int
}

func NewWriteLogger(level log.Level, offset int) *WriteLogger {
	return &WriteLogger{
		level:  level,
		offset: offset,
	}
}

func (w *WriteLogger) Write(p []byte) (n int, err error) {
	if !IsLevelEnabled(w.level) {
		return len(p), nil
	}
	Logger.Log(w.level, w.offset, string(bytes.TrimRight(p, "\n")))
	return len(p), nil
}
