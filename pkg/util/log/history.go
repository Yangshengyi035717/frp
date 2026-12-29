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
	"crypto/rand"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	goliblog "github.com/fatedier/golib/log"
)

const (
	historyLimit  = 1000
	maxEntryBytes = 4096
)

// History is a bounded, in-memory copy of this process's log, never a file reader.
// Each dashboard is explicitly given its own history at startup.
type History struct {
	mu         sync.Mutex
	generation string
	redact     *strings.Replacer
	last       uint64
	entries    [historyLimit]HistoryEntry
}

type HistoryEntry struct {
	ID    uint64 `json:"id"`
	Level string `json:"level"`
	Line  string `json:"line"`
}

type HistoryPage struct {
	Entries []HistoryEntry `json:"entries"`
	Cursor  string         `json:"cursor"`
	Reset   bool           `json:"reset"`
	Limit   int            `json:"limit"`
}

func NewHistory(secrets ...string) *History {
	var replacements []string
	for _, secret := range secrets {
		if secret != "" {
			replacements = append(replacements, secret, "[redacted]")
		}
	}
	return &History{generation: rand.Text(), redact: strings.NewReplacer(replacements...)}
}

func (h *History) Write(p []byte) (int, error) {
	return h.WriteLog(p, goliblog.InfoLevel, time.Now())
}

func (h *History) WriteLog(p []byte, level goliblog.Level, _ time.Time) (int, error) {
	line := h.dashboardLine(p)
	h.mu.Lock()
	h.entries[h.last%historyLimit] = HistoryEntry{ID: h.last + 1, Level: level.String(), Line: line}
	h.last++
	h.mu.Unlock()
	return len(p), nil
}

var (
	ansiSequence = regexp.MustCompile(`\x1b\[[0-?]*[ -/]*[@-~]`)
	// Drop the rest of a sensitive field rather than guessing where a quoted
	// value, Authorization header, or multi-word password ends.
	sensitiveField = regexp.MustCompile(`(?i)\b(?:authorization|cookie|password|passwd|secret(?:key)?|client[_-]?secret|(?:access[_-]?|refresh[_-]?|auth[_-]?)?token|tunnel[_-]?key|group[_-]?key|api[_-]?key)["']?\s*[:=]\s*`)
)

func (h *History) dashboardLine(p []byte) string {
	// Never retain the logger's pooled byte slice or an unbounded payload.
	p = bytes.TrimRight(p, "\r\n")
	if len(p) > maxEntryBytes {
		return "[oversized log entry omitted]"
	}
	line := strings.ToValidUTF8(string(p), "?")
	if strings.ContainsRune(line, '\x1b') {
		line = ansiSequence.ReplaceAllString(line, "")
	}
	if field := sensitiveField.FindStringIndex(line); field != nil {
		line = line[:field[1]] + "[redacted]"
	}
	line = h.redact.Replace(line)
	line = strings.Map(func(r rune) rune {
		if r < ' ' && r != '\t' || r == '\x7f' {
			return ' '
		}
		return r
	}, line)
	if len(line) > maxEntryBytes {
		end := maxEntryBytes - 3
		for !utf8.RuneStart(line[end]) {
			end--
		}
		line = line[:end] + "..."
	}
	return line
}

// Since returns only new entries. After a restart or if the client fell behind
// the ring, reset tells it to replace its list with the retained window.
func (h *History) Since(after string) HistoryPage {
	generation, raw, _ := strings.Cut(after, ".")
	start, err := strconv.ParseUint(raw, 10, 64)
	h.mu.Lock()
	defer h.mu.Unlock()
	oldest := h.last - min(h.last, historyLimit)
	reset := generation != h.generation || err != nil || start < oldest || start > h.last
	if reset {
		start = oldest
	}
	entries := make([]HistoryEntry, h.last-start)
	for i := range entries {
		entries[i] = h.entries[(start+uint64(i))%historyLimit]
	}
	return HistoryPage{Entries: entries, Cursor: h.generation + "." + strconv.FormatUint(h.last, 10), Reset: reset, Limit: historyLimit}
}
