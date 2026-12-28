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
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/pelletier/go-toml/v2/unstable"

	"github.com/fatedier/frp/pkg/config/types"
	v1 "github.com/fatedier/frp/pkg/config/v1"
	"github.com/fatedier/frp/pkg/config/v1/validation"
)

// Never pass through decoder errors: they may quote unrelated credentials.
var errPortTOML = errors.New("cannot safely edit the server port policy in this TOML document")

type portValueSpan struct{ start, end int }

type portDocument struct {
	ports    []types.PortsRange
	autoOnly bool
	values   map[string]portValueSpan
	other    map[string]any
}

func parsePortDocument(src []byte) (*portDocument, error) {
	doc := &portDocument{values: make(map[string]portValueSpan)}
	if bytes.Contains(src, []byte("{{")) || toml.Unmarshal(src, &doc.other) != nil || DetectLegacyINIFormat(src) {
		return nil, errPortTOML
	}

	// Only assignments before the first table can be top-level settings.
	var p unstable.Parser
	var policy v1.ServerConfig
	p.Reset(src)
	for p.NextExpression() {
		expr := p.Expression()
		if expr.Kind != unstable.KeyValue {
			break
		}
		keys := expr.Key()
		keys.Next()
		name := string(keys.Node().Data)
		if name != "allowPorts" && name != "autoAssignPortsOnly" {
			continue
		}
		if !keys.IsLast() || LoadConfigure(p.Raw(expr.Raw), &policy, true, "toml") != nil {
			return nil, errPortTOML
		}
		// The key-value range includes the entire array but not its trailing comment.
		key := keys.Node().Raw
		end := int(expr.Raw.Offset) + int(expr.Raw.Length)
		value := bytes.TrimLeft(src[int(key.Offset)+int(key.Length):end], " \t=")
		doc.values[name] = portValueSpan{end - len(value), end}
		delete(doc.other, name)
	}
	if p.Error() != nil {
		return nil, errPortTOML
	}
	// Reject array tables and aliases that could also populate the same Go fields.
	for name := range doc.other {
		if strings.EqualFold(name, "allowPorts") || strings.EqualFold(name, "autoAssignPortsOnly") {
			return nil, errPortTOML
		}
	}
	doc.ports, doc.autoOnly = policy.AllowPorts, policy.AutoAssignPortsOnly
	return doc, nil
}

// ReadServerPortsTOML reads only the policy from a plain, editable TOML document.
func ReadServerPortsTOML(src []byte) ([]types.PortsRange, bool, error) {
	doc, err := parsePortDocument(src)
	if err != nil {
		return nil, false, err
	}
	return doc.ports, doc.autoOnly, nil
}

// EditServerPortsTOML returns a copy with only the two port settings changed.
func EditServerPortsTOML(src []byte, ports []types.PortsRange, autoOnly bool) ([]byte, error) {
	// Dashboard writes require a non-empty, valid pool even in manual mode.
	if validation.ValidateServerPortPolicy(&v1.ServerConfig{AllowPorts: ports, AutoAssignPortsOnly: true}) != nil {
		return nil, errPortTOML
	}
	doc, err := parsePortDocument(src)
	if err != nil {
		return nil, err
	}
	eol := "\n"
	if bytes.Contains(src, []byte("\r\n")) {
		eol = "\r\n"
	}
	// Write in source order. Missing fields sort first, before any table.
	names := []string{"allowPorts", "autoAssignPortsOnly"}
	slices.SortStableFunc(names, func(a, b string) int { return doc.values[a].start - doc.values[b].start })
	var out bytes.Buffer
	pos := 0
	for _, name := range names {
		span, found := doc.values[name]
		out.Write(src[pos:span.start])
		if !found {
			fmt.Fprintf(&out, "%s = ", name)
		}
		if name == "autoAssignPortsOnly" {
			out.WriteString(strconv.FormatBool(autoOnly))
		} else if slices.Equal(doc.ports, ports) {
			out.Write(src[span.start:span.end])
		} else {
			writePortArray(&out, src[span.start:span.end], ports, eol)
		}
		if !found {
			out.WriteString(eol)
		}
		pos = span.end
	}
	out.Write(src[pos:])
	updated, err := parsePortDocument(out.Bytes())
	if err != nil || !slices.Equal(updated.ports, ports) || updated.autoOnly != autoOnly || !reflect.DeepEqual(doc.other, updated.other) {
		return nil, errPortTOML
	}
	return out.Bytes(), nil
}

func writePortArray(out *bytes.Buffer, old []byte, ports []types.PortsRange, eol string) {
	out.WriteByte('[')
	// Keep comments without attributing them to replacement ranges.
	for line := range bytes.Lines(old) {
		if idx := bytes.IndexByte(line, '#'); idx >= 0 {
			out.WriteString(eol + "  ")
			out.Write(bytes.TrimRight(line[idx:], "\r\n"))
		}
	}
	multiline := len(ports) > 2 || bytes.Contains(old, []byte("\n"))
	for i, r := range ports {
		if i > 0 {
			out.WriteByte(',')
		}
		if multiline {
			out.WriteString(eol + "  ")
		} else if i > 0 {
			out.WriteByte(' ')
		}
		if r.Single > 0 {
			fmt.Fprintf(out, "{ single = %d }", r.Single)
		} else {
			fmt.Fprintf(out, "{ start = %d, end = %d }", r.Start, r.End)
		}
	}
	if multiline {
		out.WriteString(eol)
	}
	out.WriteByte(']')
}
